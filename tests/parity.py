#!/usr/bin/env python3
"""Go/Python tracker parity harness (AXI-009).

Runs the same scenario with the bootstrap tracker (scripts/tasks.py) and the Go
engine (cmd/axiom) on two identical clones of this repository at --ref, and
after every step compares success/failure and tasks.json normalized for volatile
fields (claim ids, timestamps). Commits use fixed identity and dates, so both
clones produce the same SHAs. Steps marked as probes run on throwaway copies,
so known deviations do not desynchronize the main sequence. Prints a Markdown
table; exits 1 on any deviation not listed in KNOWN.

Usage: python3 tests/parity.py --ref <commit> [--keep DIR]
Needs git, Python 3.9+ and the local Go toolchain in .build/toolchain (D006).
"""
import argparse, json, os, shutil, subprocess, sys, tempfile
from pathlib import Path

ROOT = Path(__file__).resolve().parents[1]
VOLATILE = {"claim_id", "claimed_at", "updated_at", "reviewed_at", "since", "at"}
GIT_ENV = {"GIT_AUTHOR_NAME": "parity", "GIT_AUTHOR_EMAIL": "parity@example.invalid",
           "GIT_COMMITTER_NAME": "parity", "GIT_COMMITTER_EMAIL": "parity@example.invalid",
           "GIT_AUTHOR_DATE": "2026-01-01T00:00:00Z", "GIT_COMMITTER_DATE": "2026-01-01T00:00:00Z"}
KNOWN = {  # deviations accepted on purpose: step name -> reason
    "claim --worktree": "Go refuses --worktree (unverifiable, AXI-007 F3); Python records it",
    "submit duplicate evidence": "Go refuses two results for one criterion (AXI-008 F2); Python accepts them",
    "block default owner": "blocker owner defaults to 'coordinator' in Go, to the task owner in Python (L6)",
    "block": "format only: without --continue-with Python writes continue_with null, Go omits the key (L11)",
    "release blocked": "same refusal; state still carries the blocker of the previous step (L11 format)",
}
T, G = "AXI-024", "AXI-009"  # AXI-024: ready in the real backlog (DEEP, M3-COMPAT); AXI-009: M1 gate


def run(argv, cwd, env=None):
    p = subprocess.run(argv, cwd=cwd, capture_output=True, text=True, env={**os.environ, **(env or {})})
    return p.returncode, (p.stdout + p.stderr).strip()


def normalize(node):
    if isinstance(node, dict):
        return {k: ("<v>" if k in VOLATILE and v is not None else normalize(v)) for k, v in node.items()}
    if isinstance(node, list):
        return [normalize(v) for v in node]
    return node


class Engine:
    def __init__(self, name, repo, gobin):
        self.name, self.repo, self.gobin = name, Path(repo), gobin

    def data(self):
        return json.loads((self.repo / "tasks.json").read_text())

    def live_claim(self, tid):
        return next(t for t in self.data()["tasks"] if t["id"] == tid)["claim_id"] or "none"

    def t(self, cmd, *args, claim=None, claim_value=None, evidence=(), rev=None):
        """One tracker call, translated to this engine's CLI syntax."""
        rev = str(self.data()["revision"] if rev is None else rev)
        fence = claim_value or (self.live_claim(claim) if claim else None)
        common = ["--expect-revision", rev] + (["--claim", fence] if fence else [])
        if self.name == "python":
            argv = [sys.executable, str(self.repo / "scripts/tasks.py"), "--root", str(self.repo), *common, cmd, *args]
            for ac, art, res in evidence:
                argv += ["--evidence", ac, art, res]
        else:
            argv = [self.gobin, cmd, "--root", str(self.repo), *args, *common]
            for ac, art, res in evidence:
                argv += ["--evidence", f"{ac}:{art}:{res}"]
        return run(argv, self.repo)

    def git(self, *args):
        code, out = run(["git", *args], self.repo, GIT_ENV)
        if code:
            raise SystemExit(f"[{self.name}] git {args}: {out}")
        return out

    def sh(self, *commands):
        """Git-only step: run each git argv, return None (no tracker outcome)."""
        for argv in commands:
            self.git(*argv)

    def work(self, tid, note):
        rel = f"docs/evidence/PARITY/{tid}.md"
        (self.repo / rel).parent.mkdir(parents=True, exist_ok=True)
        (self.repo / rel).write_text(note + "\n")
        self.git("add", rel)  # never tasks.json: claim ids differ between the clones
        self.git("commit", "-q", "-m", f"parity {tid} {note}")


def ev(tid, result="PASS"):
    return [(f"{tid}-AC0{i}", f"docs/evidence/PARITY/{tid}.md", result) for i in (1, 2)]


REVIEW = ("--reviewer", "rev", "--summary", "s", "--result")
# (name, action, probe): probe steps run on throwaway copies of both clones.
STEPS = [
    ("claim not ready (M2)", lambda e: e.t("claim", "AXI-010", "--owner", "coord"), False),
    ("claim stale revision", lambda e: e.t("claim", T, "--owner", "coord", rev=1), False),
    ("claim --worktree", lambda e: e.t("claim", T, "--owner", "coord", "--worktree", "/nonexistent"), True),
    ("task branch", lambda e: e.sh(["switch", "-q", "-c", "axiom/m3-compat"]), False),
    ("claim", lambda e: e.t("claim", T, "--owner", "coord"), False),
    ("double claim", lambda e: e.t("claim", T, "--owner", "coord"), False),
    ("release stale claim", lambda e: e.t("release", T, "--reason", "r", claim_value="stale"), False),
    ("block missing claim", lambda e: e.t("block", T, "--reason", "r", "--unblock", "u"), False),
    ("work v1", lambda e: e.work(T, "v1"), False),
    ("submit missing criterion", lambda e: e.t("submit", T, claim=T, evidence=ev(T)[:1]), False),
    ("submit uncommitted artifact", lambda e: e.t("submit", T, claim=T, evidence=[(f"{T}-AC01", "nope.md", "PASS"), ev(T)[1]]), False),
    ("submit duplicate evidence", lambda e: e.t("submit", T, claim=T, evidence=[ev(T, "FAIL")[0], *ev(T)]), True),
    ("submit", lambda e: e.t("submit", T, claim=T, evidence=ev(T)), False),
    ("review by owner", lambda e: e.t("review", T, "--reviewer", "coord", "--summary", "s", "--result", "APPROVED"), False),
    ("review wrong head", lambda e: e.t("review", T, *REVIEW, "APPROVED", "--head", "HEAD~1"), False),
    ("review block type for DEEP", lambda e: e.t("review", T, *REVIEW, "APPROVED", "--type", "block"), False),
    ("done before review", lambda e: e.t("done", T), False),
    ("review changes requested", lambda e: e.t("review", T, *REVIEW, "CHANGES_REQUESTED"), False),
    ("work v2", lambda e: e.work(T, "v2"), False),
    ("resubmit", lambda e: e.t("submit", T, claim=T, evidence=ev(T)), False),
    ("review approved at head", lambda e: e.t("review", T, *REVIEW, "APPROVED", "--head", e.git("rev-parse", "HEAD")), False),
    ("done off integration branch", lambda e: e.t("done", T), False),
    ("integrate", lambda e: e.sh(["switch", "-q", "main"], ["merge", "-q", "--ff-only", "axiom/m3-compat"]), False),
    ("done integrated without head", lambda e: e.t("done", T, "--integrated", "HEAD~2"), False),
    ("done", lambda e: e.t("done", T), False),
    ("done twice", lambda e: e.t("done", T), False),
    ("reopen keeps history", lambda e: e.t("reopen", T, "--reason", "parity reopen"), False),
    ("claim again", lambda e: e.t("claim", T, "--owner", "coord"), False),
    ("block default owner", lambda e: e.t("block", T, "--reason", "waiting", "--unblock", "decision", claim=T), True),
    ("block", lambda e: e.t("block", T, "--reason", "waiting", "--unblock", "decision", "--owner", "coord", claim=T), False),
    ("release blocked", lambda e: e.t("release", T, "--reason", "r", claim=T), False),
    ("unblock keeps history", lambda e: e.t("unblock", T, "--reason", "decided"), False),
    ("claim gate", lambda e: e.t("claim", G, "--owner", "coord"), False),
    ("work gate", lambda e: e.work(G, "gate"), False),
    ("submit gate", lambda e: e.t("submit", G, claim=G, evidence=ev(G)), False),
    ("review gate", lambda e: e.t("review", G, *REVIEW, "APPROVED"), False),
    ("done gate", lambda e: e.t("done", G), False),
]


def last_line(text):
    return text.splitlines()[-1][:120] if text else ""


def main():
    ap = argparse.ArgumentParser()
    ap.add_argument("--ref", required=True, help="commit of this repository cloned for both engines")
    ap.add_argument("--keep", help="keep clones in this directory (default: temporary, removed)")
    args = ap.parse_args()
    tmp = Path(args.keep) if args.keep else Path(tempfile.mkdtemp(prefix="axiom-parity-"))
    tmp.mkdir(parents=True, exist_ok=True)
    gobin = str(tmp / "axiom-go")
    env = {"PATH": f"{ROOT / '.build/toolchain/go/bin'}{os.pathsep}{os.environ['PATH']}",
           "GOTOOLCHAIN": "local", "GOFLAGS": "-mod=readonly"}
    code, out = run(["go", "build", "-o", gobin, "./cmd/axiom"], ROOT, env)
    if code:
        raise SystemExit(f"go build: {out}")
    engines = []
    for name in ("python", "go"):
        repo = tmp / name
        shutil.rmtree(repo, ignore_errors=True)
        subprocess.run(["git", "clone", "-q", "--no-local", str(ROOT), str(repo)], check=True)
        subprocess.run(["git", "-C", str(repo), "checkout", "-q", "-B", "main", args.ref], check=True)
        engines.append(Engine(name, repo, gobin))

    print(f"ref {args.ref}\n\n| # | Step | Python exit | Go exit | Result |\n|---|---|---|---|---|")
    unexpected = []
    for i, (name, action, probe) in enumerate(STEPS, 1):
        targets = engines
        if probe:
            targets = []
            for e in engines:
                copy_dir = tmp / f"probe-{e.name}"
                shutil.rmtree(copy_dir, ignore_errors=True)
                shutil.copytree(e.repo, copy_dir, symlinks=True)
                targets.append(Engine(e.name, copy_dir, gobin))
        (pr, gr) = [action(e) for e in targets]
        same_state = normalize(targets[0].data()) == normalize(targets[1].data())
        if pr is None:
            cells, same = ("-", "-"), same_state
        else:
            same = (pr[0] == 0) == (gr[0] == 0) and same_state
            cells = (str(pr[0]), str(gr[0]))
        if same:
            result = "same outcome and state"
        else:
            detail = f"python: {last_line(pr[1]) if pr else '-'} / go: {last_line(gr[1]) if gr else '-'}"
            result = (f"known deviation — {KNOWN[name]}" if name in KNOWN else f"UNEXPECTED — {detail}")
            if name not in KNOWN:
                unexpected.append(name)
        print(f"| {i} | {name}{' (probe)' if probe else ''} | {cells[0]} | {cells[1]} | {result} |")
        for e in targets:
            if probe:
                shutil.rmtree(e.repo, ignore_errors=True)
    print()
    for e in engines:
        code, out = run([sys.executable, str(e.repo / "scripts/tasks.py"), "--root", str(e.repo), "validate"], e.repo)
        print(f"- {e.name} clone, final `tasks.py validate`: exit {code} — {out}")
    history = {e.name: [len(t.get("previous_attempts", [])) for t in e.data()["tasks"] if t["id"] == T][0] for e in engines}
    print(f"- {T} previous_attempts after reopen/unblock: {history}")
    if not args.keep:
        shutil.rmtree(tmp, ignore_errors=True)
    print(f"- unexpected deviations: {unexpected or 'none'}")
    return 1 if unexpected else 0


if __name__ == "__main__":
    sys.exit(main())
