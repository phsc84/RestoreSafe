# Documentation

What the names mean, how work is planned and where a fact belongs: [SPEC-docs.md](SPEC-docs.md).

| Document | Covers | Status |
|---|---|---|
| [CONTRIBUTING.md](CONTRIBUTING.md) | Branches, commits, pull requests, CHANGELOG, rules of the code, releases | Living |
| [GUIDE-development.md](GUIDE-development.md) | Setting up a Windows machine, the icon, building, manual tests, benchmarks | Living |
| [GUIDE-ci.md](GUIDE-ci.md) | The CI jobs: what each checks, what is RestoreSafe's own; the general part is in safekit | Living |
| [GUIDE-test.md](GUIDE-test.md) | The manual checklist before a release: what only a person or real hardware can check | Living |
| [SPEC-core.md](SPEC-core.md) | Container format 2, keys, manifest, what backup, restore, verify and retention do, configuration, security | Living; the format part is frozen for 2.x |
| [SPEC-gui.md](SPEC-gui.md) | The window: pages, dialogs, requirement IDs (`OV-1`, `BP-3`, ...), the workflow interface the window needs | Living |
| [SPEC-kdf.md](SPEC-kdf.md) | Argon2id parameters of the key sets: threat model, defaults, enrollment and read limits, memory check | Living; released with 2.2.0 |
| [SPEC-password.md](SPEC-password.md) | Which new passwords are refused as too easy to guess: rules, word list, texts, test vectors | Living; comes with 2.4.0 (SF-32) |
| [SPEC-test.md](SPEC-test.md) | What the tests must catch, the kinds of tests and when each runs, rules for writing them, the comparison of two builds, the release gate | Living; gallery and structure snapshots planned |
| [SPEC-ci.md](SPEC-ci.md) | What of CI is RestoreSafe's own: settings, `ci.yml`, the job `gui`; the runner is shared (using CI: GUIDE-ci.md) | Living |
| [SPEC-docs.md](SPEC-docs.md) | Which documents there are, what they are called, how work is planned; the same in RestoreSafe, TidySafe and DeskSafe | Living |
| [SPEC-quality.md](SPEC-quality.md) | How the quality of the code and the maturity of the program are measured: levels, conditions, the program `quality`, mutation testing | Living |
| [quality/REPORT.md](quality/REPORT.md) | The level reached and what is open; written by `go tool quality` | Generated |
| [SPEC-refactoring.md](SPEC-refactoring.md) | How a refactoring round works: when, standing constraints, baseline, review checklist, item format, template | Living |
| [PLAN.md](PLAN.md) | The work on 2.4.0: what is open, fixes and gaps (SF items), refactoring rounds (RF items) | Living |

What the names mean, and where a fact belongs, is in [SPEC-docs.md](SPEC-docs.md).

Documents in `docs/` cover what the project relies on: the rules, the specifications, and the guides every contributor or every release needs. A tool or script for a single task has a README next to its code, which says how to build and run it: [scripts/gui-test](../scripts/gui-test/README.md) (the scripted window tests), [tools/locktest](../tools/locktest/README.md) (the backup lock after network drops), [tools/kdfbench](../tools/kdfbench/README.md) (the time to open the keys).

There is one plan, [PLAN.md](PLAN.md), for the next release; after the release it gets the next one's content. Git history keeps the earlier ones, e.g. `git show v2.2.0:docs/PLAN-refactoring.md` and `git show v2.0.0:docs/PLAN-gui-redesign.md`.

Code comments refer to sections as "core spec 6.1" or "GUI spec 6.1", and to requirements as "GUI spec OV-8".

The layer rules of the code are in the package documentation of `internal/architecture`, and its test enforces them.
