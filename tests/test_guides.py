#!/usr/bin/env python3
"""AXI-037: every command of the guides is run, with the installed distribution.

    python3 tests/test_guides.py [-v]        GUIDE_LOG=FILE keeps commands and exit codes

- docs/SKILLS-GUIDE.md: its `sh` blocks, line by line and in order, on a Python project.
- docs/OPERATING-GUIDE.md and README.md: they show alternatives and placeholders, so
  scenarios run every command there with every flag, and a check finds what is missing.
- Upgrade: a project and a customized one, made by the released 0.2.2, are updated.
"""
import hashlib, json, os, re, shlex, shutil, subprocess, sys, tarfile, tempfile, unittest
from pathlib import Path

sys.path.insert(0, str(Path(__file__).resolve().parent))
from test_dist import ROOT, tree  # noqa: E402
from test_init_gate import ARCH, GIT, OS, repo  # noqa: E402

VERSION = re.search(r'Version = "([^"]+)"', (ROOT / "templates" / "templates.go").read_text())[1]
SKILLS = ROOT / "docs" / "SKILLS-GUIDE.md"
RAN, LOG = [], []


def blocks(path, lang):
    return re.findall(r"^ *```" + lang + r"\n(.*?)^ *```", path.read_text(encoding="utf-8"), re.S | re.M)


def shape(argv):
    """(command, flags): ('retrospective vote', {'--milestone', ...})."""
    words = [a for a in argv if not a.startswith("-")]
    micro = "--micro " if argv[:1] == ["--micro"] else ""
    subs = {"skills", "measure", "retrospective", "run"}
    name = " ".join(words[:2] if words and words[0] in subs else words[:1])
    return micro + name, {a.split("=")[0] for a in argv if a.startswith("--")} - {"--micro"}


class Project:
    """A repository driven by the installed binary: fills in N, F, C, SHA and ID."""

    def __init__(self, case, root, binary, env):
        self.case, self.root, self.bin, self.env = case, root, binary, env
        self.fingerprint = self.claim = ""
        self.seats = []

    def git(self, *args):
        return subprocess.run(GIT + ["-C", str(self.root), *args], check=True, capture_output=True, text=True).stdout.strip()

    def commit(self, message="work"):
        self.git("add", "-A")
        self.git("commit", "-qm", message, "--allow-empty")
        return self.git("rev-parse", "HEAD")

    def write(self, rel, text):
        path = self.root / rel
        path.parent.mkdir(parents=True, exist_ok=True)
        path.write_text(text, encoding="utf-8")

    def state(self, micro=False):
        return json.loads((self.root / (".axiom/tasks.json" if micro else "tasks.json")).read_text(encoding="utf-8"))

    def run(self, *argv, code=0):
        p = subprocess.run([str(self.bin), *argv], cwd=self.root, env=self.env, stdin=subprocess.DEVNULL,
                           capture_output=True, text=True, timeout=120)
        LOG.append(f"exit {p.returncode}  axiom {shlex.join(argv)}")
        self.case.assertEqual(code, p.returncode, f"{argv}\n{p.stdout[-1500:]}{p.stderr}")
        RAN.append(shape(list(argv)))
        try:
            data = json.loads(p.stdout)["data"]
        except ValueError:
            return p.stdout  # --markdown
        for key in (data, data.get("proposal") or {}, data.get("micro") or {}):
            self.fingerprint = key.get("fingerprint") or self.fingerprint
        if argv[0 if argv[0] != "--micro" else 1] == "claim":
            self.claim = re.search(r'"claim_id": "([^"]+)"', p.stdout)[1]
        if data.get("team"):
            self.seats = data["team"]["seats"]
        return data

    def fill(self, argv):
        micro, out = argv[0] == "--micro", []
        for i, a in enumerate(argv):
            before = argv[i - 1] if i else ""
            out.append({"--expect-revision": lambda: str(self.state(micro)["revision"]), "--fingerprint": lambda: self.fingerprint[:12],
                        "--claim": lambda: self.claim, "--head": lambda: self.git("rev-parse", "HEAD"),
                        "--integrated": lambda: self.git("rev-parse", "HEAD")}.get(before, lambda: a)())
        return out


@unittest.skipUnless(OS and ARCH, "needs Linux or macOS on amd64/arm64")
class Guides(unittest.TestCase):
    @classmethod
    def setUpClass(cls):
        cls.tmp = Path(tempfile.mkdtemp(prefix="axiom-guides-"))
        cls.home = cls.tmp / "home"
        cls.home.mkdir()
        cls.env = {"HOME": str(cls.home), "PATH": os.environ["PATH"]}
        name = f"axiom-{VERSION}"
        (cls.tmp / "build").mkdir()
        cls.dist = cls.tmp / name
        cls.sh(cls, [sys.executable, "scripts/dist.py", "--version", VERSION, "--targets", f"{OS}/{ARCH}", "--out", str(cls.tmp / "build" / name)], ROOT, os.environ)
        with tarfile.open(cls.tmp / f"{name}.tar.gz", "w:gz") as t:
            t.add(cls.tmp / "build" / name, name)
        digest = hashlib.sha256((cls.tmp / f"{name}.tar.gz").read_bytes()).hexdigest()
        (cls.tmp / f"{name}.tar.gz.sha256").write_text(f"{digest}  {name}.tar.gz\n")
        checksum = ["sha256sum", "-c"] if shutil.which("sha256sum") else ["shasum", "-a", "256", "-c"]
        for argv in ([*checksum, f"{name}.tar.gz.sha256"], ["tar", "-xzf", f"{name}.tar.gz"], ["sh", f"{name}/install.sh"]):
            cls.sh(cls, argv, cls.tmp, cls.env)
        cls.bin = cls.home / ".local" / "bin" / "axiom"

    def sh(self, argv, cwd, env):
        p = subprocess.run(argv, cwd=cwd, env=env, capture_output=True, text=True)
        LOG.append(f"exit {p.returncode}  {shlex.join([Path(argv[0]).name, *argv[1:]])}")
        if p.returncode:
            raise RuntimeError(p.stdout + p.stderr)

    @classmethod
    def tearDownClass(cls):
        cls.sh(cls, ["sh", str(cls.dist / "install.sh"), "--uninstall"], cls.tmp, cls.env)
        assert not cls.bin.exists(), "uninstall left the binary"
        shutil.rmtree(cls.tmp)
        if os.environ.get("GUIDE_LOG"):
            Path(os.environ["GUIDE_LOG"]).write_text("\n".join(LOG).replace(str(cls.tmp), "TMP").replace(str(ROOT), "REPO") + "\n", encoding="utf-8")

    def project(self, name, files, binary=None):
        LOG.append(f"# {name}")
        return Project(self, repo(self.tmp / name, files), binary or self.bin, self.env)

    def backlog(self, p):
        """Two milestones as OPERATING-GUIDE section 4 says, authorized."""
        spec = "# Requirements\n"
        tasks = []
        for tid, m, mode, block, deps in (("APP-001", "M1", "STANDARD", "M1-A", []), ("APP-002", "M1", "DEEP", "M1-GATE", ["APP-001"]),
                                          ("APP-003", "M2", "DEEP", "M2-A", ["APP-002"]), ("APP-004", "M2", "DEEP", "M2-GATE", ["APP-003"])):
            spec += f'\n<a id="{tid.lower()}"></a>\n### {tid}\n\nWork.\n'
            tasks.append({"id": tid, "milestone": m, "title": tid, "priority": "P1", "dependencies": deps,
                          "specification": f"docs/TASKS.md#{tid.lower()}", "deliverable": "d",
                          "acceptance_criteria": [{"id": f"{tid}-AC01", "description": "works"}],
                          "execution_mode": mode, "mode_rationale": "why", "review_block": block})
        tasks[0]["acceptance_criteria"][0]["evidence_type"] = "unit-test"
        tasks[2].update(category="docs", risk="low")
        p.write("docs/TASKS.md", spec)
        p.write("plan.json", json.dumps({"format": "axiom-plan", "version": 1, "requirements_sha256": hashlib.sha256(spec.encode()).hexdigest(),
                                         "milestones": [{"id": "M1", "gate": "APP-002"}, {"id": "M2", "gate": "APP-004"}], "tasks": tasks}))
        p.run("import", "--format", "plan", "--from", "plan.json")
        p.run(*p.fill(["import", "--format", "plan", "--from", "plan.json", "--apply", "--expect-revision", "N"]))
        raw = (p.root / "tasks.json").read_text(encoding="utf-8")
        p.write("tasks.json", re.sub(r'"authorized_milestones": \[\]', '"authorized_milestones": ["M1", "M2"]', raw))
        p.run("validate")
        p.commit("backlog")

    def micro(self, p):
        """A draft of one microtask and its gate."""
        d = p.state(micro=True)
        p.write(".axiom/request.md", '# Request\n\nx\n\n<a id="mt-001"></a>\n## MT-001\n\nx\n\n<a id="mt-002"></a>\n## MT-002\n\nx\n')
        task = lambda i, deps, mode: {
            "id": f"MT-00{i}", "milestone": "MICRO", "title": "t", "priority": "P1", "dependencies": deps, "specification": f".axiom/request.md#mt-00{i}",
            "deliverable": "d", "acceptance_criteria": [{"id": f"MT-00{i}-AC01", "description": "works"}], "execution_mode": mode, "mode_rationale": "r",
            "review_block": f"B{i}", "status": "TODO", "attempt": 0, "evidence": [], **dict.fromkeys(
                ("owner", "claim_id", "branch", "worktree", "base_sha", "head_sha", "integrated_sha", "review", "blocker", "claimed_at", "updated_at"))}
        d["tasks"] = [task(1, [], "STANDARD"), task(2, ["MT-001"], "DEEP")]
        d["milestones"], d["execution_policy"]["gates"] = [{"id": "MICRO", "task_count": 2}], {"MICRO": "MT-002"}
        p.write(".axiom/tasks.json", json.dumps(d, indent=2))

    def retrospective(self, p):
        """What the agent writes in the draft: three proposals."""
        rel = ".axiom/retrospectives/M1.json"
        plan = json.loads((p.root / rel).read_text(encoding="utf-8"))
        plan["summary"], plan["rollback"] = "Reviews of documentation found nothing.", "Go back if findings.gate_only grows."
        plan["bottlenecks"] = [{"id": "B1", "metrics": ["levels.tasks"], "evidence": "docs/evidence", "cause": "every document reviewed as DEEP"}]
        plan["acceptance"] = [{"metric": "findings.gate_only", "op": "<=", "value": 0}]
        recalibration = {"kind": "review_recalibration", "category": "docs", "risk": "low", "from": "DEEP", "to": "STANDARD", "tasks": ["APP-003"]}
        plan["changes"] = [{"id": i, "bottlenecks": ["B1"], "current": "as now", "proposed": what, "rationale": "r", "risks": ["r"], "benefit": "b",
                            "quality_impact": "none"} for i, what in (("CH-1", recalibration), ("CH-2", "a checklist"), ("CH-3", "shorter briefs"))]
        p.write(rel, json.dumps(plan, indent=2))

    def test_skills_guide(self):
        p = self.project("skills", {"pyproject.toml": "[project]\nname = 'app'\n"})
        p.run("init", "--apply", "--integration-branch", "main", "--adapters", "claude")
        self.backlog(p)
        sources = {json.loads(s.split("---")[1])["id"]: s for s in blocks(SKILLS, "markdown")}
        self.assertEqual({"implement-go-team", "implement-python"}, set(sources))
        ran = 0
        for number, block in enumerate(blocks(SKILLS, "sh")):
            if number == 2:  # section 3: the files shown before the commands
                for sid, text in sources.items():
                    p.write(f".axiom/skills/{sid}/SKILL.src.md", text)
            for line in block.splitlines():
                command, _, note = line.partition("   # ")
                code = int(note.split()[1]) if note.startswith("exit ") else 0
                if command.startswith("git add"):
                    p.git(*shlex.split(command.split("&&")[0])[1:])
                    p.commit()
                    continue
                argv = shlex.split(command)
                self.assertEqual("axiom", argv[0], line)
                argv = argv[1:]
                self.before(p, argv)
                if argv[:2] == ["retrospective", "vote"]:
                    self.assertEqual(5, len(p.seats))
                    for seat in p.seats:
                        data = p.run(*p.fill([seat if a == "ID" else a for a in argv]))
                    self.assertEqual(("applied", "STANDARD"), (data["decision"]["outcome"], data["decision"]["tasks"][0]["to"]))
                else:
                    self.after(argv, p.run(*p.fill(argv), code=code))
                ran += 1
        print(f"\nSKILLS-GUIDE: {ran} commands run in order", file=sys.stderr)
        self.assertEqual("DEEP", p.state()["tasks"][2]["execution_mode"])  # rolled back
        self.assertEqual(sources["implement-python"], (p.root / ".axiom/skills/implement-python/SKILL.src.md").read_text(encoding="utf-8"))
        p.run("validate")

    def before(self, p, argv):
        """What a person or an agent does between two commands of the guide."""
        if argv[:2] == ["claim", "APP-001"]:
            p.commit("tracker")
            p.git("switch", "-qc", "work/app-001")
        elif argv[:2] == ["submit", "APP-001"]:
            p.write("docs/evidence/APP-001.md", "python3 -m unittest: exit 0\n")
            p.write("findings.json", json.dumps([{"id": "F1", "severity": "P3", "blocking": False, "category": "documentation", "phase": "implementation", "summary": "typo"}]))
            p.commit("app-001")
        elif argv[:2] == ["done", "APP-001"]:
            p.commit("tracker")
            p.git("switch", "-q", "main")
            p.git("merge", "-q", "--ff-only", "work/app-001")
        elif argv[:2] == ["done", "APP-002"]:
            self.cycle(p, "APP-002", "deep")
        elif argv[:2] == ["retrospective", "check"] and "--interim" not in argv:
            self.retrospective(p)
        elif argv[:1] == ["--micro"] and not (p.root / ".axiom/tasks.json").exists():
            p.run("--micro", "new")
            self.micro(p)

    def after(self, argv, data):
        """The outcomes the guide describes."""
        if argv[:2] == ["skills", "resolve"] and isinstance(data, dict) and data["resolved"]:
            role = argv[argv.index("--role") + 1]
            own = (self.tmp / "skills" / ".axiom" / "skills" / "implement-python").exists()
            if role != "retrospective":
                self.assertEqual("implement-python" if own and role == "implement" else f"{role}-generic", data["skill"]["id"])
        elif argv[:2] == ["done", "APP-002"]:
            self.assertEqual("M1", data["retrospectives"][0]["milestone"])

    def cycle(self, p, tid, kind, micro=()):
        """claim, submit and review of one task on the current branch."""
        p.run(*p.fill([*micro, "claim", tid, "--owner", "agent", "--branch", p.git("branch", "--show-current"), "--expect-revision", "N"]))
        evidence = f"docs/evidence/{tid}.md" if not micro else f".axiom/evidence/{tid}.md"
        p.write(evidence, "checked: exit 0\n")
        p.commit(tid)
        p.run(*p.fill([*micro, "submit", tid, "--claim", "C", "--head", "SHA", "--evidence", f"{tid}-AC01:{evidence}:PASS", "--expect-revision", "N"]))
        p.run(*p.fill([*micro, "review", tid, "--reviewer", "reviewer-1", "--result", "APPROVED", "--type", kind, "--summary", "ok", "--head", "SHA", "--expect-revision", "N"]))

    def test_operating_guide_and_readme(self):
        # sections 2 and 4: a new project, its backlog and one task
        p = self.project("app", {"README.md": "app\n", "go.mod": "module example.com/app\n\ngo 1.22\n", "main.go": "package main\n\nfunc main() {}\n"})
        for step in ("--plan", "--apply"):
            p.run("init", step, "--integration-branch", "main", "--adapters", "claude")
        for command in ("version", "validate", "doctor", "status", "ready", "handoff"):
            p.run(command)
        p.run("verify", "--approve")
        env = dict(p.env, PATH=str(ROOT / ".build" / "toolchain" / "go" / "bin") + os.pathsep + p.env["PATH"])
        p.env, plain = env, p.env
        p.run("verify")
        p.env = plain
        self.backlog(p)
        p.run("brief", "APP-001")
        n = lambda *a, **k: p.run(*p.fill([*a, "--expect-revision", "N"]), **k)
        n("claim", "APP-001", "--owner", "agent")
        n("block", "APP-001", "--claim", "C", "--reason", "waiting", "--unblock", "answer")
        n("unblock", "APP-001", "--reason", "answered")
        n("claim", "APP-001", "--owner", "agent")
        n("release", "APP-001", "--claim", "C", "--reason", "later")
        p.git("switch", "-qc", "work/app-001")
        n("claim", "APP-001", "--owner", "agent", "--branch", "work/app-001")
        p.write("docs/evidence/APP-001.md", "go test: exit 0\n")
        p.commit("app-001")
        n("submit", "APP-001", "--claim", "C", "--head", "SHA", "--evidence", "APP-001-AC01:docs/evidence/APP-001.md:PASS:unit-test")
        n("review", "APP-001", "--reviewer", "reviewer-1", "--result", "APPROVED", "--summary", "ok", "--head", "SHA")
        p.commit("tracker")
        p.git("switch", "-q", "main")
        p.git("merge", "-q", "--ff-only", "work/app-001")
        n("done", "APP-001", "--integrated", "SHA")
        n("reopen", "APP-001", "--reason", "defect")

        # section 5: one Micro work, with a worktree, on its branch
        p.commit("tracker")
        p.git("switch", "-qc", "feature/PROJ-1")
        p.run("--micro", "new")
        self.micro(p)
        for command in ("validate", "status"):
            p.run("--micro", command)
        n("--micro", "approve", "--by", "ada", "--summary", "plan ok", "--fingerprint", "F")
        tree1 = self.tmp / "wt-mt-001"
        p.git("worktree", "add", "-q", "-b", "micro/feature/PROJ-1/mt-001", str(tree1), "feature/PROJ-1")
        n("--micro", "claim", "MT-001", "--owner", "agent-1", "--worktree", str(tree1), "--root", str(p.root))
        n("--micro", "release", "MT-001", "--claim", "C", "--reason", "one agent is enough")
        for tid, kind in (("MT-001", "block"), ("MT-002", "deep")):
            self.cycle(p, tid, kind, micro=("--micro",))
            n("--micro", "done", tid, "--integrated", "SHA")
        n("--micro", "new")
        n("--micro", "new", "--cancel", "another request")

        # section 3: a project with its own files, Micro only, and a migration
        q = self.project("own", {"README.md": "x\n", "AGENTS.md": "# our rules\n"})
        for step in ("--plan", "--apply"):
            q.run("init", step, "--micro", "--adapters", "claude")
        q.run("doctor")
        self.assertEqual("# our rules\n", (q.root / "AGENTS.md").read_text())
        q.run("init", "--apply", "--integration-branch", "main")
        (q.root / "tasks.json").unlink()
        q.write("docs/SPEC.md", (ROOT / "internal/importer/testdata/SPEC.md").read_text(encoding="utf-8"))
        for apply in ([], ["--apply"]):
            q.run("import", "--format", "memento-v2", "--from", str(ROOT / "internal" / "importer" / "testdata" / "memento-v2.json"),
                  "--integration-branch", "main", *apply)

        ran = {}
        for name, flags in RAN:
            ran.setdefault(name, set()).update(flags)
        missing = []
        for path in (ROOT / "docs" / "OPERATING-GUIDE.md", ROOT / "README.md"):
            lines = [l for b in blocks(path, "(?:sh|powershell)") for l in b.splitlines()] + re.findall(r"`(axiom [^`]+)`", path.read_text(encoding="utf-8"))
            for line in lines:
                for part in line.split("  #")[0].replace("[", "").replace("]", "").split("&&"):
                    words = part.split()
                    if words[:1] != ["axiom"] or len(words) < 2:
                        continue
                    names = [words[1:]]
                    if "|" in words:  # `axiom status | ready | brief ID`
                        names = [[w] for w in words[1:] if re.fullmatch("[a-z]+", w)]
                    for argv in names:
                        name, flags = shape([a for a in argv if a != "…" and a != "..."])
                        if name not in ran or not flags <= ran[name]:
                            missing.append((path.name, " ".join(argv), sorted(flags - ran.get(name, set()))))
        self.maxDiff = None
        self.assertEqual([], missing)

    def test_upgrade_from_022_keeps_customizations(self):
        old = self.tmp / "old"
        old.mkdir()
        tar = subprocess.run(["git", "-C", str(ROOT), "archive", "v0.2.2"], capture_output=True)
        if tar.returncode:
            self.skipTest("tag v0.2.2 is not in this clone")
        (self.tmp / "old.tar").write_bytes(tar.stdout)
        with tarfile.open(self.tmp / "old.tar") as t:
            t.extractall(old, filter="data")
        go = ROOT / ".build" / "toolchain" / "go" / "bin" / "go"
        subprocess.run([str(go) if go.exists() else "go", "build", "-o", str(self.tmp / "released"), "./cmd/axiom"], cwd=old, check=True,
                       env={**os.environ, "GOTOOLCHAIN": "local", "GOFLAGS": "-mod=readonly"})
        for customized in (False, True):
            p = self.project(f"upgrade-{customized}", {"README.md": "x\n", "pyproject.toml": "[project]\n"}, self.tmp / "released")
            p.run("init", "--apply", "--integration-branch", "main", "--adapters", "claude")
            if customized:
                for rel in ("AGENTS.md", "docs/DEVELOPMENT-PROTOCOL.md", ".axiom/config.toml"):
                    p.write(rel, (p.root / rel).read_text(encoding="utf-8") + "\n# ours\n")
            p.commit("adopted with 0.2.2")
            before = tree(p.root)
            p.bin = self.bin
            p.run("status")
            plan = {a["path"]: a["action"] for a in p.run("init", "--plan")["plan"]["actions"]}
            self.assertEqual(before, tree(p.root))
            p.run("init", "--apply")
            changed = {rel for rel, digest in before.items() if not rel.startswith(".git/") and tree(p.root).get(rel) != digest}
            if customized:
                self.assertEqual("keep-customized", plan["AGENTS.md"])
                self.assertFalse(changed & {"AGENTS.md", "docs/DEVELOPMENT-PROTOCOL.md", ".axiom/config.toml"}, changed)
                self.assertTrue((p.root / ".axiom/proposals/AGENTS.md").is_file())
            else:
                self.assertEqual("update", plan["AGENTS.md"])
                self.assertIn("AGENTS.md", changed)
            self.assertNotIn("tasks.json", changed)  # the backlog is of the project
            p.run("validate")
            p.write(".axiom/skills/implement-python/SKILL.src.md", blocks(SKILLS, "markdown")[1])
            p.run("skills", "compile", "--apply")
            mine = p.root / ".agents/skills/implement-python/SKILL.md"
            mine.write_text(mine.read_text(encoding="utf-8") + "\nours\n", encoding="utf-8")
            kept = tree(p.root)
            p.run("skills", "compile", "--apply")
            self.assertEqual(kept[".agents/skills/implement-python/SKILL.md"], tree(p.root)[".agents/skills/implement-python/SKILL.md"])


if __name__ == "__main__":
    unittest.main()
