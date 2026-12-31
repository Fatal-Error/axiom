#!/usr/bin/env python3
"""AXI-037: every command of the guides is run, with the installed distribution.

    python3 tests/test_guides.py [-v]        GUIDE_LOG=FILE keeps commands and exit codes

- docs/SKILLS-GUIDE.md: its `sh` blocks, line by line and in order, on a Python project.
- docs/OPERATING-GUIDE.md and README.md show alternatives, so scenarios run their lines
  literally, in a shell, with the placeholders filled in; a last check fails when a
  documented line is not, to the letter, one of those that were run with exit 0.
- Not run: PowerShell, and the names in REFERENCES, mentioned and not meant to be typed.
- README.md: each of its blocks is also run from its first line, in order, on a project of its own.
  Its map holds every document, its table every command, and its links lead somewhere.
- Upgrade: a project and a customized one, made by the released 0.2.2, are updated.
"""
import hashlib, json, os, re, shlex, shutil, subprocess, sys, tarfile, tempfile, unittest
from pathlib import Path

sys.path.insert(0, str(Path(__file__).resolve().parent))
from test_dist import ROOT, tree  # noqa: E402
from test_init_gate import ARCH, GIT, OS, repo  # noqa: E402

VERSION = re.search(r'Version = "([^"]+)"', (ROOT / "templates" / "templates.go").read_text())[1]
SKILLS = ROOT / "docs" / "SKILLS-GUIDE.md"
DONE, LOG = set(), []
REFERENCES = {"axiom init", "axiom brief", "axiom review", "git checkout", "python3 scripts/tasks.py"}


def blocks(path, lang):
    return re.findall(r"^ *```" + lang + r"\n(.*?)^ *```", path.read_text(encoding="utf-8"), re.S | re.M)


def documented(path):
    """The commands of a guide: `sh` blocks and inline code, alternatives expanded."""
    text = path.read_text(encoding="utf-8")
    lines = [l for b in blocks(path, "sh") for l in b.splitlines()]
    lines += [l for l in re.findall(r"`([^`\n]+)`", re.sub(r"^ *```.*?^ *```", "", text, flags=re.S | re.M))
              if re.match(r"(axiom|git|sh|python3|sha256sum) ", l)]
    return [c for line in lines for c in expand(line)]


def expand(line):
    out, line = [], normal(line)
    if not line.startswith("#"):
        if "|" in line:  # axiom status | ready | brief ID
            out += ["axiom " + part.strip() for part in line.removeprefix("axiom ").split("|")]
        elif "[" in line:  # optional part
            out += [normal(re.sub(r"\[.*?\]", "", line)), normal(line.replace("[", "").replace("]", ""))]
        elif line and line not in REFERENCES:
            out.append(line)
    return out


def normal(line):
    return " ".join(re.sub(r"(^|\s)# .*", "", line).split())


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

    def do(self, *lines):
        """Documented lines, run in a shell as they are written."""
        for line in lines:
            micro = "--micro" in line
            text = line
            for name, value in {"--expect-revision N": lambda: f"--expect-revision {self.state(micro)['revision']}", "--fingerprint F": lambda: f"--fingerprint {self.fingerprint[:12]}",
                                "--claim C": lambda: f"--claim {self.claim}", "SHA": lambda: self.git("rev-parse", "HEAD"), "<sha>": lambda: self.git("rev-parse", "HEAD"),
                                "<sha of main>": lambda: self.git("rev-parse", "main"), "<you>": lambda: "ada", "<branch>": lambda: "main", "<ID>": lambda: "APP-001",
                                "--root <main checkout>": lambda: f"--root '{self.root}'",
                                "/path/to/old/": lambda: f"{self.root}/old/"}.items():
                if name in text:
                    text = text.replace(name, value())
            p = subprocess.run(["sh", "-c", text], cwd=self.root, env=self.env, stdin=subprocess.DEVNULL, capture_output=True, text=True, timeout=120)
            LOG.append(f"exit {p.returncode}  {text}")
            self.case.assertEqual(0, p.returncode, f"{line}\n{text}\n{p.stdout[-1500:]}{p.stderr}")
            DONE.add(normal(line))
            if found := re.search(r'"claim_id": "([^"]+)"', p.stdout):
                self.claim = found[1]
            if found := re.search(r'"fingerprint": "([^"]+)"', p.stdout):
                self.fingerprint = found[1]

    def fill(self, argv):
        micro, out = argv[0] == "--micro", []
        for i, a in enumerate(argv):
            before = argv[i - 1] if i else ""
            out.append({"--expect-revision": lambda: str(self.state(micro)["revision"]), "--fingerprint": lambda: self.fingerprint[:12],
                        "--claim": lambda: self.claim, "--head": lambda: self.git("rev-parse", "HEAD"),
                        "--integrated": lambda: self.git("rev-parse", "HEAD")}.get(before, lambda: a)())
        return out


@unittest.skipUnless(OS == "linux" and ARCH, "the shell commands of the guides are for Linux on amd64/arm64")
class Guides(unittest.TestCase):
    @classmethod
    def setUpClass(cls):
        cls.tmp = Path(tempfile.mkdtemp(prefix="axiom-guides-"))
        cls.home = cls.tmp / "home"
        cls.home.mkdir()
        (cls.home / ".gitconfig").write_text("[user]\n\tname = t\n\temail = t@example.invalid\n")
        prefix = cls.home / ".local" / "bin"
        cls.env = {"HOME": str(cls.home), "PATH": f"{prefix}{os.pathsep}{os.environ['PATH']}"}
        name = f"axiom-{VERSION}"
        cls.dist = cls.tmp / name
        (cls.tmp / "build").mkdir()
        cls.sh(f"python3 scripts/dist.py --version {VERSION} --targets linux/amd64,linux/arm64,windows/amd64,windows/arm64 --out dist/{name}",
               ROOT, os.environ, (f"dist/{name}", f"{cls.tmp}/build/{name}"))
        with tarfile.open(cls.tmp / f"{name}.tar.gz", "w:gz") as t:
            t.add(cls.tmp / "build" / name, name)
        digest = hashlib.sha256((cls.tmp / f"{name}.tar.gz").read_bytes()).hexdigest()
        (cls.tmp / f"{name}.tar.gz.sha256").write_text(f"{digest}  {name}.tar.gz\n")
        for line in (f"sha256sum -c {name}.tar.gz.sha256", f"tar -xzf {name}.tar.gz", f"sh {name}/install.sh", "axiom version"):
            cls.sh(line, cls.tmp, cls.env)
        cls.bin = prefix / "axiom"

    @classmethod
    def sh(cls, line, cwd, env, place=("", "")):
        text = line.replace(*place) if place[0] else line
        p = subprocess.run(["sh", "-c", text], cwd=cwd, env=env, capture_output=True, text=True)
        LOG.append(f"exit {p.returncode}  {text}")
        if p.returncode:
            raise RuntimeError(p.stdout + p.stderr)
        DONE.add(normal(line))

    @classmethod
    def tearDownClass(cls):
        cls.sh("sh install.sh --uninstall", cls.dist, cls.env)
        assert not cls.bin.exists(), "uninstall left the binary"
        shutil.rmtree(cls.tmp)
        if os.environ.get("GUIDE_LOG"):
            Path(os.environ["GUIDE_LOG"]).write_text("\n".join(LOG).replace(str(cls.tmp), "TMP").replace(str(ROOT), "REPO") + "\n", encoding="utf-8")

    def project(self, name, files, binary=None):
        LOG.append(f"# {name}")
        return Project(self, repo(self.tmp / name, files), binary or self.bin, self.env)

    def backlog(self, p, typed=True):
        """Two milestones as OPERATING-GUIDE section 4 says, authorized."""
        self.plan(p, typed)
        p.do("sha256sum docs/TASKS.md", "axiom import --format plan --from plan.json", "axiom import --format plan --from plan.json --apply --expect-revision N")
        self.authorize(p)

    def plan(self, p, typed):
        spec = "# Requirements\n"
        tasks = []
        for tid, m, mode, block, deps in (("APP-001", "M1", "STANDARD", "M1-A", []), ("APP-002", "M1", "DEEP", "M1-GATE", ["APP-001"]),
                                          ("APP-003", "M2", "DEEP", "M2-A", ["APP-002"]), ("APP-004", "M2", "DEEP", "M2-GATE", ["APP-003"])):
            spec += f'\n<a id="{tid.lower()}"></a>\n### {tid}\n\nWork.\n'
            tasks.append({"id": tid, "milestone": m, "title": tid, "priority": "P1", "dependencies": deps,
                          "specification": f"docs/TASKS.md#{tid.lower()}", "deliverable": "d",
                          "acceptance_criteria": [{"id": f"{tid}-AC01", "description": "works"}],
                          "execution_mode": mode, "mode_rationale": "why", "review_block": block})
        if typed:
            tasks[0]["acceptance_criteria"][0]["evidence_type"] = "unit-test"
        tasks[2].update(category="docs", risk="low")
        p.write("docs/TASKS.md", spec)
        p.write("plan.json", json.dumps({"format": "axiom-plan", "version": 1, "requirements_sha256": hashlib.sha256(spec.encode()).hexdigest(),
                                         "milestones": [{"id": "M1", "gate": "APP-002"}, {"id": "M2", "gate": "APP-004"}], "tasks": tasks}))

    def authorize(self, p):
        raw = (p.root / "tasks.json").read_text(encoding="utf-8")
        raw = re.sub(r'"authorized_milestones": \[\]', '"authorized_milestones": ["M1", "M2"]', raw)
        self.assertIn('"authorized_people": []', raw)  # the guides say it is there, empty
        p.write("tasks.json", raw.replace('"authorized_people": []', '"authorized_people": ["ada", "you"]'))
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
                    p.do(command)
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
        self.assertIn(".axiom/retrospectives/M1.json", p.git("ls-files"))  # only the commit of the guide adds it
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

    def readme(self, p, title, number=0):
        """A block of README.md, from its first line, as a reader finds it. Its comment lines say what happens in between."""
        section = re.split(r"^##+ ", (ROOT / "README.md").read_text(encoding="utf-8").split(f"# {title}\n", 1)[1], maxsplit=1, flags=re.M)[0]
        for line in re.findall(r"^```sh\n(.*?)^```", section, re.S | re.M)[number].splitlines():
            between = {"# you authorize": lambda: self.authorize(p), "# the agent writes": lambda: self.micro(p),
                       "# work, then": lambda: (p.write("docs/evidence/APP-001.md", "exit 0\n"), p.commit("app-001")),
                       "# `done` has": lambda: self.gate(p), "git switch main": lambda: p.commit("tracker")}
            for start, step in between.items():
                if line.startswith(start):
                    step()
                    break
            else:
                self.assertFalse(line.startswith("#"), f"unknown step: {line}")
            if not line.startswith(("#", "cd ")):
                p.do(*expand(line))

    def gate(self, p):
        """M1 done, with the draft of its retrospective completed."""
        for tid, kind in (("APP-001", "block"), ("APP-002", "deep")):
            self.cycle(p, tid, kind)
            p.run(*p.fill(["done", tid, "--integrated", "SHA", "--expect-revision", "N"]))
            p.commit("tracker")
        self.retrospective(p)

    def test_blocks_of_the_readme_from_the_first_line(self):
        # a new block needs a line below; the first two, installation and build, are run by setUpClass
        self.assertEqual(12, len(blocks(ROOT / "README.md", "sh")))
        p = self.project("readme", {"go.mod": "module example.com/app\n\ngo 1.22\n", "main.go": "package main\n\nfunc main() {}\n"})
        p.env = dict(p.env, PATH=str(ROOT / ".build" / "toolchain" / "go" / "bin") + os.pathsep + p.env["PATH"])
        self.readme(p, "Initialize a project")
        self.readme(p, "Verification and diagnostics")
        self.plan(p, False)
        self.readme(p, "Macro mode: the project backlog")
        q = self.project("readme-micro/app", {"README.md": "x\n"})
        self.readme(q, "Initialize a project", 1)
        self.readme(q, "Micro mode: a single request")
        self.readme(q, "Micro mode: a single request", 1)
        for title, count in (("Skills", 2), ("Autonomous runs", 1), ("Retrospectives", 1)):
            r = self.project(f"readme-{title.split()[0]}", {"README.md": "x\n"})
            r.run("init", "--apply", "--integration-branch", "main", "--adapters", "claude")
            self.backlog(r, typed=False)
            for number in range(count):
                self.readme(r, title, number)

    def test_operating_guide_and_readme(self):
        # section 2: a new project
        LOG.append("# app")
        p = Project(self, self.tmp, self.bin, self.env)
        p.do("mkdir app && cd app && git init -b main")
        p.root = self.tmp / "app"
        p.write("go.mod", "module example.com/app\n\ngo 1.22\n")
        p.write("main.go", "package main\n\nfunc main() {}\n")
        p.do("echo app > README.md && git add README.md && git commit -m init", "axiom init --plan --integration-branch main --adapters claude",
             "axiom init --apply --integration-branch main --adapters claude", "axiom validate && axiom doctor",
             'git add AGENTS.md CLAUDE.md .axiom docs tasks.json && git commit -m "adopt axiom"', "axiom validate", "axiom doctor", "axiom status", "axiom handoff",
             "axiom init --plan", "axiom init --apply", "axiom init --apply && axiom validate", "axiom verify --approve")
        env = dict(p.env, PATH=str(ROOT / ".build" / "toolchain" / "go" / "bin") + os.pathsep + p.env["PATH"])
        p.env, plain = env, p.env
        p.do("axiom verify")
        p.env = plain

        # section 4: its backlog and one task; before it, the other transitions
        self.backlog(p, typed=False)
        p.do("axiom ready", "axiom brief APP-001", "axiom brief <ID>")
        n = lambda *a, **k: p.run(*p.fill([*a, "--expect-revision", "N"]), **k)
        n("claim", "APP-001", "--owner", "agent")
        n("block", "APP-001", "--claim", "C", "--reason", "waiting", "--unblock", "answer")
        n("unblock", "APP-001", "--reason", "answered")
        for form in ("<sha>", "SHA"):  # as in the guide, then as in the README
            head, main = form, form.replace("<sha>", "<sha of main>")
            p.do("git switch -c work/app-001", "axiom claim APP-001 --owner agent --branch work/app-001 --expect-revision N")
            p.write("docs/evidence/APP-001.md", f"go test: exit 0 {form}\n")
            p.commit("app-001")
            p.do(f"axiom submit APP-001 --claim C --head {head} --evidence APP-001-AC01:docs/evidence/APP-001.md:PASS --expect-revision N",
                 f'axiom review APP-001 --reviewer reviewer-1 --result APPROVED --summary "..." --head {head} --expect-revision N')
            p.commit("tracker")
            p.do("git switch main && git merge --ff-only work/app-001", f"axiom done APP-001 --integrated {main} --expect-revision N",
                 'git add tasks.json .axiom/journal.jsonl && git commit -m "tracker: APP-001 done"')
            self.assertEqual("", p.git("status", "--porcelain", "tasks.json", ".axiom"))
            p.git("branch", "-d", "work/app-001")
            n("reopen", "APP-001", "--reason", "defect")
        n("claim", "APP-001", "--owner", "agent")
        n("release", "APP-001", "--claim", "C", "--reason", "later")
        p.commit("tracker")

        # section 5: one Micro work, with a worktree, on its branch
        p.do("git status --short", "git switch -c feature/PROJ-1", "axiom --micro new")
        self.micro(p)
        p.do("axiom --micro validate", 'axiom --micro approve --by <you> --summary "plan ok" --fingerprint F --expect-revision N', "axiom --micro status")
        p.do('axiom --micro approve --by you --summary "plan ok" --fingerprint F --expect-revision N',
             "git worktree add -b micro/feature/PROJ-1/mt-001 ../wt-mt-001 feature/PROJ-1",
             "axiom --micro claim MT-001 --owner agent-1 --worktree ../wt-mt-001 --root <main checkout> --expect-revision N")
        n("--micro", "release", "MT-001", "--claim", "C", "--reason", "again")
        for tid, kind in (("MT-001", "block"), ("MT-002", "deep")):
            self.cycle(p, tid, kind, micro=("--micro",))
            n("--micro", "done", tid, "--integrated", "SHA")
        p.do("axiom --micro new --expect-revision N", 'axiom --micro new --cancel "reason" --expect-revision N')

        # section 3: a project with its own files, Micro only, then Macro; and a migration
        q = self.project("own", {"README.md": "x\n", "AGENTS.md": "# our rules\n"})
        q.do("axiom init --plan --micro --adapters claude", "axiom init --apply --micro --adapters claude", "axiom init --apply --micro", "axiom doctor",
             "axiom init --apply --integration-branch <branch>")
        self.assertEqual("# our rules\n", (q.root / "AGENTS.md").read_text())
        (q.root / "tasks.json").unlink()
        data = ROOT / "internal" / "importer" / "testdata"
        q.write("docs/SPEC.md", (data / "SPEC.md").read_text(encoding="utf-8"))
        q.write("old/tasks.json", (data / "memento-v2.json").read_text(encoding="utf-8"))
        q.do("axiom import --format memento-v2 --from /path/to/old/tasks.json --integration-branch main",
             "axiom import --format memento-v2 --from /path/to/old/tasks.json --integration-branch main --apply")

        # SKILLS-GUIDE, section 2: a repository without axiom init
        r = self.project("bare", {"go.mod": "module example.com/bare\n\ngo 1.22\n"})
        r.do("axiom skills compile --adapters claude --apply")
        self.assertTrue((r.root / ".claude/skills/implement-go/SKILL.md").is_file())
        r.do("axiom skills compile --apply")

        guides = {"OPERATING-GUIDE.md": documented(ROOT / "docs" / "OPERATING-GUIDE.md"), "README.md": documented(ROOT / "README.md"),
                  "SKILLS-GUIDE.md": [normal(l) for l in re.findall(r"`(axiom [^`\n]+)`", re.sub(r"^```.*?^```", "", SKILLS.read_text(encoding="utf-8"), flags=re.S | re.M))]}
        self.maxDiff = None
        # README.md repeats commands of SKILLS-GUIDE.md: test_skills_guide runs each to the letter
        shown = {normal(l) for b in blocks(SKILLS, "sh") for l in b.splitlines() if "# exit" not in l}
        done = DONE | shown | {"cd /path/to/project", "sh install.sh --uninstall"}  # the second runs in tearDownClass, which fails if it does
        self.assertEqual([], [(name, line) for name, lines in guides.items() for line in lines if line not in done])

    def test_readme_is_complete_and_its_links_lead_somewhere(self):
        text = (ROOT / "README.md").read_text(encoding="utf-8")
        links = re.findall(r"\]\(([^)\s]+)\)", text)
        local = [l for l in links if not re.match(r"https?:", l)]
        for link in local:
            rel, _, anchor = link.partition("#")
            target = ROOT / (rel or "README.md")
            self.assertTrue(target.exists(), link)
            if anchor:
                titles = re.findall(r"^#+ (.+)$", re.sub(r"^```.*?^```", "", target.read_text(encoding="utf-8"), flags=re.S | re.M), re.M)
                self.assertIn(anchor, [re.sub(r"[^\w\- ]", "", t.lower()).replace(" ", "-") for t in titles], link)
        documentation = text.split("\n## Documentation\n")[1].split("\n## ")[0]
        documents = {p.relative_to(ROOT).as_posix() for p in (ROOT / "docs").iterdir()}
        self.assertEqual(documents, {l for l in re.findall(r"\]\(([^)\s]+)\)", documentation) if l.startswith("docs/")})
        usage = subprocess.run([str(self.bin)], capture_output=True, text=True).stderr
        names = set(re.search(r"^commands: (.*)$", usage, re.M)[1].replace("; with --micro also", "").split())
        table = text.split("\n## Commands\n")[1].split("\n\n`--micro`")[0]
        self.assertEqual(names, {n for row in table.splitlines() if row.startswith("| `") for n in re.findall(r"`([a-z]+)`", row.split("|")[1])})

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
