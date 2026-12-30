#!/usr/bin/env python3
"""Self-test for scripts/tasks.py on a temporary copy of the backlog (stdlib only)."""
import hashlib
import json
import os
import re
import shutil
import subprocess
import sys
import tempfile
import time
import unittest
from pathlib import Path
from unittest import mock

REPO = Path(__file__).resolve().parent.parent
TOOL = REPO / "scripts" / "tasks.py"
ENV = dict(os.environ, GIT_CONFIG_GLOBAL=os.devnull, GIT_CONFIG_NOSYSTEM="1",
           GIT_AUTHOR_NAME="t", GIT_AUTHOR_EMAIL="t@example.invalid",
           GIT_COMMITTER_NAME="t", GIT_COMMITTER_EMAIL="t@example.invalid")
# Runs the tracker but exits (code 70) just before its Nth filesystem mutation: one interruption point per N
CRASH = r"""
import builtins, io, os, runpy, shutil, sys
limit, tool, count = int(sys.argv.pop(1)), sys.argv[1], [0]
def point(func):
    def wrapped(*args, **kwargs):
        count[0] += 1
        if count[0] == limit:
            os._exit(70)
        return func(*args, **kwargs)
    return wrapped
def opener(func):
    stop = point(func)
    return lambda file, mode="r", *a, **k: (stop if set(mode) & set("wax+") else func)(file, mode, *a, **k)
for name in ("replace", "rename", "unlink", "remove", "rmdir", "mkdir", "chmod"):
    setattr(os, name, point(getattr(os, name)))
shutil.rmtree = point(shutil.rmtree)
builtins.open = io.open = opener(io.open)
sys.argv = sys.argv[1:]
runpy.run_path(tool, run_name="__main__")
"""


def lite(data):
    """This repository is governed by the Go CLI (D017): without its fields Lite may write."""
    for key in ("process", "authorized_people"):
        data.pop(key, None)
    for key in ("retrospective", "skills"):
        data["execution_policy"].pop(key, None)


class TasksTool(unittest.TestCase):
    def setUp(self):
        self.root = Path(tempfile.mkdtemp())
        (self.root / "docs").mkdir()
        # isolate from live progress: every protocol-v2 task starts TODO; v1 DONE records stay as they are
        data = json.loads((REPO / "tasks.json").read_text(encoding="utf-8"))
        for t in data["tasks"]:
            if "execution_mode" in t:
                t.update({k: None for k in ("owner", "claim_id", "branch", "worktree", "base_sha", "head_sha",
                                            "integrated_sha", "claimed_at", "updated_at", "review", "blocker")},
                         status="TODO", attempt=0, evidence=[])
                t.pop("previous_attempts", None)
                t.pop("skills", None)
        lite(data)
        (self.root / "tasks.json").write_text(json.dumps(data, indent=2, ensure_ascii=False) + "\n", encoding="utf-8")
        for name in ("AXIOM-TASKS.md", "DECISIONS.md"):
            shutil.copy(REPO / "docs" / name, self.root / "docs")
        self.git("init", "-q", "-b", "main")
        self.commit("base")
        (self.root / "evidence.md").write_text("evidence\n")

    def tearDown(self):
        shutil.rmtree(self.root)

    def git(self, *args):
        return subprocess.run(["git", "-C", str(self.root), *args], check=True, env=ENV, capture_output=True, text=True)

    def commit(self, message):
        self.git("add", "--", "tasks.json", "docs")
        if (self.root / "evidence.md").exists():
            self.git("add", "--", "evidence.md")
        self.git("commit", "-q", "--allow-empty", "-m", message)

    def run_tool(self, *args, ok=True):
        r = subprocess.run([sys.executable, str(TOOL), "--root", str(self.root), *args],
                           capture_output=True, text=True, env=ENV)
        self.assertEqual(r.returncode == 0, ok, r.stdout + r.stderr)
        return r.stdout + r.stderr

    def raw(self, *args):
        return subprocess.run([sys.executable, str(TOOL), "--root", str(self.root), *args],
                              capture_output=True, text=True, env=ENV)

    def task(self, tid):
        return next(t for t in json.loads((self.root / "tasks.json").read_text())["tasks"] if t["id"] == tid)

    def w(self, *args, ok=True):
        """A Macro write at the current revision, with the live claim for the commands that need it."""
        rev = json.loads((self.root / "tasks.json").read_text())["revision"]
        claim = ["--claim", self.task(args[1])["claim_id"]] if args[0] in ("submit", "block", "release") else []
        return self.run_tool("--expect-revision", str(rev), *claim, *args, ok=ok)

    def submit(self, tid, results=None):
        self.commit(tid)
        evidence = []
        for i, ac in enumerate(self.task(tid)["acceptance_criteria"]):
            evidence += ["--evidence", ac["id"], "evidence.md", (results or {}).get(i, "PASS")]
        self.w("submit", tid, *evidence)

    def test_block_lifecycle(self):
        self.assertIn("OK rev", self.run_tool("validate"))
        self.w("claim", "AXI-002", "--owner", "dev", ok=False)  # AXI-001 not submitted yet
        self.w("claim", "AXI-001", "--owner", "dev")
        self.submit("AXI-001")
        self.assertIn("provisional AXI-002", self.run_tool("ready"))
        self.w("claim", "AXI-002", "--owner", "dev")
        self.submit("AXI-002")
        self.w("claim", "AXI-003", "--owner", "dev", ok=False)  # gate needs DONE deps
        self.w("done", "AXI-001", ok=False)  # block review pending
        self.w("review", "AXI-001", "--reviewer", "dev", "--result", "APPROVED", "--summary", "x", ok=False)
        self.w("review", "AXI-001", "AXI-002", "--reviewer", "rev", "--result", "APPROVED", "--summary", "ok")
        self.w("done", "AXI-002", ok=False)  # AXI-001 still REVIEW
        self.w("done", "AXI-002", "AXI-001")
        self.assertEqual(self.task("AXI-002")["status"], "DONE")
        self.assertEqual(self.task("AXI-002")["review"]["type"], "block")
        self.assertIn("ready       AXI-003", self.run_tool("ready"))
        self.assertIn("OK rev", self.run_tool("validate"))

    def test_rework_and_cas(self):
        self.w("claim", "AXI-001", "--owner", "dev")
        self.submit("AXI-001")
        self.w("review", "AXI-001", "--reviewer", "rev", "--result", "CHANGES_REQUESTED", "--summary", "fix")
        self.assertEqual(self.task("AXI-001")["status"], "IN_PROGRESS")
        self.run_tool("--expect-revision", "1", "--claim", self.task("AXI-001")["claim_id"], "release", "AXI-001", "--reason", "x", ok=False)
        self.w("release", "AXI-001", "--reason", "reassign")
        t = self.task("AXI-001")
        self.assertEqual((t["status"], t["claim_id"], t["attempt"]), ("TODO", None, 1))
        self.assertEqual(len(t["previous_attempts"]), 1)

    def test_rejected_dependency_invalidates_dependent_review(self):
        self.w("claim", "AXI-001", "--owner", "dev")
        self.submit("AXI-001")
        self.w("claim", "AXI-002", "--owner", "dev")
        self.submit("AXI-002")
        self.w("review", "AXI-002", "--reviewer", "rev", "--result", "APPROVED", "--summary", "ok")
        out = self.w("review", "AXI-001", "--reviewer", "rev", "--result", "CHANGES_REQUESTED", "--summary", "no")
        self.assertIn("AXI-002", out)
        self.assertIsNone(self.task("AXI-002")["review"])
        self.submit("AXI-001")  # rework resubmitted
        self.w("review", "AXI-001", "--reviewer", "rev", "--result", "APPROVED", "--summary", "ok")
        self.w("done", "AXI-001", "AXI-002", ok=False)  # AXI-002 must be re-reviewed


    def evidence_args(self, tid, result="PASS"):
        return [x for ac in self.task(tid)["acceptance_criteria"] for x in ("--evidence", ac["id"], "evidence.md", result)]

    def test_conflicts_change_nothing_and_rereading_resolves_them(self):
        """Missing CAS is refused; stale revision, stale or missing claim and a held lock exit 3 (CONFLICT)
        without writing; after re-reading `status` the same operation succeeds."""
        self.w("claim", "AXI-001", "--owner", "dev")
        self.commit("work")
        path, claim = self.root / "tasks.json", self.task("AXI-001")["claim_id"]
        rev, before, ev = json.loads(path.read_text())["revision"], path.read_bytes(), self.evidence_args("AXI-001")
        self.assertIn("require --expect-revision", self.run_tool("--claim", claim, "submit", "AXI-001", *ev, ok=False))
        attempts = [("--expect-revision", str(rev - 1), "--claim", claim), ("--expect-revision", str(rev)),
                    ("--expect-revision", str(rev), "--claim", "stale")]
        for args in attempts:
            r = self.raw(*args, "submit", "AXI-001", *ev)
            self.assertEqual((r.returncode, "CONFLICT" in r.stderr), (3, True), r.stdout + r.stderr)
        if os.name != "nt":
            import fcntl
            name = "axiom-tasks.lock" if "axiom-tasks.lock" in TOOL.read_text() else "tasks.lock"
            with open(self.root / ".git" / name, "a+b") as handle:
                fcntl.flock(handle, fcntl.LOCK_EX)
                r = self.raw("--expect-revision", str(rev), "--claim", claim, "submit", "AXI-001", *ev)
                self.assertEqual((r.returncode, "CONFLICT" in r.stderr, "lock" in r.stderr), (3, True, True))
        self.assertEqual(path.read_bytes(), before)
        status = self.run_tool("status")
        self.assertIn(f"rev {rev} ", status)
        self.assertIn(f"claim={claim}", status)
        self.w("submit", "AXI-001", *ev)

    def test_resume_from_status_alone_and_no_exemption_for_older_claims(self):
        """A new session resumes knowing only `status`; the claim of the previous holder is refused; a claim
        written by an older tracker (no fencing then) is protected like any other."""
        self.w("claim", "AXI-001", "--owner", "dev")
        old = self.task("AXI-001")["claim_id"]
        self.w("release", "AXI-001", "--reason", "session lost")
        self.w("claim", "AXI-001", "--owner", "dev2")
        self.commit("work")
        status = self.run_tool("status")
        rev, claim = re.search(r"^rev (\d+)", status)[1], re.search(r"AXI-001 .*claim=(\S+)", status)[1]
        ev = self.evidence_args("AXI-001")
        self.assertEqual(self.raw("--expect-revision", rev, "--claim", old, "submit", "AXI-001", *ev).returncode, 3)
        self.run_tool("--expect-revision", rev, "--claim", claim, "submit", "AXI-001", *ev)
        d = json.loads((self.root / "tasks.json").read_text())
        head = subprocess.run(["git", "-C", str(self.root), "rev-parse", "HEAD"], capture_output=True, text=True).stdout.strip()
        next(t for t in d["tasks"] if t["id"] == "AXI-002").update(
            status="IN_PROGRESS", owner="old", claim_id="legacy-claim", base_sha=head, claimed_at="2026-01-01T00:00:00Z")
        (self.root / "tasks.json").write_text(json.dumps(d, indent=2))
        self.assertIn("claim=legacy-claim", self.run_tool("status"))
        rev = str(d["revision"])
        self.assertEqual(self.raw("--expect-revision", rev, "release", "AXI-002", "--reason", "x").returncode, 3)
        self.run_tool("--expect-revision", rev, "--claim", "legacy-claim", "release", "AXI-002", "--reason", "x")

    def test_interrupted_write_is_resumed_from_status(self):
        """A claim interrupted before each filesystem mutation leaves a valid tasks.json at the old or the new
        revision; the next session reads `status` and either continues or repeats the claim."""
        path = self.root / "tasks.json"
        before, rev = path.read_bytes(), json.loads(path.read_text())["revision"]
        for limit in range(1, 50):
            path.write_bytes(before)
            r = subprocess.run([sys.executable, "-c", CRASH, str(limit), str(TOOL), "--root", str(self.root),
                                "--expect-revision", str(rev), "claim", "AXI-001", "--owner", "dev"],
                               capture_output=True, text=True, env=ENV)
            self.assertIn(r.returncode, (0, 70), r.stdout + r.stderr)
            self.assertIn("OK rev", self.run_tool("validate"))
            now = int(re.search(r"^rev (\d+)", self.run_tool("status"))[1])
            self.assertIn(now, (rev, rev + 1))
            if now == rev:  # not written: the claim is still to be made, at the revision just read
                self.run_tool("--expect-revision", str(now), "claim", "AXI-001", "--owner", "dev")
            self.assertEqual(self.task("AXI-001")["status"], "IN_PROGRESS")
            if r.returncode == 0:
                break
        self.assertGreater(limit, 2)

    def test_autonomous_sequence_with_blocked_and_owner_gated_tasks(self):
        """With the standing authorization (authorized_milestones) tasks run one after another with no approval
        in between; a task waiting for an owner decision or blocked never stops independent ready tasks."""
        self.assertIn("ready       AXI-025", self.run_tool("ready"))
        self.w("claim", "AXI-001", "--owner", "coord")
        self.submit("AXI-001", {1: "NOT_RUN"})  # AC02 is reserved to the owner: not PASS until the owner decides
        self.w("review", "AXI-001", "--reviewer", "rev", "--result", "APPROVED", "--summary", "AC02 awaits the owner")
        self.w("done", "AXI-001", ok=False)
        self.w("claim", "AXI-002", "--owner", "coord")  # provisional, same block
        self.assertNotIn("AXI-025", self.run_tool("ready"))  # the open block holds every other block back
        self.w("block", "AXI-001", "--reason", "x", "--unblock", "y", ok=False)  # its provisional dependent first
        self.w("block", "AXI-002", "--reason", "built on AXI-001", "--unblock", "AXI-001 resumes")
        self.w("block", "AXI-001", "--reason", "owner decision on AC02", "--unblock", "owner decides AC02",
               "--continue-with", "AXI-025")
        self.assertIn("ready       AXI-025", self.run_tool("ready"))  # independent work goes on
        self.w("claim", "AXI-025", "--owner", "coord")
        self.submit("AXI-025")
        self.w("review", "AXI-025", "--reviewer", "rev", "--result", "APPROVED", "--summary", "ok")
        self.w("done", "AXI-025")
        self.w("claim", "AXI-003", "--owner", "coord", ok=False)  # the gate of the waiting milestone stays shut
        self.w("unblock", "AXI-001", "--reason", "owner approved AC02 (recorded by the owner)")
        self.w("unblock", "AXI-002", "--reason", "AXI-001 resumed")
        for tid in ("AXI-001", "AXI-002"):
            self.w("claim", tid, "--owner", "coord")
            self.submit(tid)
        self.w("review", "AXI-001", "AXI-002", "--reviewer", "rev", "--result", "APPROVED", "--summary", "ok")
        self.w("done", "AXI-001", "AXI-002")
        self.w("claim", "AXI-003", "--owner", "coord")
        self.submit("AXI-003")
        self.w("review", "AXI-003", "--reviewer", "rev2", "--result", "APPROVED", "--summary", "gate ok")
        self.w("done", "AXI-003")
        self.assertIn("M0:3/3", self.run_tool("status"))

    def test_governed_trackers_are_not_written(self):
        """AXI-032: what only the Go CLI enforces is never written around; reads still work."""
        path = self.root / "tasks.json"
        original = path.read_text(encoding="utf-8")

        def policy(d): d["execution_policy"]["skills"] = {}
        def criterion(d): d["tasks"][0]["acceptance_criteria"][0]["evidence_type"] = "browser"
        def recorded(d): d["tasks"][0]["skills"] = []
        def typed(d): d["tasks"][0]["evidence"] = [{"type": "browser"}]
        def findings(d): d["tasks"][0]["review"] = {"findings": []}
        def past(d): d["tasks"][0]["previous_attempts"] = [{"evidence": [], "review": {"findings": []}}]
        def due(d): d["execution_policy"]["retrospective"] = {"due": ["M1"]}
        def runs(d): d["process"] = {"policy_version": 1}
        def proposals(d): d["execution_policy"]["retrospective"] = {"recorded": [{"changes": [{"id": "X"}]}]}
        def people(d): d["authorized_people"] = []
        for change in (policy, criterion, recorded, typed, findings, past, due, runs, proposals, people):
            data = json.loads(original)
            change(data)
            path.write_text(json.dumps(data), encoding="utf-8")
            before = path.read_bytes()
            out = self.w("claim", data["tasks"][0]["id"], "--owner", "x", ok=False)
            self.assertIn("only the `axiom` CLI enforces", out, change.__name__)
            self.assertEqual(path.read_bytes(), before)
        path.write_text(original, encoding="utf-8")

    def test_gate_that_starts_a_retrospective_is_closed_by_the_go_cli(self):
        """AXI-034: enabled, the other writes still work; only closing the gate is refused."""
        path = self.root / "tasks.json"
        data = json.loads(path.read_text(encoding="utf-8"))
        first = next(t for t in data["tasks"] if t["status"] == "TODO" and not t["dependencies"])
        first.update(execution_mode="DEEP", review_block="GATE-ALONE")
        data["execution_policy"].update(gates={first["milestone"]: first["id"]}, retrospective={})
        path.write_text(json.dumps(data), encoding="utf-8")
        self.w("claim", first["id"], "--owner", "x")
        d = json.loads(path.read_text(encoding="utf-8"))
        self.assertEqual(d["execution_policy"]["retrospective"], {})
        t = next(t for t in d["tasks"] if t["id"] == first["id"])
        t.update(status="REVIEW", head_sha=t["base_sha"], evidence=[{"acceptance_id": ac["id"], "artifact": "a", "result": "PASS", "head_sha": t["base_sha"]} for ac in t["acceptance_criteria"]])
        path.write_text(json.dumps(d), encoding="utf-8")
        self.assertIn("close it with `axiom done`", self.w("done", t["id"], ok=False))


def autonomy(protocol):
    """The `## Autonomy` section, shared verbatim by Axiom's protocol and the distributed template."""
    start = protocol.index("## Autonomy\n")
    return protocol[start:protocol.index("\n## ", start)]


def microtask(tid, mode, block, deps):
    t = {"id": tid, "milestone": "MICRO", "title": tid, "priority": "P1", "dependencies": deps,
         "specification": f".axiom/request.md#{tid.lower()}", "deliverable": "x",
         "acceptance_criteria": [{"id": f"{tid}-AC01", "description": "x"}], "execution_mode": mode,
         "mode_rationale": "test", "review_block": block, "status": "TODO", "attempt": 0, "evidence": []}
    t.update({k: None for k in ("owner", "claim_id", "branch", "worktree", "base_sha", "head_sha",
                                "integrated_sha", "claimed_at", "updated_at", "review", "blocker")})
    return t


class MicroMode(unittest.TestCase):
    """Micro mode: one request-sized work in .axiom/, driven by the same engine (AXI-025)."""
    setUp, tearDown, git, commit = TasksTool.setUp, TasksTool.tearDown, TasksTool.git, TasksTool.commit
    tool = TOOL

    def run_tool(self, *args, ok=True):
        r = subprocess.run([sys.executable, str(self.tool), "--root", str(self.root), *args],
                           capture_output=True, text=True, env=ENV)
        self.assertEqual(r.returncode == 0, ok, r.stdout + r.stderr)
        return r.stdout + r.stderr

    def data(self):
        return json.loads((self.root / ".axiom" / "tasks.json").read_text(encoding="utf-8"))

    def micro(self, *args, ok=True, cas=True):
        rev = ["--expect-revision", str(self.data()["revision"])] if cas else []
        if args and args[0] == "approve" and "--fingerprint" not in args:
            args += ("--fingerprint", self.fingerprint())  # the plan as shown to the user by validate
        return self.run_tool("--micro", *rev, *args, ok=ok)

    def fingerprint(self):
        r = subprocess.run([sys.executable, str(self.tool), "--root", str(self.root), "--micro", "validate"],
                           capture_output=True, text=True, env=ENV)
        return re.search(r"fingerprint ([0-9a-f]{12})", r.stdout + r.stderr)[1]

    def plan(self, gate=True):
        d = self.data()
        d["tasks"] = [microtask("MT-001", "FAST", None, []), microtask("MT-002", "DEEP", "FINAL", ["MT-001"])]
        d["milestones"][0]["task_count"] = 2
        d["execution_policy"]["gates"] = {"MICRO": "MT-002"} if gate else {}
        (self.root / ".axiom" / "tasks.json").write_text(json.dumps(d, indent=2) + "\n", encoding="utf-8")
        with open(self.root / ".axiom" / "request.md", "a", encoding="utf-8") as h:
            h.write('\nPROJ-1: add a thing.\n\n<a id="mt-001"></a>\nbuild it\n\n<a id="mt-002"></a>\nvalidate vs request\n')

    def outrun_clock(self):
        """As if many writes happened in few seconds; recorded in events.jsonl by the claim."""
        d = self.data()
        d["revision"] = int(time.time()) + 10 ** 6
        (self.root / ".axiom" / "tasks.json").write_text(json.dumps(d))
        self.micro("claim", "MT-001", "--owner", "dev")
        return self.data()["revision"]

    def floor(self, names=("tasks.json", "events.jsonl")):
        """Highest revision still recorded in .axiom/: what the next `new` continues above."""
        revisions = []
        for name in names:
            path = self.root / ".axiom" / name
            for line in (path.read_bytes().splitlines() if path.exists() and name == "events.jsonl"
                         else [path.read_bytes()] if path.exists() else []):
                try:
                    revisions.append(json.loads(line)["revision"])
                except (ValueError, TypeError, KeyError):
                    pass
        return max(revisions, default=0)

    def interrupted(self, check, *args):
        """Run the tracker interrupted before each filesystem mutation in turn, from the same .axiom/;
        check() the state every interruption leaves, then the completed run. Returns the points tried."""
        folder, snapshot = self.root / ".axiom", Path(tempfile.mkdtemp()) / "axiom"
        self.addCleanup(shutil.rmtree, snapshot.parent)
        shutil.copytree(folder, snapshot, symlinks=True)
        for limit in range(1, 200):
            shutil.rmtree(folder)
            shutil.copytree(snapshot, folder, symlinks=True)
            r = subprocess.run([sys.executable, "-c", CRASH, str(limit), str(self.tool), "--root", str(self.root), *args],
                               capture_output=True, text=True, env=ENV)
            if r.returncode != 70:
                self.assertEqual(r.returncode, 0, r.stdout + r.stderr)
            check()
            if r.returncode == 0:
                return limit
        self.fail("the command never completed")

    def claim_id(self, tid):
        return next(t for t in self.data()["tasks"] if t["id"] == tid)["claim_id"]

    def evidence(self, name, text="ok\n"):
        (self.root / ".axiom" / "evidence" / name).write_text(text)
        return f".axiom/evidence/{name}"

    def submit(self, tid, artifact, ok=True):
        self.commit(tid)
        return self.micro("--claim", self.claim_id(tid), "submit", tid, "--evidence", f"{tid}-AC01", artifact, "PASS", ok=ok)

    def complete(self):
        """new -> plan -> approve -> FAST microtask -> DEEP gate reviewed -> completed."""
        self.micro("new", cas=False)
        self.plan()
        self.micro("approve", "--by", "user", "--summary", "plan ok")
        self.micro("claim", "MT-001", "--owner", "dev")
        self.submit("MT-001", self.evidence("mt1.md"))
        self.micro("done", "MT-001")
        self.micro("claim", "MT-002", "--owner", "dev")
        self.submit("MT-002", self.evidence("mt2.md"))
        self.micro("review", "MT-002", "--reviewer", "rev", "--result", "APPROVED", "--summary", "matches request")
        self.micro("done", "MT-002")
        self.assertIn("micro completed", self.micro("status", cas=False))

    def test_work_runs_on_its_own_branch(self):
        """0.2.2: the work's branch is the one checked out at `new`, never the Macro integration branch."""
        self.git("checkout", "-q", "-b", "feature/a")
        main = self.git("rev-parse", "main").stdout.strip()
        self.micro("new", cas=False)
        self.assertEqual(self.data()["execution_policy"]["integration_branch"], "feature/a")
        self.plan()
        self.micro("approve", "--by", "user", "--summary", "plan ok")
        # 0.2.2 gate P2-1: a branch at the same commit as the work's branch does not belong to the work
        before = (self.root / ".axiom" / "tasks.json").read_bytes()
        self.git("checkout", "-q", "main")
        self.assertIn("does not belong", self.micro("claim", "MT-001", "--owner", "dev", ok=False))
        self.micro("claim", "MT-001", "--owner", "dev", "--branch", "micro/feature/a/x", ok=False)  # HEAD is main
        self.git("checkout", "-q", "-b", "other", "feature/a")
        self.assertIn("does not belong", self.micro("claim", "MT-001", "--owner", "dev", ok=False))
        self.assertEqual((self.root / ".axiom" / "tasks.json").read_bytes(), before)
        self.git("checkout", "-q", "-b", "micro/feature/a/mt-001", "feature/a")  # legitimate secondary branch
        self.micro("claim", "MT-001", "--owner", "dev")
        self.submit("MT-001", self.evidence("mt1.md"))
        self.git("checkout", "-q", "main")  # accidental switch
        self.micro("done", "MT-001", ok=False)
        self.micro("claim", "MT-002", "--owner", "dev", ok=False)  # main does not contain the work
        self.git("checkout", "-q", "feature/a")
        self.git("merge", "-q", "--ff-only", "micro/feature/a/mt-001")
        self.micro("done", "MT-001")
        self.micro("claim", "MT-002", "--owner", "dev")
        self.submit("MT-002", self.evidence("mt2.md"))
        self.micro("review", "MT-002", "--reviewer", "rev", "--result", "APPROVED", "--summary", "ok")
        self.micro("done", "MT-002")
        self.assertEqual(self.git("rev-parse", "main").stdout.strip(), main)
        self.git("checkout", "-q", "-b", "feature/b", "main")
        self.micro("new")
        self.assertEqual(self.data()["execution_policy"]["integration_branch"], "feature/b")
        before = (self.root / ".axiom" / "tasks.json").read_bytes()
        self.git("checkout", "-q", "--detach")
        self.micro("new", "--cancel", "x", ok=False)
        self.assertEqual((self.root / ".axiom" / "tasks.json").read_bytes(), before)

    def test_lifecycle_and_macro_untouched(self):
        macro = (self.root / "tasks.json").read_bytes()
        self.run_tool("--micro", "status", ok=False)  # nothing started
        self.run_tool("new", ok=False)  # needs --micro
        self.micro("new", cas=False)
        status = subprocess.run(["git", "-C", str(self.root), "status", "--porcelain", "--untracked-files=all", "--", ".axiom"],
                                capture_output=True, text=True, env=ENV).stdout
        self.assertEqual(status, "")  # operational data ignored by default
        self.assertIn("micro draft 0/0", self.run_tool("status"))  # macro status points at the Micro work
        self.micro("new", ok=False)  # an empty draft is already active work
        self.plan(gate=False)
        self.assertIn("micro draft", self.micro("validate", cas=False))
        self.assertEqual(self.micro("ready", cas=False), "")
        self.micro("claim", "MT-001", "--owner", "dev", ok=False)  # not approved
        self.micro("approve", "--by", "user", "--summary", "x", ok=False)  # final validation gate missing
        d = self.data()
        d["execution_policy"]["gates"] = {"MICRO": "MT-002"}
        (self.root / ".axiom" / "tasks.json").write_text(json.dumps(d))
        self.run_tool("--micro", "approve", "--by", "user", "--summary", "x", ok=False)  # CAS is mandatory
        self.micro("approve", "--by", "user", "--summary", "plan ok")
        self.assertIn("ready       MT-001", self.micro("ready", cas=False))
        self.micro("claim", "MT-001", "--owner", "dev")
        self.commit("MT-001")
        self.micro("submit", "MT-001", "--evidence", "MT-001-AC01", self.evidence("mt1.md"), "PASS", ok=False)  # no --claim
        self.submit("MT-001", self.evidence("mt1.md"))
        self.assertEqual(len(next(t for t in self.data()["tasks"] if t["id"] == "MT-001")["evidence"][0]["sha256"]), 64)
        self.micro("done", "MT-001")
        self.micro("claim", "MT-002", "--owner", "dev")
        self.submit("MT-002", self.evidence("mt2.md"))
        self.evidence("mt2.md", "tampered\n")
        self.micro("review", "MT-002", "--reviewer", "rev", "--result", "APPROVED", "--summary", "x", ok=False)
        self.evidence("mt2.md")
        self.micro("review", "MT-002", "--reviewer", "rev", "--result", "APPROVED", "--summary", "matches request")
        self.evidence("mt2.md", "tampered\n")
        self.micro("done", "MT-002", ok=False)  # integrity checked again at final validation
        self.evidence("mt2.md")
        self.micro("done", "MT-002")
        self.assertIn("micro completed", self.micro("status", cas=False))
        events = [json.loads(line) for line in (self.root / ".axiom" / "events.jsonl").read_text().splitlines()]
        self.assertEqual([e["command"] for e in events],
                         ["new", "approve", "claim", "submit", "done", "claim", "submit", "review", "done"])
        old = self.data()["revision"]
        self.micro("new")  # completed work can be replaced without --cancel
        self.assertGreater(self.data()["revision"], old)
        self.assertEqual(list((self.root / ".axiom" / "evidence").iterdir()), [])
        self.assertEqual(self.data()["tasks"], [])
        self.assertEqual((self.root / "tasks.json").read_bytes(), macro)
        self.assertIn("OK rev", self.run_tool("validate"))

    def test_plan_change_needs_new_approval(self):
        self.micro("new", cas=False)
        self.plan()
        self.micro("approve", "--by", "user", "--summary", "v1")
        d = self.data()
        d["tasks"][0]["acceptance_criteria"][0]["description"] = "something else"
        (self.root / ".axiom" / "tasks.json").write_text(json.dumps(d))
        self.assertIn("changed since approval", self.micro("claim", "MT-001", "--owner", "dev", ok=False))
        self.micro("validate", cas=False, ok=False)
        self.micro("approve", "--by", "user", "--summary", "v2")
        self.micro("claim", "MT-001", "--owner", "dev")
        with open(self.root / ".axiom" / "request.md", "a") as h:
            h.write("scope creep\n")
        self.micro("--claim", self.claim_id("MT-001"), "release", "MT-001", "--reason", "x", ok=False)

    def test_reset_guards_and_stale_agents(self):
        self.micro("new", cas=False)
        self.plan()
        self.micro("approve", "--by", "user", "--summary", "ok")
        self.micro("claim", "MT-001", "--owner", "dev")
        old_claim, old_rev = self.claim_id("MT-001"), self.data()["revision"]
        self.micro("new", "--cancel", "dropped", ok=False)  # live claim
        self.micro("--claim", "wrong", "release", "MT-001", "--reason", "cancel", ok=False)
        self.micro("--claim", old_claim, "release", "MT-001", "--reason", "cancel")
        self.run_tool("--micro", "--expect-revision", str(old_rev), "new", "--cancel", "x", ok=False)  # stale CAS
        self.micro("new", "--cancel", "dropped by the user")
        self.assertIn("cancelled: dropped by the user", (self.root / ".axiom" / "events.jsonl").read_text())
        self.plan()
        self.micro("approve", "--by", "user", "--summary", "next work")
        self.micro("claim", "MT-001", "--owner", "dev2")
        self.commit("next")
        artifact = self.evidence("e.md")
        # an agent of the previous work: its revision and its claim are both stale
        self.run_tool("--micro", "--expect-revision", str(old_rev), "--claim", old_claim, "submit", "MT-001",
                      "--evidence", "MT-001-AC01", artifact, "PASS", ok=False)
        self.micro("--claim", old_claim, "submit", "MT-001", "--evidence", "MT-001-AC01", artifact, "PASS", ok=False)
        self.assertEqual(self.data()["tasks"][0]["owner"], "dev2")

    def test_interrupted_or_broken_reset_is_recoverable(self):
        self.complete()
        # crash after wiping evidence and request but before tasks.json was replaced
        shutil.rmtree(self.root / ".axiom" / "evidence")
        (self.root / ".axiom" / "request.md").unlink()
        self.micro("new")
        self.assertEqual(self.data()["tasks"], [])
        self.assertIn("micro draft", self.micro("validate", cas=False))
        (self.root / ".axiom" / "tasks.json").write_text("{broken")
        self.run_tool("--micro", "new", ok=False)
        self.run_tool("--micro", "new", "--cancel", "draft unreadable")
        self.assertIn("micro draft", self.micro("validate", cas=False))

    def test_unreadable_live_work_is_never_reset(self):
        """FM2: an access error is not a malformed file; even --cancel must not wipe a live work."""
        self.micro("new", cas=False)
        self.plan()
        self.micro("approve", "--by", "user", "--summary", "ok")
        self.micro("claim", "MT-001", "--owner", "dev")
        self.evidence("kept.md")
        folder, rev = self.root / ".axiom", self.data()["revision"]
        before = {p: p.read_bytes() for p in folder.rglob("*") if p.is_file()}
        (folder / "tasks.json").chmod(0)
        try:
            (folder / "tasks.json").read_bytes()
            self.skipTest("file permissions not enforced (root or platform)")
        except PermissionError:
            pass
        for args in (("new",), ("new", "--cancel", "x"), ("--expect-revision", str(rev), "new", "--cancel", "x")):
            self.assertIn("cannot read .axiom/tasks.json", self.run_tool("--micro", *args, ok=False))
        (folder / "tasks.json").chmod(0o644)
        self.assertEqual({p: p.read_bytes() for p in folder.rglob("*") if p.is_file()}, before)
        self.assertEqual(self.data()["tasks"][0]["status"], "IN_PROGRESS")
        (folder / "tasks.json").unlink()
        os.symlink(folder / "elsewhere.json", folder / "tasks.json")  # not a regular file: refused, not "absent"
        self.assertIn("not a regular file", self.run_tool("--micro", "new", "--cancel", "x", ok=False))

    def test_hand_written_plan_may_omit_optional_lists(self):
        """As in 0.2.2: the check for fields of the Go CLI must not need keys that validate does not need."""
        self.micro("new", cas=False)
        for key, value in (("evidence", None), ("evidence", "absent"), ("previous_attempts", None),
                           ("acceptance_criteria", None), ("acceptance_criteria", "absent")):
            self.plan()
            data = self.data()
            for t in data["tasks"]:
                t[key] = value
                if value == "absent":
                    del t[key]
            (self.root / ".axiom" / "tasks.json").write_text(json.dumps(data), encoding="utf-8")
            self.micro("approve", "--by", "u", "--summary", "s", "--fingerprint", self.fingerprint()[:12])
            self.micro("claim", "MT-001", "--owner", "a", "--branch", "main")
            data = self.data()  # back to a draft without claims, which --cancel must be able to clear
            data["tasks"][0].update(status="TODO", claim_id=None)
            (self.root / ".axiom" / "tasks.json").write_text(json.dumps(data), encoding="utf-8")
            self.micro("new", "--cancel", "x")

    def test_revision_monotonic_when_previous_state_is_lost(self):
        """FM1: a work whose revision outran the clock, then lost or corrupted its tasks.json."""
        folder, outrun_clock = self.root / ".axiom", self.outrun_clock

        def assert_fenced(stale):
            self.assertGreater(self.data()["revision"], stale)
            self.plan()
            self.assertIn(f"expected {stale}", self.run_tool("--micro", "--expect-revision", str(stale), "approve",
                                                             "--by", "u", "--summary", "stale", "--fingerprint", self.fingerprint(), ok=False))
            self.micro("approve", "--by", "u", "--summary", "ok")

        self.micro("new", cas=False)
        self.plan()
        self.micro("approve", "--by", "u", "--summary", "ok")
        stale = outrun_clock()
        (folder / "tasks.json").write_text("{broken")
        self.run_tool("--micro", "new", "--cancel", "corrupted")
        assert_fenced(stale)
        stale = outrun_clock()
        (folder / "tasks.json").unlink()
        self.run_tool("--micro", "new")
        assert_fenced(stale)
        # without a revision in tasks.json, an unparseable event leaves no safe bound: refuse, wipe nothing
        with open(folder / "events.jsonl", "a") as h:
            h.write('{"revision": tru\n')
        (folder / "tasks.json").write_text("[]")
        self.assertIn("events.jsonl line", self.run_tool("--micro", "new", "--cancel", "x", ok=False))
        self.assertTrue((folder / "request.md").read_text().endswith("validate vs request\n"))
        (folder / "events.jsonl").chmod(0)
        if not os.access(folder / "events.jsonl", os.R_OK):
            self.assertIn("cannot read .axiom/events.jsonl", self.run_tool("--micro", "new", "--cancel", "x", ok=False))

    def test_interrupted_reset_keeps_revisions_monotonic(self):
        """FM5: `new --cancel` over a malformed tasks.json, interrupted at every point, never loses the floor."""
        folder = self.root / ".axiom"
        self.micro("new", cas=False)
        self.plan()
        self.micro("approve", "--by", "u", "--summary", "ok")
        stale = self.outrun_clock()
        (folder / "tasks.json").write_text("{broken")

        def check():
            self.assertGreaterEqual(self.floor(), stale)
            try:
                json.loads((folder / "tasks.json").read_text())
            except ValueError:  # interrupted before tasks.json was replaced: the documented recovery is a rerun
                self.run_tool("--micro", "new", "--cancel", "rerun")
            self.assertGreater(self.data()["revision"], stale)
            self.assertIn(f"expected {stale}", self.run_tool("--micro", "--expect-revision", str(stale), "approve",
                                                             "--by", "u", "--summary", "stale", "--fingerprint", self.fingerprint(), ok=False))

        self.assertGreater(self.interrupted(check, "--micro", "new", "--cancel", "corrupted"), 5)

    def test_events_never_lag_behind_tasks_json(self):
        """FM4: a write interrupted at every point leaves events.jsonl at or above tasks.json, and an event
        recorded before tasks.json is not taken as a completed write: tasks.json stays authoritative."""
        folder = self.root / ".axiom"
        self.micro("new", cas=False)
        self.plan()
        self.micro("approve", "--by", "u", "--summary", "ok")
        before = self.outrun_clock()

        def check():
            rev = self.data()["revision"]
            self.assertIn(rev, (before, before + 1))
            self.assertGreaterEqual(self.floor(["events.jsonl"]), rev)  # the floor if tasks.json is lost
            self.assertIn(f"rev {rev} ", self.micro("status", cas=False))
            self.micro("approve", "--by", "u", "--summary", "retry")  # CAS on tasks.json, not on events.jsonl
            saved = self.data()["revision"]
            (folder / "tasks.json").unlink()
            self.run_tool("--micro", "new")
            self.assertGreater(self.data()["revision"], saved)

        self.assertGreater(self.interrupted(check, "--micro", "--expect-revision", str(before),
                                            "approve", "--by", "u", "--summary", "again",
                                            "--fingerprint", self.fingerprint()), 3)

    def test_events_symlink_is_never_written_through(self):
        """FM4: a symlink planted as events.jsonl refuses the write; nothing outside .axiom/ is touched."""
        folder, outside = self.root / ".axiom", Path(tempfile.mkdtemp()) / "victim.txt"
        self.addCleanup(shutil.rmtree, outside.parent)
        outside.write_text("keep\n")
        self.micro("new", cas=False)
        self.plan()
        (folder / "events.jsonl").unlink()
        os.symlink(outside, folder / "events.jsonl")
        tasks = (folder / "tasks.json").read_bytes()
        self.assertIn("not a regular file", self.micro("approve", "--by", "u", "--summary", "ok", ok=False))
        self.assertEqual(outside.read_text(), "keep\n")
        self.assertEqual((folder / "tasks.json").read_bytes(), tasks)

    def test_evidence_paths(self):
        self.micro("new", cas=False)
        self.plan()
        self.micro("approve", "--by", "user", "--summary", "ok")
        self.micro("claim", "MT-001", "--owner", "dev")
        (self.root / "loose.md").write_text("x")
        for bad in ("loose.md", ".axiom/evidence/../request.md", ".axiom/evidence/missing.md", "/etc/hostname"):
            self.submit("MT-001", bad, ok=False)
        outside = Path(tempfile.mkdtemp())
        self.addCleanup(shutil.rmtree, outside)
        (outside / "x.md").write_text("x")
        try:
            os.symlink(self.root / "docs" / "DECISIONS.md", self.root / ".axiom" / "evidence" / "in.md")
            os.symlink(outside / "x.md", self.root / ".axiom" / "evidence" / "out.md")
        except OSError:
            self.skipTest("symlinks unavailable")
        self.submit("MT-001", ".axiom/evidence/in.md", ok=False)  # target inside the repo but outside evidence/
        self.submit("MT-001", ".axiom/evidence/out.md", ok=False)
        shutil.rmtree(self.root / ".axiom" / "evidence")
        os.symlink(outside, self.root / ".axiom" / "evidence")
        self.submit("MT-001", ".axiom/evidence/x.md", ok=False)  # evidence dir itself redirected

    def test_macro_evidence_rules_unchanged(self):
        self.micro("new", cas=False)
        self.task = lambda tid: TasksTool.task(self, tid)
        TasksTool.w(self, "claim", "AXI-001", "--owner", "dev")
        self.commit("x")
        TasksTool.w(self, "submit", "AXI-001", "--evidence", "AXI-001-AC01", self.evidence("m.md"), "PASS", ok=False)
        TasksTool.w(self, "submit", "AXI-001", "--evidence", "AXI-001-AC01", "evidence.md", "PASS", ok=False)  # uncommitted
        self.commit("evidence")
        TasksTool.w(self, "submit", "AXI-001", "--evidence", "AXI-001-AC01", "evidence.md", "PASS",
                    "--evidence", "AXI-001-AC02", "evidence.md", "PASS")
        self.assertNotIn("sha256", json.loads((self.root / "tasks.json").read_text())["tasks"][0]["evidence"][0])

    @unittest.skipIf(os.name == "nt", "POSIX flock probe")
    def test_concurrent_writer_is_refused(self):
        import fcntl
        self.micro("new", cas=False)
        name = "axiom-tasks.lock" if "axiom-tasks.lock" in self.tool.read_text() else "tasks.lock"
        with open(self.root / ".git" / name, "a+b") as handle:
            fcntl.flock(handle, fcntl.LOCK_EX)
            self.assertIn("lock", self.micro("new", "--cancel", "x", ok=False))
            r = self.raw("--micro", "--expect-revision", str(self.data()["revision"]), "new", "--cancel", "x")
            self.assertEqual((r.returncode, "CONFLICT" in r.stderr), (3, True), r.stderr)

    def test_gate_validates_the_whole_work(self):
        """Review F1: the final validation must see every other microtask."""
        self.micro("new", cas=False)
        self.plan()
        d = self.data()
        d["tasks"][1]["dependencies"] = []
        (self.root / ".axiom" / "tasks.json").write_text(json.dumps(d))
        self.assertIn("missing ['MT-001']", self.micro("approve", "--by", "u", "--summary", "x", ok=False))
        d["tasks"][1]["dependencies"] = ["MT-001"]
        d["tasks"].insert(1, microtask("MT-003", "FAST", None, []))
        d["milestones"][0]["task_count"] = 3
        (self.root / ".axiom" / "tasks.json").write_text(json.dumps(d))
        with open(self.root / ".axiom" / "request.md", "a") as h:
            h.write('\n<a id="mt-003"></a>\nmore\n')
        self.assertIn("missing ['MT-003']", self.micro("approve", "--by", "u", "--summary", "x", ok=False))
        d["tasks"][2]["dependencies"] = ["MT-001", "MT-003"]
        (self.root / ".axiom" / "tasks.json").write_text(json.dumps(d))
        fp = self.micro("validate", cas=False).rsplit("fingerprint ", 1)[1].split()[0]
        self.micro("approve", "--by", "u", "--summary", "x", "--fingerprint", "0000", ok=False)  # not the plan shown
        self.micro("approve", "--by", "u", "--summary", "x", "--fingerprint", fp)
        base = subprocess.run(["git", "-C", str(self.root), "rev-parse", "HEAD"], capture_output=True, text=True).stdout.strip()
        for tid in ("MT-001", "MT-003"):
            self.micro("claim", tid, "--owner", "dev")
            self.submit(tid, self.evidence(f"{tid}.md"))
            self.micro("done", tid)
        # a gate head that does not contain the implementation (not started from the work's branch) cannot be claimed
        self.git("checkout", "-q", "-b", "micro/main/stale", base)
        self.assertIn("does not start from", self.micro("claim", "MT-002", "--owner", "dev", ok=False))
        self.git("checkout", "-q", "main")
        self.micro("claim", "MT-002", "--owner", "dev")
        self.submit("MT-002", self.evidence("gate.md"))
        self.micro("review", "MT-002", "--reviewer", "rev", "--result", "APPROVED", "--summary", "x")
        self.micro("--claim", "x", "review", "MT-002", "--reviewer", "rev", "--result", "APPROVED", "--summary", "x",
                   ok=False)  # --claim is refused where it cannot apply
        self.micro("done", "MT-002")

    def test_malformed_micro_file_is_recoverable(self):
        """Review F2/F3/F6: parseable but wrong-shaped state, and a planted .gitignore symlink."""
        self.micro("new", cas=False)
        for broken in ("[]", '{"revision": 1}', '{"requirements_source": ".axiom/request.md", "tasks": null}'):
            (self.root / ".axiom" / "tasks.json").write_text(broken)
            self.assertIn("micro unreadable", self.run_tool("status"))  # Macro status unaffected
            self.run_tool("--micro", "new", ok=False)
            self.run_tool("--micro", "new", "--cancel", "broken draft")
        outside = Path(tempfile.mkdtemp())
        self.addCleanup(shutil.rmtree, outside)
        (self.root / ".axiom" / ".gitignore").unlink()
        try:
            os.symlink(outside / "planted", self.root / ".axiom" / ".gitignore")
        except OSError:
            self.skipTest("symlinks unavailable")
        self.micro("new", "--cancel", "again")
        self.assertFalse((outside / "planted").exists())
        self.assertFalse((self.root / ".axiom" / ".gitignore").is_symlink())

    def raw(self, *args):
        return subprocess.run([sys.executable, str(self.tool), "--root", str(self.root), *args],
                              capture_output=True, text=True, env=ENV)

    def test_approve_needs_the_fingerprint_shown_to_the_user(self):
        self.micro("new", cas=False)
        self.plan()
        fp, rev = self.fingerprint(), str(self.data()["revision"])
        wrong = ("0" if fp[0] != "0" else "1") * 12
        for extra in ((), ("--fingerprint", ""), ("--fingerprint", fp[:11]), ("--fingerprint", wrong)):
            self.run_tool("--micro", "--expect-revision", rev, "approve", "--by", "u", "--summary", "x", *extra, ok=False)
        self.run_tool("--micro", "--expect-revision", rev, "approve", "--by", "u", "--summary", "x", "--fingerprint", fp)
        with open(self.root / ".axiom" / "request.md", "a") as h:
            h.write("changed scope\n")
        new = self.fingerprint()  # shown even while the changed plan refuses every write
        self.assertNotEqual(new, fp)
        self.micro("approve", "--by", "u", "--summary", "old plan", "--fingerprint", fp, ok=False)
        self.micro("approve", "--by", "u", "--summary", "new plan", "--fingerprint", new)

    def test_who_decides_is_checked_by_the_go_cli(self):
        """M7-GATE I2: next to a backlog that lists who decides, or has agents, this tool approves for nobody."""
        path = self.root / "tasks.json"
        original = path.read_text(encoding="utf-8")
        self.micro("new", cas=False)
        self.plan()
        approve = ("approve", "--by", "agent", "--summary", "x", "--fingerprint", self.fingerprint())
        listed = json.dumps({**json.loads(original), "authorized_people": ["ada"]})
        for text in (listed, json.dumps({**json.loads(original), "authorized_people": []}), json.dumps({**json.loads(original), "process": {"agents": ["agent"]}}),
                     json.dumps(json.loads(listed), separators=(",", ":")), json.dumps(json.loads(listed), separators=(",", " : ")), "<<<<<<< HEAD\n" + listed):
            path.write_text(text, encoding="utf-8")
            self.assertIn("approve with `axiom --micro approve`", self.micro(*approve, ok=False))
        path.write_text(listed, encoding="utf-8")
        self.git("add", "tasks.json")
        self.git("commit", "-qm", "who decides")
        for text in (original, ""):  # an older or damaged file does not hide the list of the work's branch
            path.write_text(text, encoding="utf-8")
            self.assertIn("approve with `axiom --micro approve`", self.micro(*approve, ok=False))
        path.write_text(original, encoding="utf-8")
        self.git("add", "tasks.json")
        self.git("commit", "-qm", "no list")
        self.micro(*approve)

    def test_a_legitimate_backlog_is_not_taken_for_a_governed_one(self):
        """M7-GATE J2: the committed backlog is UTF-8 whatever the code page, and `process` counts only as a key."""
        path = self.root / "tasks.json"
        data = json.loads(path.read_text(encoding="utf-8"))
        data["project"], data["sub_process"] = "process", "x"
        data["tasks"][0]["title"] = 'Perch\u00e9 \u201cprocess\u201d: "process": \u0141\u00f3d\u017a \u2192 \u65e5\u672c'
        ascii_only = {"LC_ALL": "C", "PYTHONUTF8": "0", "PYTHONCOERCECLOCALE": "0", "PYTHONIOENCODING": "utf-8"}
        with mock.patch.dict(ENV, ascii_only):
            for text in (json.dumps(data, ensure_ascii=False, indent=2), json.dumps(data, ensure_ascii=False, separators=(",", ":"))):
                path.write_text(text, encoding="utf-8")
                self.git("add", "tasks.json")
                self.git("commit", "-qm", "accents")
                again = (self.root / ".axiom" / "tasks.json").exists()
                self.micro("new", *(("--cancel", "again") if again else ()), cas=again)
                self.plan()
                approve = ("approve", "--by", "u", "--summary", "x", "--fingerprint", self.fingerprint())
                self.micro(*approve)
            data["authorized_people"] = ["Zo\u00eb"]
            path.write_text(json.dumps(data, ensure_ascii=False), encoding="utf-8")
            self.git("add", "tasks.json")
            self.git("commit", "-qm", "who decides")
            path.unlink()  # only the committed one is left to say it
            self.assertIn("approve with `axiom --micro approve`", self.micro(*approve, ok=False))

    @unittest.skipIf(os.name == "nt", "names of files are UTF-8 there")
    def test_names_outside_ascii_do_not_hide_who_decides(self):
        """MT-002 K1: branches and folders with accents, in locales of 8 bits and with a name or a text that is not UTF-8."""
        locales = Path(tempfile.mkdtemp())
        self.addCleanup(shutil.rmtree, locales)
        envs = {"utf-8": {"PYTHONUTF8": "1"},  # `new` fails there on a branch with accents, as before
                "ascii": {"LC_ALL": "C", "PYTHONUTF8": "0", "PYTHONCOERCECLOCALE": "0", "PYTHONIOENCODING": "utf-8:replace"}}
        for charset in ("ISO-8859-1", "CP1252"):
            if shutil.which("localedef") and subprocess.run(["localedef", "-c", "-i", "en_US", "-f", charset, str(locales / f"xx_{charset}")],
                                                            capture_output=True).returncode in (0, 1) and (locales / f"xx_{charset}").exists():
                envs[charset] = {"LOCPATH": str(locales), "LC_ALL": f"xx_{charset}", "PYTHONUTF8": "0", "PYTHONIOENCODING": "utf-8:replace"}
        top, original = self.root, (self.root / "tasks.json").read_text(encoding="utf-8")
        self.addCleanup(setattr, self, "root", top)
        listed = json.dumps({**json.loads(original), "authorized_people": ["ada"]}).encode()
        for name, env in envs.items():
            with self.subTest(name), mock.patch.dict(ENV, env):
                repo = locales / f"perch\u00e9-{name}"
                shutil.copytree(top, repo)
                self.root = repo / "app"
                shutil.copytree(top, self.root, ignore=shutil.ignore_patterns(".git"))
                self.git("checkout", "-qb", name if name == "ascii" else f"perch\u00e9-{name}")
                self.git("add", ".")
                self.git("commit", "-qm", "legitimate")
                self.micro("new", cas=False)
                self.plan()
                approve = ("approve", "--by", "nobody", "--summary", "x", "--fingerprint", self.fingerprint())
                self.micro(*approve)
                self.micro("claim", "MT-001", "--owner", "dev")
                (self.root / "tasks.json").write_bytes(listed + b"\xff")
                self.git("add", "tasks.json")
                self.git("commit", "-qm", "who decides, and a byte that is not UTF-8")
                (self.root / "tasks.json").unlink()
                self.assertIn("approve with `axiom --micro approve`", self.micro(*approve, ok=False))

    def test_who_decides_in_a_project_of_a_subdirectory(self):
        """M7-GATE J5: the backlog committed beside the project counts, not the one at the top of the repository."""
        listed = json.loads((self.root / "tasks.json").read_text(encoding="utf-8"))
        listed["authorized_people"] = ["ada"]
        sub = self.root / "app"
        shutil.copytree(self.root, sub, ignore=shutil.ignore_patterns(".git", ".axiom", "app"))
        top, self.root = self.root, sub
        self.addCleanup(setattr, self, "root", top)
        self.git("add", ".")
        self.git("commit", "-qm", "project in app/")
        self.micro("new", cas=False)
        self.plan()
        approve = ("approve", "--by", "u", "--summary", "x", "--fingerprint", self.fingerprint())
        (top / "tasks.json").write_text(json.dumps(listed), encoding="utf-8")
        subprocess.run(["git", "-C", str(top), "commit", "-qam", "list at the top"], check=True)
        self.micro(*approve)
        (sub / "tasks.json").write_text(json.dumps(listed), encoding="utf-8")
        self.git("add", "tasks.json")
        self.git("commit", "-qm", "list in app/")
        (sub / "tasks.json").unlink()
        self.assertIn("approve with `axiom --micro approve`", self.micro(*approve, ok=False))

    def test_new_plan_waits_for_a_due_retrospective(self):
        """D014: a Macro retrospective holds a new Micro plan, not a running one; another tasks.json holds nothing."""
        path = self.root / "tasks.json"
        original = path.read_text(encoding="utf-8")
        data = json.loads(original)
        data["execution_policy"]["retrospective"] = {"due": ["M1"]}
        path.write_text(json.dumps(data), encoding="utf-8")
        self.micro("new", cas=False)
        self.plan()
        approve = ("approve", "--by", "u", "--summary", "x", "--fingerprint", self.fingerprint())
        self.assertIn("no new plan starts", self.micro(*approve, ok=False))
        path.write_text("[]", encoding="utf-8")
        self.micro(*approve)
        data["execution_policy"]["retrospective"] = {"recorded": [{"milestone": "M1", "sha256": "s", "changes": [{"id": "X"}]}]}
        path.write_text(json.dumps(data), encoding="utf-8")
        self.assertIn("proposes X", self.micro(*approve, ok=False))  # approved, never started: another plan is new
        micro = self.data()
        micro["tasks"][0]["attempt"] = 1
        (self.root / ".axiom" / "tasks.json").write_text(json.dumps(micro), encoding="utf-8")
        self.micro(*approve)
        micro = self.data()
        micro["tasks"][0]["attempt"] = 0
        (self.root / ".axiom" / "tasks.json").write_text(json.dumps(micro), encoding="utf-8")
        data["process"] = {"decisions": [{"milestone": "M1", "plan_sha256": "s", "change": "X"}]}
        path.write_text(json.dumps(data), encoding="utf-8")
        self.assertIn("approve with `axiom --micro approve`", self.micro(*approve, ok=False))  # decided: Axiom checks who approves

    def test_one_approval_runs_the_work_past_a_blocked_microtask(self):
        """One approval authorizes every microtask; one waiting for a user decision is blocked without stopping
        the independent one; the gate waits for it; a new process resumes from `--micro status` alone."""
        self.micro("new", cas=False)
        d = self.data()
        d["tasks"] = [microtask("MT-001", "STANDARD", "A", []), microtask("MT-002", "FAST", None, []),
                      microtask("MT-003", "DEEP", "FINAL", ["MT-001", "MT-002"])]
        d["milestones"][0]["task_count"] = 3
        d["execution_policy"]["gates"] = {"MICRO": "MT-003"}
        (self.root / ".axiom" / "tasks.json").write_text(json.dumps(d, indent=2) + "\n", encoding="utf-8")
        with open(self.root / ".axiom" / "request.md", "a", encoding="utf-8") as h:
            h.write("".join(f'\n<a id="mt-00{i}"></a>\nstep {i}\n' for i in (1, 2, 3)))
        self.micro("approve", "--by", "user", "--summary", "plan ok")
        self.micro("claim", "MT-001", "--owner", "dev")
        self.submit("MT-001", self.evidence("1.md"))
        self.micro("--claim", self.claim_id("MT-001"), "block", "MT-001", "--reason", "needs a user decision",
                   "--unblock", "user decides", "--continue-with", "MT-002")
        self.micro("claim", "MT-002", "--owner", "dev")
        self.submit("MT-002", self.evidence("2.md"))
        self.micro("done", "MT-002")
        self.micro("claim", "MT-003", "--owner", "dev", ok=False)  # the gate waits for the blocked microtask
        self.micro("unblock", "MT-001", "--reason", "user decided")
        self.micro("claim", "MT-001", "--owner", "dev")
        old_claim, old_rev = self.claim_id("MT-001"), self.data()["revision"]
        self.micro("--claim", old_claim, "release", "MT-001", "--reason", "session lost")
        self.micro("claim", "MT-001", "--owner", "dev2")
        # a new session knows only `--micro status`
        status = self.micro("status", cas=False)
        rev, claim = re.search(r"^rev (\d+)", status)[1], re.search(r"MT-001 .*claim=(\S+)", status)[1]
        self.commit("MT-001 again")
        ev = ["submit", "MT-001", "--evidence", "MT-001-AC01", self.evidence("1b.md"), "PASS"]
        for stale in (("--expect-revision", str(old_rev), "--claim", claim), ("--expect-revision", rev, "--claim", old_claim)):
            r = self.raw("--micro", *stale, *ev)
            self.assertEqual((r.returncode, "CONFLICT" in r.stderr), (3, True), r.stdout + r.stderr)
        self.run_tool("--micro", "--expect-revision", rev, "--claim", claim, *ev)
        self.micro("review", "MT-001", "--reviewer", "rev", "--result", "APPROVED", "--summary", "ok")
        self.micro("done", "MT-001")
        self.micro("claim", "MT-003", "--owner", "dev2")
        self.submit("MT-003", self.evidence("3.md"))
        self.micro("review", "MT-003", "--reviewer", "rev", "--result", "APPROVED", "--summary", "matches request")
        self.micro("done", "MT-003")
        self.assertIn("micro completed", self.micro("status", cas=False))
        commands = [json.loads(line)["command"] for line in (self.root / ".axiom" / "events.jsonl").read_text().splitlines()]
        self.assertEqual(commands.count("approve"), 1)

    def generated_project_rules_and_macro_cycle(self):
        """The distributed instructions carry the same Autonomy rules and D007; the generated tracker runs an
        authorized backlog past a task waiting for the owner, and refuses stale claims and revisions."""
        root = self.root
        protocol = (root / "docs" / "DEVELOPMENT-PROTOCOL.md").read_text(encoding="utf-8")
        self.assertEqual(autonomy(protocol), autonomy((REPO / "docs" / "DEVELOPMENT-PROTOCOL.md").read_text(encoding="utf-8")))
        self.assertIn("## Findings and review closure (D007)", protocol)
        self.assertIn("Review closure (D007)", (root / "docs" / "DEFINITION-OF-DONE.md").read_text(encoding="utf-8"))
        self.assertIn("start the fresh-context reviewer yourself", (root / "CLAUDE.md").read_text(encoding="utf-8"))
        agents = (root / "AGENTS.md").read_text(encoding="utf-8")
        self.assertIn("fast-forward merge", agents)
        for text in (protocol, agents):
            for stale in ("<integration-branch>", "Two unsuccessful repairs", "Do not begin another task", "for automation"):
                self.assertNotIn(stale, text)
        spec = "# r\n" + "".join(f'<a id="t-00{i}"></a>\nspec {i}\n' for i in (1, 2, 3))
        (root / "docs" / "TASKS.md").write_text(spec, encoding="utf-8")
        d = json.loads((root / "tasks.json").read_text(encoding="utf-8"))
        tasks = [microtask("T-001", "STANDARD", "X", []), microtask("T-002", "STANDARD", "Y", []),
                 microtask("T-003", "DEEP", "GATE", ["T-001", "T-002"])]
        for t in tasks:
            t.update(milestone="M1", specification=None)
        d.update(tasks=tasks, milestones=[{"id": "M1", "task_count": 3}], authorized_milestones=["M1"],
                 requirements_sha256=hashlib.sha256(spec.encode()).hexdigest())
        d["execution_policy"]["gates"] = {"M1": "T-003"}
        (root / "tasks.json").write_text(json.dumps(d, indent=2) + "\n", encoding="utf-8")
        self.git("add", "--", "docs", "tasks.json")
        self.git("commit", "-q", "-m", "backlog")
        (root / "ev.md").write_text("ok\n")
        self.git("add", "--", "ev.md")
        self.git("commit", "-q", "-m", "evidence")

        def w(*args, ok=True):
            data = json.loads((root / "tasks.json").read_text())
            claim = []
            if args[0] in ("submit", "block", "release"):
                claim = ["--claim", next(t for t in data["tasks"] if t["id"] == args[1])["claim_id"]]
            return self.run_tool("--expect-revision", str(data["revision"]), *claim, *args, ok=ok)

        w("claim", "T-001", "--owner", "coord")
        w("submit", "T-001", "--evidence", "T-001-AC01", "ev.md", "NOT_RUN")  # reserved to the owner
        w("block", "T-001", "--reason", "owner decision", "--unblock", "owner decides", "--continue-with", "T-002")
        stale = self.raw("--expect-revision", "1", "claim", "T-002", "--owner", "late")
        self.assertEqual((stale.returncode, "CONFLICT" in stale.stderr), (3, True))
        w("claim", "T-002", "--owner", "coord")
        w("submit", "T-002", "--evidence", "T-002-AC01", "ev.md", "PASS")
        w("review", "T-002", "--reviewer", "rev", "--result", "APPROVED", "--summary", "ok")
        w("done", "T-002")
        w("claim", "T-003", "--owner", "coord", ok=False)  # the gate waits for the owner's task
        self.assertIn("BLOCKED     T-001", self.run_tool("status"))

    def test_generated_project_and_dogfooding_on_axiom_clone(self):
        """AC03: the tracker generated by axiom.py and the committed Axiom tracker both run a full Micro work."""
        base = self.root
        try:
            project = base / "generated"
            subprocess.run([sys.executable, str(REPO / "axiom.py"), "init", str(project)], check=True, capture_output=True)
            subprocess.run(["git", "-C", str(project), "init", "-q", "-b", "main"], check=True, env=ENV)
            subprocess.run(["git", "-C", str(project), "add", "--", "."], check=True, env=ENV)
            subprocess.run(["git", "-C", str(project), "commit", "-q", "-m", "init"], check=True, env=ENV)
            self.root, self.tool = project, project / "scripts" / "tasks.py"
            self.generated_project_rules_and_macro_cycle()
            self.complete()
            clone = base / "axiom-clone"
            subprocess.run(["git", "clone", "-q", str(REPO), str(clone)], check=True, env=ENV, capture_output=True)
            self.root, self.tool = clone, clone / "scripts" / "tasks.py"
            self.git("checkout", "-q", "-B", "main")
            tracker = json.loads((clone / "tasks.json").read_text(encoding="utf-8"))
            lite(tracker)
            (clone / "tasks.json").write_text(json.dumps(tracker, indent=2, ensure_ascii=False) + "\n", encoding="utf-8")
            self.git("commit", "-q", "--allow-empty", "-am", "without what only the Go CLI writes")
            macro = (self.root / "tasks.json").read_bytes()
            self.complete()
            self.assertEqual((self.root / "tasks.json").read_bytes(), macro)
            self.assertIn("OK rev", self.run_tool("validate"))

        finally:
            self.root = base  # tearDown removes the original temporary repository

if __name__ == "__main__":
    unittest.main()
