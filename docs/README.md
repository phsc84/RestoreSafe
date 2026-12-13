# Documentation

| Document | Covers | Status |
|---|---|---|
| [CONTRIBUTING.md](CONTRIBUTING.md) | Branches, commits, pull requests, CHANGELOG, rules of the code, releases | Living |
| [GUIDE-development.md](GUIDE-development.md) | Setting up a Windows machine, building, updating Go, benchmarks, publishing a release step by step | Living |
| [GUIDE-ci.md](GUIDE-ci.md) | The CI jobs: what each checks, how to run it locally, how to fix a failure | Living |
| [GUIDE-gui-test.md](GUIDE-gui-test.md) | Manual tests of the window before a release | Living |
| [SPEC-core.md](SPEC-core.md) | Container format 2, keys, manifest, what backup, restore, verify and retention do, configuration, security | Living; the format part is frozen for 2.x |
| [SPEC-gui.md](SPEC-gui.md) | The window: pages, dialogs, requirement IDs (`OV-1`, `BP-3`, ...), the workflow interface the window needs | Living |
| [SPEC-kdf.md](SPEC-kdf.md) | Argon2id parameters of the key sets: threat model, defaults, enrollment and read limits, memory check; identical copy in MountSafe | Agreed 2026-10-25, implemented for 2.2.0 |
| [PLAN-spec-followups.md](PLAN-spec-followups.md) | What SPEC-core and SPEC-gui describe and the code doesn't do yet (SF-1 to SF-13), marked there, and the owner's wishes (SF-14 to SF-17) | Proposed 2026-12-12, for after 2.2.0; SF-14 and SF-15 done for 2.2.0 |
| [SPEC-modernization.md](SPEC-modernization.md) | GUI review of 2026-12-04: the pointer fix of the Win32 wrappers (RF-129), the title bar color (RF-130), and why there is no WinUI 3, dark mode or Mica | Agreed 2026-12-04; Part C recorded in SPEC-gui, Parts A and B implemented (RF-129, RF-130); deleted after 2.2.0 |
| [SPEC-gui-automation.md](SPEC-gui-automation.md) | GUI test automation: visual A/B comparison of two builds, structure snapshots, every scaling level from one monitor | Agreed 2026-12-11; P1 in progress |
| [SPEC-ci.md](SPEC-ci.md) | The CI runner `tools/ci`: command line, jobs and their steps, GitHub annotations, its tests, the pre-push hook; for whoever changes it (using CI: GUIDE-ci.md) | Living |
| [SPEC-refactoring.md](SPEC-refactoring.md) | How a refactoring round works: when, standing constraints, baseline, review checklist, item format, template | Living |
| [PLAN-refactoring.md](PLAN-refactoring.md) | The refactoring round after 2.1.0: the points carried over from the round after 2.0.0 and what 2.1.0 added; items RF-98 to RF-126 from the review, RF-128 to RF-132 found since | Every item done 2026-12-12; closed with 2.2.0 |

The names say what kind of document it is: `GUIDE-` how to do something (set up a machine, use CI, test the window), `SPEC-` what the program or a tool must do (living, kept up to date with the code), `PLAN-` work in progress. [CONTRIBUTING.md](CONTRIBUTING.md), the rules of the project, keeps the name GitHub recognises, which links it where pull requests and issues are opened.

Documents in `docs/` cover what the project relies on: the rules, the specifications, and the guides every contributor or every release needs. A tool or script for a single task has a README next to its code, which says how to build and run it: [scripts/gui-test](../scripts/gui-test/README.md) (the scripted window tests), [tools/locktest](../tools/locktest/README.md) (the backup lock after network drops).

An implementation plan is deleted once its work is released; the refactoring plan keeps its name and gets the next round's content. Git history keeps both: the GUI redesign plan and the plan of the round of 2.0 are at the tag `v2.0.0` (`git show v2.0.0:docs/PLAN-gui-redesign.md`).

Code comments refer to sections as "core spec 6.1" or "GUI spec 6.1", and to requirements as "GUI spec OV-8".

The layer rules of the code are in the package documentation of `internal/architecture`, and its test enforces them.
