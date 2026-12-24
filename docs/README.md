# Documentation

| Document | Covers | Status |
|---|---|---|
| [CONTRIBUTING.md](CONTRIBUTING.md) | Branches, commits, pull requests, CHANGELOG, rules of the code, releases | Living |
| [GUIDE-development.md](GUIDE-development.md) | Setting up a Windows machine, building, updating Go, benchmarks, publishing a release step by step | Living |
| [GUIDE-ci.md](GUIDE-ci.md) | The CI jobs: what each checks, how to run it locally, how to fix a failure | Living |
| [GUIDE-gui-test.md](GUIDE-gui-test.md) | Manual tests of the window before a release | Living |
| [SPEC-core.md](SPEC-core.md) | Container format 2, keys, manifest, what backup, restore, verify and retention do, configuration, security | Living; the format part is frozen for 2.x |
| [SPEC-gui.md](SPEC-gui.md) | The window: pages, dialogs, requirement IDs (`OV-1`, `BP-3`, ...), the workflow interface the window needs | Living |
| [SPEC-kdf.md](SPEC-kdf.md) | Argon2id parameters of the key sets: threat model, defaults, enrollment and read limits, memory check | Implemented, released with 2.2.0 |
| [SPEC-password.md](SPEC-password.md) | Which new passwords are refused as too easy to guess: rules, word list, texts, test vectors | Implemented 2026-12-22 (SF-32), not released |
| [SPEC-test.md](SPEC-test.md) | What the tests must catch, the kinds of tests and when each runs, rules for writing them, the comparison of two builds, the release gate | Living; gallery and structure snapshots planned |
| [SPEC-ci.md](SPEC-ci.md) | The CI runner `tools/ci`: command line, jobs and their steps, GitHub annotations, its tests, the pre-push hook; for whoever changes it (using CI: GUIDE-ci.md) | Living |
| [SPEC-quality.md](SPEC-quality.md) | How the quality of the code and the maturity of the program are measured: levels, conditions, `tools/quality`, mutation testing | Living |
| [quality/REPORT.md](quality/REPORT.md) | The level reached and what is open; written by `tools/quality` | Generated |
| [SPEC-refactoring.md](SPEC-refactoring.md) | How a refactoring round works: when, standing constraints, baseline, review checklist, item format, template | Living |
| [PLAN-next-release.md](PLAN-next-release.md) | 2.4.0: fixes and gaps (SF items) and two refactoring rounds (RF items) | Part A built and Part B done 2026-12-22, Part C done 2026-12-24; owner tests open |

The names say what kind of document it is: `GUIDE-` how to do something (set up a machine, use CI, test the window), `SPEC-` what the program or a tool must do (living, kept up to date with the code), `PLAN-` work in progress. [CONTRIBUTING.md](CONTRIBUTING.md), the rules of the project, keeps the name GitHub recognises, which links it where pull requests and issues are opened.

Documents in `docs/` cover what the project relies on: the rules, the specifications, and the guides every contributor or every release needs. A tool or script for a single task has a README next to its code, which says how to build and run it: [scripts/gui-test](../scripts/gui-test/README.md) (the scripted window tests), [tools/locktest](../tools/locktest/README.md) (the backup lock after network drops), [tools/kdfbench](../tools/kdfbench/README.md) (the time to open the keys).

There is one plan, for the next release; after the release it gets the next one's content. Git history keeps the earlier ones, e.g. `git show v2.2.0:docs/PLAN-refactoring.md` and `git show v2.0.0:docs/PLAN-gui-redesign.md`.

Code comments refer to sections as "core spec 6.1" or "GUI spec 6.1", and to requirements as "GUI spec OV-8".

The layer rules of the code are in the package documentation of `internal/architecture`, and its test enforces them.
