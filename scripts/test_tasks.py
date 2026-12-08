#!/usr/bin/env python3
"""Self-test for scripts/tasks.py on a temporary copy of the backlog (stdlib only)."""
import json
import os
import shutil
import subprocess
import sys
import tempfile
import time
import unittest
from pathlib import Path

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
        (self.root / "tasks.json").write_text(json.dumps(data, indent=2, ensure_ascii=False) + "\n", encoding="utf-8")
        for name in ("AXIOM-TASKS.md", "DECISIONS.md"):
            shutil.copy(REPO / "docs" / name, self.root / "docs")
        self.git("init", "-q", "-b", "main")
        self.commit("base")
        (self.root / "evidence.md").write_text("evidence\n")

    def tearDown(self):
        shutil.rmtree(self.root)

    def git(self, *args):
        subprocess.run(["git", "-C", str(self.root), *args], check=True, env=ENV, capture_output=True)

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

    def task(self, tid):
        return next(t for t in json.loads((self.root / "tasks.json").read_text())["tasks"] if t["id"] == tid)

    def submit(self, tid):
        self.commit(tid)
        self.run_tool("submit", tid, "--evidence", f"{tid}-AC01", "evidence.md", "PASS",
                      "--evidence", f"{tid}-AC02", "evidence.md", "PASS")

    def test_block_lifecycle(self):
        self.assertIn("OK rev", self.run_tool("validate"))
        self.run_tool("claim", "AXI-002", "--owner", "dev", ok=False)  # AXI-001 not submitted yet
        self.run_tool("claim", "AXI-001", "--owner", "dev")
        self.submit("AXI-001")
        self.assertIn("provisional AXI-002", self.run_tool("ready"))
        self.run_tool("claim", "AXI-002", "--owner", "dev")
        self.submit("AXI-002")
        self.run_tool("claim", "AXI-003", "--owner", "dev", ok=False)  # gate needs DONE deps
        self.run_tool("done", "AXI-001", ok=False)  # block review pending
        self.run_tool("review", "AXI-001", "--reviewer", "dev", "--result", "APPROVED", "--summary", "x", ok=False)
        self.run_tool("review", "AXI-001", "AXI-002", "--reviewer", "rev", "--result", "APPROVED", "--summary", "ok")
        self.run_tool("done", "AXI-002", ok=False)  # AXI-001 still REVIEW
        self.run_tool("done", "AXI-002", "AXI-001")
        self.assertEqual(self.task("AXI-002")["status"], "DONE")
        self.assertEqual(self.task("AXI-002")["review"]["type"], "block")
        self.assertIn("ready       AXI-003", self.run_tool("ready"))
        self.assertIn("OK rev", self.run_tool("validate"))

    def test_rework_and_cas(self):
        self.run_tool("claim", "AXI-001", "--owner", "dev")
        self.submit("AXI-001")
        self.run_tool("review", "AXI-001", "--reviewer", "rev", "--result", "CHANGES_REQUESTED", "--summary", "fix")
        self.assertEqual(self.task("AXI-001")["status"], "IN_PROGRESS")
        self.run_tool("--expect-revision", "1", "release", "AXI-001", "--reason", "x", ok=False)
        self.run_tool("release", "AXI-001", "--reason", "reassign")
        t = self.task("AXI-001")
        self.assertEqual((t["status"], t["claim_id"], t["attempt"]), ("TODO", None, 1))
        self.assertEqual(len(t["previous_attempts"]), 1)

    def test_rejected_dependency_invalidates_dependent_review(self):
        self.run_tool("claim", "AXI-001", "--owner", "dev")
        self.submit("AXI-001")
        self.run_tool("claim", "AXI-002", "--owner", "dev")
        self.submit("AXI-002")
        self.run_tool("review", "AXI-002", "--reviewer", "rev", "--result", "APPROVED", "--summary", "ok")
        out = self.run_tool("review", "AXI-001", "--reviewer", "rev", "--result", "CHANGES_REQUESTED", "--summary", "no")
        self.assertIn("AXI-002", out)
        self.assertIsNone(self.task("AXI-002")["review"])
        self.submit("AXI-001")  # rework resubmitted
        self.run_tool("review", "AXI-001", "--reviewer", "rev", "--result", "APPROVED", "--summary", "ok")
        self.run_tool("done", "AXI-001", "AXI-002", ok=False)  # AXI-002 must be re-reviewed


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
        return self.run_tool("--micro", *rev, *args, ok=ok)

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

    def test_revision_monotonic_when_previous_state_is_lost(self):
        """FM1: a work whose revision outran the clock, then lost or corrupted its tasks.json."""
        folder, outrun_clock = self.root / ".axiom", self.outrun_clock

        def assert_fenced(stale):
            self.assertGreater(self.data()["revision"], stale)
            self.plan()
            self.assertIn(f"expected {stale}", self.run_tool("--micro", "--expect-revision", str(stale), "approve",
                                                             "--by", "u", "--summary", "stale", ok=False))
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
                                                             "--by", "u", "--summary", "stale", ok=False))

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
                                            "approve", "--by", "u", "--summary", "again"), 3)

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
        self.run_tool("claim", "AXI-001", "--owner", "dev")
        self.commit("x")
        self.run_tool("submit", "AXI-001", "--evidence", "AXI-001-AC01", self.evidence("m.md"), "PASS", ok=False)
        self.run_tool("submit", "AXI-001", "--evidence", "AXI-001-AC01", "evidence.md", "PASS", ok=False)  # not committed
        self.commit("evidence")
        self.run_tool("submit", "AXI-001", "--evidence", "AXI-001-AC01", "evidence.md", "PASS",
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
        # a gate head that does not contain the implementation, merged later, cannot close the work
        self.git("checkout", "-q", base)
        self.micro("claim", "MT-002", "--owner", "dev")
        self.submit("MT-002", self.evidence("gate.md"))
        self.micro("review", "MT-002", "--reviewer", "rev", "--result", "APPROVED", "--summary", "x")
        self.git("checkout", "-q", "main")
        self.git("merge", "-q", "--no-ff", "-m", "merge", self.data()["tasks"][2]["head_sha"])
        self.assertIn("does not contain", self.micro("done", "MT-002", ok=False))
        self.micro("--claim", "x", "review", "MT-002", "--reviewer", "rev", "--result", "APPROVED", "--summary", "x",
                   ok=False)  # --claim is refused where it cannot apply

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
            self.complete()
            clone = base / "axiom-clone"
            subprocess.run(["git", "clone", "-q", str(REPO), str(clone)], check=True, env=ENV, capture_output=True)
            self.root, self.tool = clone, clone / "scripts" / "tasks.py"
            self.git("checkout", "-q", "-B", "main")
            macro = (self.root / "tasks.json").read_bytes()
            self.complete()
            self.assertEqual((self.root / "tasks.json").read_bytes(), macro)
            self.assertIn("OK rev", self.run_tool("validate"))

        finally:
            self.root = base  # tearDown removes the original temporary repository

if __name__ == "__main__":
    unittest.main()
