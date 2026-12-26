// Package architecture holds no code; its test checks that the imports
// between RestoreSafe's packages point downward only.
//
// The layers, from top to bottom (a package may import its own layer and
// every layer below it):
//
//	cmd             restoresafe
//	gui             gui, gui/flow, gui/view
//	workflow        interact, plan, backup, restore, verify, deletion, health, unlock, restorepoint, job, keycheck
//	format          archive, container, manifest, catalog, naming, setwriter
//	config, logging config -> security/cryptox (Argon2 bounds); logging -> buildinfo, fsx
//	security        cryptox, password, recovery, yubikey (recovery and yubikey -> cryptox)
//	fsx, buildinfo, problem  no imports from higher layers (fsx -> problem)
//
// format imports config (exclude patterns in archive and setwriter, the
// authentication mode in container, the configuration in catalog), so config
// sits below format, not beside it.
//
// Additional rules:
//
//   - No workflow package imports backup, restore, verify, deletion, or
//     health; only the frontend starts workflows.
//   - workflow/interact (and interacttest) imports no other workflow package:
//     the contract does not depend on workflow code.
//   - workflow/plan imports no other workflow package: backup and health
//     act on its decisions, so it sits below them.
//   - Only gui itself imports the window toolkit (win32 and widget of
//     github.com/phsc84/safekit).
//   - gui/view and gui/flow import neither the toolkit nor the Windows API
//     directly: what decides what the user sees is plain Go.
//   - gui/flow does not import gui/view: view words the runs of flow.
//   - testutil, e2e, and architecture are test support: exempt from the
//     layers, never imported by production code.
//   - tools holds development tools (visual, locktest, kdfbench, licences):
//     outside the layers, separate from the program in both directions.
//
// The test fails for a package that belongs to no layer.
package architecture
