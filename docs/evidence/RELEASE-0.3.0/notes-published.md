Axiom 0.3.0 adds skills, retrospectives and autonomous runs, and keeps the decisions of a person under the names you list. A project made by 0.2.2 works as before: what is new stays off until you ask for it, apart from a journal of the process, `.axiom/journal.jsonl`, to be committed with `tasks.json`.

### What is new

- **Skills.** Built-in instructions to implement, review and run retrospectives, for any agent: a specialization for Go and a generic one for the other stacks. A project can extend them in `.axiom/skills/`, and the mandatory rules cannot be removed. Axiom picks the one for the task, says when it falls back to the generic one, and refuses with the reason when a requirement is missing (`axiom skills validate|compile|resolve`).
- **Skill lock.** Optionally, each unfinished task is bound to the exact version and hash that you approved (`axiom skills lock`).
- **Retrospectives.** When a milestone gate closes, Axiom drafts a retrospective from what it measured. Each proposal is a choice between options, made by you or, in an autopilot run, by a team of agents that votes. Missing data are reported as missing. On in new projects, to be turned on in existing ones.
- **Autonomous runs.** You delegate milestones to an agent with an authorization that is explicit, recorded and revocable: `SUPERVISED`, `AUTOPILOT`, `ADAPTIVE_AUTOPILOT` (`axiom run`). Axiom starts no agent.
- **Who decides.** What only a person may decide is accepted only under a name in `authorized_people` of `tasks.json`, never under that of somebody who works on the project. Names are declared, not verified. Next to such a list, a Micro plan needs the record of which person approved it.
- **Process journal.** Writes to the backlog are recorded in `.axiom/journal.jsonl`, to be committed with `tasks.json`; `axiom measure` adds the times of each phase. Evidence can have a type, and review findings can be structured.

Guides: [operating guide](https://github.com/Fatal-Error/axiom/blob/v0.3.0/docs/OPERATING-GUIDE.md) and [skills guide](https://github.com/Fatal-Error/axiom/blob/v0.3.0/docs/SKILLS-GUIDE.md).

### Updating from 0.2.2

Install over the old version with the same prefix, then in each project run `axiom init --plan` and `axiom init --apply`.

- **No way back once the new fields are used.** 0.2.2 refuses to read a backlog, or a Micro plan, with any of them: `authorized_people` (even empty), a skill lock, `retrospective`, runs, the type of a criterion or of evidence, review findings (`review --findings`), `category` or `risk` of a task, the record of who approved a Micro plan. Update everybody who works on a project before using them.
- **A project created with 0.3.0 with a Macro backlog cannot be read by 0.2.2**, from the start.
- Update everybody also before you commit what `axiom init --apply` changes: the new instructions for agents use commands that 0.2.2 does not have.
- The first write to the backlog creates `.axiom/journal.jsonl`: commit it with `tasks.json`.
- After you add `authorized_people`, finish or approve again the open Micro work, and stop using 0.2.2 on it.

Details: section 7 of the operating guide.

### Install

Linux (per user, no root):
```sh
sha256sum -c axiom-0.3.0.tar.gz.sha256
tar -xzf axiom-0.3.0.tar.gz
sh axiom-0.3.0/install.sh
axiom version
```

Windows (user PowerShell, not elevated):
```powershell
Expand-Archive axiom-0.3.0.zip -DestinationPath .
powershell -ExecutionPolicy Bypass -File .\axiom-0.3.0\install.ps1 -AddToPath
```

Each archive contains the binaries for linux/windows on amd64/arm64, `SHA256SUMS`, both installers and `OPERATING-GUIDE.md`. The installers verify every binary against `SHA256SUMS` before installing it.

### Checksums (SHA-256)

- `axiom-0.3.0.tar.gz`: `d311961e55234e9e04957f6b0adf723403d751d9999ed3ade8dbb212bceb7d1a`
- `axiom-0.3.0.zip`: `6268769135b9f3b6cbc57bd5ef90c532770adec9937d6b54ae74886bd6d43ac6`

The binaries are reproducible from this tag with Go 1.27.4 and `python3 scripts/dist.py --version 0.3.0 --targets linux/amd64,linux/arm64,windows/amd64,windows/arm64` (compare with `SHA256SUMS`).

### How it was tried, and known limitations

- **Linux amd64:** all the tests, and end to end with the installed archive, upgrade from 0.2.2 included.
- **Windows amd64:** the same `axiom.exe` was run natively on 2026-12-31, with no failure and a partial outcome: one Go test and three of the old Python tracker were skipped ([evidence](https://github.com/Fatal-Error/axiom/blob/v0.3.0/docs/evidence/WINDOWS-KIT/evidence-windows-20261231.md)). Not tried there: `install.ps1 -AddToPath` with this version, a machine without Developer Mode, Smart App Control turned on, an existing project.
- **arm64:** built, never run, on any system.
- The binaries are not signed: on Windows, Smart App Control may block them.
- macOS is not included and not validated.
- No license has been chosen yet.
- Full list: section 8 of the operating guide.

🤖 Generated with [Claude Code](https://claude.com/claude-code)
