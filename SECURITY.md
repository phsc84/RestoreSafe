# Security

RestoreSafe encrypts backups of personal files. Its security model is described in
[docs/SPEC-core.md](docs/SPEC-core.md) (section 10) and [docs/SPEC-kdf.md](docs/SPEC-kdf.md).

## Reporting a vulnerability

Please report suspected vulnerabilities privately through GitHub's
"Report a vulnerability" (Security tab of this repository), not in a public issue.
Include the version (in the properties of `RestoreSafe.exe`), the affected part and steps to reproduce.

## Scope

- In scope: `RestoreSafe.exe`, the format of the backups, the release files.
- Out of scope: Windows, the firmware and drivers of a YubiKey, the drive or cloud that holds the backups.

Never attach real backups, passwords, recovery codes or a `config.yaml` with your paths to a report.
