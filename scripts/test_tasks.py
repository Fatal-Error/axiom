#!/usr/bin/env python3
"""Self-test for scripts/tasks.py on a temporary copy of the backlog (stdlib only)."""
import json
import os
import shutil
import subprocess
import sys
import tempfile
import unittest
from pathlib import Path

REPO = Path(__file__).resolve().parent.parent
TOOL = REPO / "scripts" / "tasks.py"
ENV = dict(os.environ, GIT_CONFIG_GLOBAL=os.devnull, GIT_CONFIG_NOSYSTEM="1",
           GIT_AUTHOR_NAME="t", GIT_AUTHOR_EMAIL="t@example.invalid",
           GIT_COMMITTER_NAME="t", GIT_COMMITTER_EMAIL="t@example.invalid")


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


if __name__ == "__main__":
    unittest.main()
