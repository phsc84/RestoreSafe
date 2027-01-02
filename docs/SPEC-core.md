# Specification: RestoreSafe core

| | |
|---|---|
| Status | Living. Introduced with 2.0.0 (2026-10-10); YubiKey paths tested on hardware in the GUI checklist run of 2026-10-09. The on-disk format (sections 4 and 5) is frozen for 2.x. Reviewed 2026-10-24 for gaps, security and robustness; what the code doesn't do yet is marked "not built yet" with its item in [PLAN.md](PLAN.md). |
| Compatibility | 2.x cannot read 1.x backups; 1.x cannot read 2.x backups. |
| User interface | [SPEC-gui.md](SPEC-gui.md) |

This document specifies the backup format and what backup, restore, verify and retention do, independent of how they are presented. The window that drives them is specified in [SPEC-gui.md](SPEC-gui.md). Where this document speaks of the **preflight**, it means the plan the workflow shows before anything is written (the Create backup window, the Restore backup window and the Verify window, GUI spec 4); **prompts** are the credential dialogs (GUI spec 9).

Main topics:

- Container format 2 with embedded manifest (sections 4-5).
- Key sets with a recovery code (section 4.4).
- Differential backups (sections 6-9).
- Restore of timestamps and attributes (section 7.6).
- Exclude patterns, unreadable-file policy, and a password minimum (sections 6.4-6.6).

## 1. Goals and non-goals

### 1.1 Goals

1. **Bullet-proof.** A restore either produces exactly the recorded state of the source directory or fails loudly. No silent partial restores, no silently missing or stale files.
2. **Self-contained.** RestoreSafe.exe alone creates, verifies, and restores full and differential backups. No external tools, no local state database, no files outside the backup directory.
3. **User friendly.** The user chooses "Create backup"; RestoreSafe decides between full and differential, explains the decision in the preflight, and lets the user override it with one choice (full backup, or new keys + full backup).
4. **No single point of failure in the credentials.** Losing the YubiKey or forgetting the password does not have to mean losing all backups (recovery code; always created with a YubiKey).

### 1.2 Not supported (see section 13 for optional enhancements)

- Content-based change detection (hashing every source file on every run).
- Block-level (sub-file) deltas.
- Incremental chains (differential based on another differential).
- Rename/move detection and deduplication.
- Single-file/folder restore, recovery mode for damaged backups, compression, Volume Shadow Copy.
- Reading 1.x backups.

### 1.3 Permanently out of scope

- **Unattended or scheduled backups.** Running without a user present would require storing the password (or an equivalent secret) on the machine. RestoreSafe never stores credentials; every backup, restore, and verify requires the user to authenticate interactively.

## 2. Terminology

| Term | Meaning |
|---|---|
| Backup set | All part files produced for one source directory in one run. |
| Full backup | A backup set that contains every file of the source directory. |
| Differential backup | A backup set that contains only files that are new or changed since its base full backup, plus a complete manifest of the source state. |
| Base | The full backup a differential depends on. |
| Chain | One full backup plus all differential backups based on it. |
| Chain ID | The 6-character ID of a chain's full backup. Every file of the chain carries it in its name. |
| Differential number | Sequence number `001`-`999` of a differential within its chain. |
| Run ID | Random 6-character ID of one backup run; names the log file. A full backup's chain ID is the run ID of the run that created it. |
| Restore point | Any backup set. Restoring a full needs only that full; restoring a differential needs the differential and its base. |
| Manifest | Encrypted list of every entry (file/directory) in the source state at backup time, embedded in the backup set. |
| Key set | A random master key plus one or more **slots**, each holding a copy of the master key encrypted for one way to unlock it. Stored in every set header. |
| Slot | One way to unlock a key set: password, password + YubiKey, YubiKey, or recovery code. |
| Enrollment | Creating a new key set (entering a new password, registering YubiKeys, generating a recovery code). |

## 3. Key design decisions

| # | Decision | Rationale |
|---|---|---|
| D1 | Differential, not incremental. | A restore never needs more than two backup sets (full + one differential). Losing one differential never breaks another restore point. |
| D2 | Every backup set carries an encrypted **manifest** section with a SHA-256 per file. | Enables change detection without reading the base's data, records deletions, and allows end-to-end hash verification on every restore and verify. |
| D3 | The manifest is embedded in the `.enc` part files (second encrypted section + trailer), not a separate file and not inside the TAR. | Hidden from the user, cannot be lost or overwritten independently. The trailer allows reading the manifest without decrypting the (possibly very large) data section. |
| D4 | Key sets with slots (like BitLocker/LUKS) instead of deriving the data key directly from the credential. | Enables a recovery code without weakening encryption. YubiKey challenges live in the header; `.challenge` files are removed. |
| D5 | One key set is reused for all backups in the backup directory until the user creates new keys. | One password entry and at most one YubiKey touch per backup run (1.x: two prompts per run). A differential and its base always share a key set, so restoring a differential needs one unlock. |
| D6 | Change detection compares size, last-write time, NTFS change time, creation time and attributes for exact equality. | Fast (metadata only). Equality (not "newer than") makes it immune to clock changes. NTFS updates the change time on every write (`WriteFile`) and attribute change, and applications that preserve the modification time (copy tools, archivers) leave it alone, closing the "tool preserved the modification time" gap. It is not tamper-proof: any program with write access can set it (`SetFileInformationByHandle`, `FileBasicInfo`). And Windows changes no time when a program writes only through a mapped view of the file (`MapViewOfFile`) and doesn't set the time itself: measured on NTFS, not when the view is flushed or closed, nor a minute later (RF-207). The README names this limit; 13.1 covers both cases. |
| D7 | Retention operates on chains. | A full is never deleted while a kept differential depends on it. |
| D8 | Part files are written under temporary names and renamed only after the set is complete. | An interrupted backup never looks like a valid backup set or a usable base. |
| D9 | Manifest format: JSON Lines, Go standard library only. | Streamable (constant memory to write), strictly typed, debuggable, no new dependency. |
| D10 | Every file of a chain carries the chain ID in its name, placed before the date; differentials are numbered within the chain. | Sorting by name keeps a chain together. Deleting a full "because a newer differential exists" is visibly wrong, since the differential has the same ID. |
| D11 | The manifest records each file's position in the data section and its Windows metadata; the header reserves a compression field. | Costs almost nothing now, and allows single-file restore, a recovery mode, and compression later without another format break. |

## 4. On-disk format (container format 2)

### 4.1 Files in the backup directory

```text
[Documents]_ABC123_2026-09-01_FULL-001.enc       full backup, part 1
[Documents]_ABC123_2026-09-01_FULL-002.enc       full backup, part 2
[Documents]_ABC123_2026-09-12_DIFF001-001.enc    differential 1 of chain ABC123
[Documents]_ABC123_2026-09-26_DIFF002-001.enc    differential 2 of chain ABC123
[Documents]_DEF456_2026-10-01_FULL-001.enc       next chain
2026-09-01_ABC123.log
2026-09-12_KLM456.log
2026-09-26_XYZ789.log
2026-10-01_DEF456.log
```

- Full: `[DirectoryName]_CHAINID_YYYY-MM-DD_FULL-PART.enc`
- Differential: `[DirectoryName]_CHAINID_YYYY-MM-DD_DIFFNNN-PART.enc`
  - The chain ID comes before the date so that sorting by name (the Windows Explorer default) always keeps all files of a chain together. Within a chain, files sort by date. Chains among themselves sort by their (random) ID, not chronologically; RestoreSafe's restore list shows them chronologically.
  - `YYYY-MM-DD` is the date of that backup (full: creation date of the full; differential: creation date of the differential).
  - `NNN` is the differential number within the chain: the highest existing number of the chain + 1, never reused, even after retention deleted older differentials. A chain that has reached `DIFF999` gets a new full (rule in 6.1).
  - `PART` is the part number, as in 1.x.
- Log: `YYYY-MM-DD_RUNID.log`. One log per run, as in 1.x. A run can create fulls (chain ID = run ID) and differentials of older chains (chain ID different from run ID), so each set header records the `run_id` of the run that wrote it (4.3); retention uses it to find logs that no longer belong to any set.
- In progress: `<final name>.tmp` (see 4.7).
- No `.challenge` files (challenges are part of the key set in the header).

Parse regex: `^\[(.+?)\]_([A-Z0-9]{6})_(\d{4}-\d{2}-\d{2})_(FULL|DIFF(\d{3}))-(\d{3})\.enc$`.

The set header (4.3) repeats directory name, date, chain ID, type, and differential number; any mismatch between file name and header is a hard error. The header is authenticated (4.5), so renaming files cannot attach a differential to a different full.

A new run ID is regenerated until it does not occur as chain ID or run ID of any existing set in the backup directory, so a chain ID always identifies exactly one full per directory.

The README explains the rule in one sentence: *all files with the same ID belong together; a `DIFF` file is useless without the `FULL` files of the same ID.*

1.x files (`..._ID-001.enc`, `.challenge`) do not match the 2.0 pattern. They are never modified or deleted by 2.0 (see 11).

### 4.2 Logical stream

The part files `001..N` of a set, concatenated in order, form one logical byte stream:

```text
+--------------------+  offset 0
| Set header         |  plaintext, authenticated via AAD
+--------------------+
| Data section       |  encrypted chunk stream, plaintext = TAR
+--------------------+
| Manifest section   |  encrypted chunk stream, plaintext = JSON Lines
+--------------------+
| Trailer (64 bytes) |  plaintext, fixed size, last 64 bytes of the stream
+--------------------+
```

Part boundaries are arbitrary byte offsets (split writer behavior is unchanged). Readers use a multi-part `io.ReaderAt` to address the logical stream; the trailer may span two parts.

### 4.3 Set header

```text
[6]  magic "RSBKP\x00"
[1]  format version = 2
[1]  reserved = 0
[4]  header JSON length L (big-endian, 1 <= L <= 65536)
[L]  header JSON (UTF-8, single object)
```

Header JSON fields (all required unless noted; unknown fields are rejected):

| Field | Type | Meaning |
|---|---|---|
| `set_type` | `"full"` \| `"diff"` | Backup type. |
| `chain_id` | string | 6-char chain ID (for a full, its own ID). |
| `diff_number` | u32 | Differential only: `1`-`999`, matches file name. |
| `run_id` | string | Run ID of the run that wrote the set (links to the log file). |
| `set_nonce` | b64 (32 bytes) | Random per set; makes every `header_hash`, and therefore every set key, unique. |
| `directory_name` | string | Directory name as used in the file name. |
| `date` | string | `YYYY-MM-DD`, matches file name. |
| `created_utc` | string | RFC 3339 timestamp. |
| `app_version` | string | RestoreSafe version that wrote the set. |
| `base_date` | string | Differential only: `date` of the base full (the full is identified by `chain_id` + `directory_name`). |
| `base_manifest_sha256` | hex string | Differential only: SHA-256 of the base's decrypted manifest bytes. |
| `chunk_size` | u32 | Plaintext chunk size, must equal 8 MiB. |
| `compression` | string | Must be `"none"` in 2.0. Reserved for 13.4; readers reject any other value with a "created by a newer RestoreSafe version" error. |
| `key_set` | object | See 4.4. |

`header_hash = SHA-256(all header bytes including magic, version, reserved, length)`.

The header is plaintext so that listing, health check, retention, chain grouping, and slot selection work without the password. It reveals directory name, dates, IDs, backup type, differential number (all visible in file names anyway), and the key set's slot types and labels. File names and contents are only in the encrypted sections.

### 4.4 Key sets and slots

A key set is created at enrollment (6.3) and copied unchanged into the header of every set written with it.

```json
"key_set": {
  "id": "hex(16 random bytes)",
  "created_utc": "2026-09-01T08:12:44Z",
  "auth_mode": 2,
  "slots": [
    {"type": "password_yubikey", "label": "YubiKey", "kdf": {...}, "challenge": {...}, "nonce": "b64", "wrapped": "b64"},
    {"type": "recovery", "label": "Recovery code", "kdf": {...}, "check": "b64", "nonce": "b64", "wrapped": "b64"}
  ]
}
```

Slot types per authentication mode:

| `auth_mode` | Regular slots | Optional |
|---|---|---|
| 1 Password | 1 × `password` | `recovery` |
| 2 Password + YubiKey | 1 × `password_yubikey` | `recovery`, always created (4.4.2) |
| 3 YubiKey only | 1 × `yubikey` | `recovery`, always created (4.4.2) |

Every key set has exactly one regular slot and at most one recovery slot; validation rejects any other count.

Slot fields:

- `kdf`: `{"alg":"argon2id","salt":b64(32),"time":u32,"memory_kib":u32,"threads":u32}`, validated against the read limits of SPEC-kdf 4.3; new keys get the values of `config.yaml` or the defaults of SPEC-kdf 4.1.
- `challenge`: YubiKey slots only; the existing `ChallengeData` (credential ID, hmac-secret salt, checksum).
- `check`: recovery slot only; see 4.4.2.
- `nonce`, `wrapped`: AES-256-GCM encryption of the master key (below).

#### 4.4.1 Key hierarchy

```text
V         = 32 random bytes                                   // key set master key, created at enrollment
secret    = password | password || hmac-secret | hmac-secret | recovery code bytes   (by slot type)
KEK       = Argon2id(secret, slot.kdf.salt, slot.kdf.params)  // 32 bytes
wrapped   = AES-256-GCM(KEK, slot.nonce, V, AAD = "RestoreSafe v2 slot" || key_set.id || slot index (u32) || slot.type)
data_key  = HKDF-SHA256(V, salt = header_hash, info = "RestoreSafe v2 data")
man_key   = HKDF-SHA256(V, salt = header_hash, info = "RestoreSafe v2 manifest")
```

- Unlocking tries only the slot(s) matching the factor the user provides, so each unlock costs one Argon2 derivation (as in 1.x).
- A wrong password or wrong YubiKey fails GCM authentication of the slot, so the credential is validated immediately from the header, before any data is read.
- New slots can only be created by someone who knows V. An attacker with write access to the backup directory can destroy backups but cannot add a slot they control to an existing key set.
- A key set read from a header is **untrusted until proven**: a slot that unwraps proves only that slot, not its sibling slots, and the plaintext header of a set can be forged as a whole (a valid trailer needs no key). What proves the whole key set is a section of the set it was read from: `man_key` depends on `header_hash`, so a manifest chunk that authenticates proves that the complete header, every slot included, was written by someone who knew V. Section 6.3 uses this before a key set is reused.
- HKDF comes from Go's standard `crypto/hkdf`; no new dependency.

#### 4.4.2 Recovery code

- 25 random characters (125 bits) in Crockford Base32 (alphabet `0123456789ABCDEFGHJKMNPQRSTVWXYZ`: no I, L, O, U), followed by a 5-character checksum group, displayed as 6 groups of 5: `7KQ2M-X9D4T-...-CHECK`. The 25 characters are the first 125 bits of 16 random bytes, 5 bits per character, most significant first.
- Checksum: `SHA-256("RestoreSafe recovery code|" || the 25 characters)`; its first 25 bits, 5 per character, most significant first, in the same alphabet.
- The slot's `secret` (4.4.1) is the 25 data characters as uppercase ASCII bytes, without dashes and without the checksum group.
- Input is case-insensitive and ignores spaces, tabs and dashes; I and L are read as 1, O as 0 (Crockford). Any other character, or a count other than 30, is rejected. The checksum catches typos before the slow Argon2 derivation.
- `check` in the slot stores the checksum group only. It is not secret, but it lets an attacker test a guessed code with one SHA-256 instead of one Argon2 derivation; with 125 random bits that search remains infeasible, which is why the recovery slot's security never rests on the KDF (SPEC-kdf 1).
- The recovery code alone unlocks the key set, **in every mode including 2FA**. The enrollment screen says so explicitly and tells the user to store the code in a password manager or offline (paper, safe), never next to the backups.
- Modes 2 and 3 always create a recovery code, whatever `recovery_code` says: it is the only way into the backups when the YubiKey is lost or broken. `recovery_code` decides only in mode 1.

#### 4.4.3 The YubiKey slot

A key set has one YubiKey slot. To unlock, RestoreSafe sends one WebAuthn hmac-secret request with the slot's credential ID in the allow list and its salt: the PIN and one touch.

### 4.5 Encrypted sections

Each section is a chunk stream identical to format 1 (`[1] flags | [4] length | [length] GCM ciphertext`, 8 MiB plaintext chunks, final-chunk flag, counter nonce) with two changes:

- Each section uses its own key (`data_key`, `man_key`), so the counter nonce restarts at 0 per section without (key, nonce) reuse.
- `AAD = header_hash (32) || section_id (1: 0x01 data, 0x02 manifest) || chunk_index (8) || flags (1)`.

Consequences: any modification of the header (e.g. `chain_id`, `set_type`, a slot) fails authentication of every chunk; sections cannot be swapped between each other or between sets.

All ciphertext chunks except the last in a section have the same size (5 + 8 MiB + 16 bytes), so the position of any chunk can be computed. Together with the file positions in the manifest (5.1), this makes random access possible (13.5, 13.6).

### 4.6 Trailer

Last 64 bytes of the logical stream, big-endian:

```text
[8]  magic "RSTRL\x00\x02\x00"
[8]  data section offset
[8]  data section length
[8]  manifest section offset
[8]  manifest section length
[4]  part count N
[4]  reserved = 0
[16] first 16 bytes of SHA-256 over the preceding 48 bytes
```

The trailer is a locator and a completeness marker, not a security boundary: a tampered trailer can only point to bytes that then fail authentication. Without the password, RestoreSafe checks: trailer magic and checksum valid, the part files present are exactly `001` to `N` (no gap, none above `N`, each name parsed and matching the header), `header + data + manifest + 64 == total size of all parts`, sections adjacent and in bounds, `reserved = 0`.

None of these checks authenticates anything: a forged set with a valid header and trailer passes them. Everything a password-free check decides (completeness, chain grouping, ordering, the current key set) is therefore a hint for planning and display; nothing is written, encrypted with, or deleted on the strength of plaintext alone where 6.3 and 9 say otherwise.

### 4.7 Atomic finalization

1. Write all parts as `<name>.enc.tmp` in the backup directory, each created exclusively (it must not exist). A set that would need a part above 999 fails here: the preflight can only estimate the number (the size of the files that are backed up plus 5 %, and 2 KiB per file for its TAR header, padding and list entry), and a part `1000` has no valid name (4.1).
2. Flush (`FlushFileBuffers`) and close every part as soon as it is full; after the trailer is written, flush and close the last part. A failed flush fails the set.
3. Rename parts `.tmp` -> `.enc` in ascending order, so the part holding the trailer is renamed last. A rename never replaces an existing file; one that fails, for example because a virus scanner still holds the part, is tried again for up to 30 seconds, as in 7.2.1.
   Then the new names are brought to the drive, before anything else such as retention (9) follows: on NTFS and ReFS by a flush of the folder, which writes the journal; elsewhere by a flush of each part, since FAT and exFAT write the names and later deletions in any order. A power cut could otherwise leave the new set under its temporary names, which the next backup deletes, and the older ones deleted (2.4.0 SF-51). A flush that fails fails the backup, except where Windows lets nobody change a finished file.
4. A set is considered complete only if the checks of 4.6 pass. A set with a missing or invalid trailer is reported as incomplete, is never offered as a restore point, and is never used as a base or as the source of the current key set.
5. At the start of every backup run (under the backup lock), leftover `*.enc.tmp` files matching the 2.0 naming pattern are deleted and logged.

## 5. Manifest

### 5.1 Format

JSON Lines, UTF-8, `\n` line endings, one object per line. Line 1 is the header object, followed by one entry per line in walk order, and a footer as last line. A line has less than 1 MiB; a backup whose exclude patterns make the header longer ends with an error (2.4.0 SF-63).

Header line:

```json
{"manifest_version":1,"set_type":"diff","chain_id":"ABC123","diff_number":2,"directory_name":"Documents","source_path":"C:/Users/phs/Documents","hash_alg":"sha256","exclude":["node_modules","*.tmp"]}
```

Entry lines (short keys keep the manifest small at high file counts):

```json
{"p":"Projects","t":"d","m":1727340000000000000,"b":1720000000000000000,"a":0}
{"p":"Projects/report.docx","t":"f","s":48213,"m":1727340000123456700,"c":1727340000123456700,"b":1720000000000000000,"a":0,"h":"9f86d0...","o":"D","off":1536}
{"p":"Photos/img001.jpg","t":"f","s":2849123,"m":1725180000000000000,"c":1725180000000000000,"b":1725180000000000000,"a":1,"h":"2c26b4...","o":"F"}
{"p":"Mail/archive.pst","t":"s","r":"The process cannot access the file because it is being used by another process."}
```

| Key | Meaning |
|---|---|
| `p` | Path relative to the source directory, `/` separators, valid per 5.2.1 (the same rules apply to TAR entry names). |
| `t` | `"f"` regular file, `"d"` directory, `"s"` skipped file (6.5). Links are not recorded, as in 1.x (6.4.1). |
| `s` | File size in bytes. |
| `m` | Last-write time, UTC, nanoseconds since Unix epoch (NTFS 100 ns precision). |
| `c` | NTFS change time, same unit. `0` if unavailable (e.g. FAT/exFAT sources). |
| `b` | Creation time, same unit. |
| `a` | Windows attributes restored by 2.0: bit mask of `READONLY` (0x1), `HIDDEN` (0x2), `SYSTEM` (0x4). |
| `h` | Lowercase hex SHA-256 of the file content as written into the TAR. |
| `o` | Origin of the content: `"F"` = data section of the chain's full backup, `"D"` = data section of this differential. In a full, always `"F"`. |
| `off` | Only when the content is in **this** set's data section: byte offset of the file's TAR header in the plaintext TAR stream. |
| `x` | Optional, `1` = stale: the file could not be read in this run; the entry refers to the older content in the full backup (6.5). |
| `v` | Optional, `1` = this set's data section contains a void TAR entry for this path that must be skipped (6.5). |
| `r` | Skipped files only: reason (OS error text). |

Directories and skipped files are never TAR entries; the TAR contains only regular file content.

Footer line:

```json
{"end":true,"entries":15234,"files":14002,"dirs":1231,"skipped":1,"stale":0,"total_bytes":32212254720,"data_bytes":1073741824}
```

`total_bytes` = sum of file sizes in the restore point (exact restore size). `data_bytes` = sum of file sizes in this set's own data section.

### 5.2 Validation rules (reader)

Hard error on any of: unknown `manifest_version`, header line fields disagreeing with the set header, missing footer, footer counts not matching the entries, duplicate path, duplicate path under case-insensitive comparison (would collide on NTFS), path failing 5.2.1, entry whose parent directory entry is missing, invalid hash length, negative size, unknown attribute bits, origin other than `"F"` (full) or `"F"`/`"D"` (differential), `off` present without the content being in this set, `off` missing for content in this set, two entries with the same `off`, `x` in a full backup.

#### 5.2.1 Path rules

A path (`p`, TAR entry name) is valid only when all of these hold; restore and verify check them before anything is created:

- Relative, `/`-separated, not empty, already clean (`path.Clean(p) == p`): no `.` or `..` segment, no empty segment, no leading or trailing `/`.
- No `\`, `:` (drive letters and alternate data streams) or NUL.
- At most 32,000 UTF-16 code units, the destination prefix included (checked in the restore preflight).

The reader enforces these rules even though the manifest is authenticated: they are what keeps a restore inside its destination if a key set is ever compromised.

**Names Windows can't create.** A segment with another control character (below 0x20) or one of `< > " | ? *`, a segment ending with a dot or a space (Windows strips them), and a device name (`CON`, `PRN`, `AUX`, `NUL`, `CONIN$`, `CONOUT$`, `COM` and `LPT` with `0`-`9`, `¹`, `²` or `³`, case-insensitive, as the whole name; Windows would open the device. Windows 11, which RestoreSafe requires, creates `aux.c` or `COM1.txt` as files) can't be restored under its name. Such a path is valid in a manifest, since backups made before 2.2 recorded any name, but nothing is created under it.

A segment with half of a surrogate pair (an emoji that a program cut in two) is treated the same in a backup, although Windows has such names: it has no UTF-8 form, so the manifest can't hold it. Backups made up to 2.3.0 stored such a file with its real name in the TAR and with one U+FFFD for each of its three invalid bytes in the manifest, and no restore or verification of that set got past it; the reader now takes the TAR name in the manifest's form, so the whole set restores, that file under the replaced name.

In detail:

- **Backup:** such a file or folder is not recorded, with its subtree, and is decided by its name before anything opens it. Like a link (6.4.1) it is counted and its path written to the log, and the preflight and the result state the count; unlike a link it is a warning, since renaming it backs it up. It is not an unreadable file (6.5) and doesn't hold back retention: the next backup leaves it out again.
- **Names that differ only in case.** A folder can hold two names that a manifest can't hold together (5.2): in a folder made case-sensitive, as WSL does, or because they have the same lower case although Windows tells them apart (`İ` and `i`, the Kelvin sign and `K`). The backup records the first in the order of the walk and leaves the other out with the same warning.
- **Restore:** such a file is not written but its content is read and checked against its hash as in verify; such a folder is not created, nor anything in it. The restore goes on and completes with a warning that counts them per folder; the log names each, a folder once for its contents.

### 5.3 Size and memory

About 250-300 bytes per entry: 15,000 files ≈ 5 MB, 1,000,000 files ≈ 300 MB. The manifest is written and read as a stream: the entries are held in memory, the serialized manifest never as a whole. Differential creation and differential restore hold one map `path -> entry` in memory (15,000 files ≈ 6 MB; 1,000,000 files ≈ 350 MB). See 13.3 for the constant-memory alternative.

## 6. Backup workflow

### 6.1 Automatic type selection (per source directory, before the password prompt)

First, the **current key set** is determined: the key set of the newest complete set in the backup directory (by `created_utc`, ignoring sets dated in the future, 6.1.1), if it matches the configuration (`authentication_mode`; `recovery_code` in mode 1 only). Otherwise a new key set is needed, which means a full backup for every directory (reason shown in the preflight, e.g. "New keys needed: recovery_code enabled in config.yaml").

If the backup directory contains no complete 2.0 backup set (first run, or the user deleted all backups), the preflight says: *"No existing keys found in the backup directory: new keys will be created."* Whenever new keys are created, the preflight also states that YubiKey registrations and any recovery code from earlier keys do not work for the new backups (they still open older backups that carry the old key set).

Then, per directory, a differential is chosen when **all** of the following hold, otherwise a full:

| Check | Source (no password needed) | Reason text shown when failing |
|---|---|---|
| A complete full backup of this directory exists (newest full = candidate base). | Headers + trailers | "No full backup found" / "Latest full backup is incomplete" |
| The base uses the current key set. | Base header | "New keys needed" |
| Differentials are enabled (`differential.enabled`). | Config | "Differential backups disabled" |
| The newest verification of no complete set of the chain failed. | Facts in the logs (GUI spec 11.4) | "The full backup of 2026-05-31 is damaged" |
| Base age < `differential.full_backup_interval_days`. | Base header `created_utc` | "Full backup is 31 days old (limit 30)" |
| Newest differential of the chain: data section length < `differential.max_size_percent` % of the base's data section length. Without an earlier differential this check passes. | Trailers | "Last differential was 57 % of the full backup (limit 50 %)" |
| The chain has fewer than 999 differentials. | File names + headers | "Chain ABC123 reached the maximum of 999 differentials" |

All checks need no password, so the complete plan is known and shown in the preflight before anything is written.

A chain with a damaged set isn't continued, because a differential of a damaged full backup can't be restored either. Until 2.3, the next backup was one, and ended as successful although the verification before it had named the damage. A failed differential ends the chain too: what failed may be its full backup. Damage is known from a verification, from a restore that failed on it, and from a backup that came across it (9) (2.4.0 SF-107). A log that can't be read, as when another program has it open, may name a damaged set: the backup then ends with a warning that says so, and nothing is deleted (9) (2.4.0 SF-115). Such a log isn't deleted either, nor by hand one that names a backup as damaged which is incomplete at that time (2.4.0 SF-117).

The size check compares the encrypted data section lengths from the trailers, which include TAR and encryption overhead; for real data this is negligible, for tiny test sources it is not. Differential numbers count every differential of the chain, complete or incomplete, so a number is never reused.

After the credentials are entered, the base is opened and its manifest is decrypted and validated (5.2). If that fails, the directory gets a full backup instead, and the run shows a warning naming the base and the reason; a differential is never written on top of a base that cannot be read. Retention doesn't count that base as a backup to keep (9).

#### 6.1.1 Sets dated in the future

`created_utc` is plaintext (4.6) and the clock that wrote it may have been wrong. A set whose `created_utc` lies more than 24 hours after the current time:

- is not used as the source of the current key set, nor as a base;
- is reported by the health check and the preflight as a warning naming the set and its date ("dated in the future"), with the remedy: check the PC clock that wrote it; delete the set if it isn't needed, or restore it like any other set (restore and verify still accept it);
- is never deleted by retention, and does not count as newest when retention ranks chains (9).

A clock that is wrong *now* (the new set is the one in the future) is not detectable this way; the 24-hour margin only absorbs time zones and small clock errors.

### 6.2 Preflight and override

The preflight shows, per directory, the planned type with its base or the reason for a full (6.1), and for the run the key set (existing or new, with its unlock methods), the needed and free space, the prompts that will follow (6.3) and what retention removes if the run succeeds (9). The window shows it in the Create backup window (GUI spec 6.1). The user answers with one of four choices (`interact.BackupAsPlanned`, `BackupFull`, `BackupNewKeys`, `BackupCancel`):

- **Start** runs the plan as shown.
- **Full backup instead** forces a full backup for every directory with the current key set (e.g. to start fresh chains). It is offered only when at least one differential is planned.
- **New keys + full backup** creates a new key set (enrollment, 6.3) and forces a full backup for every directory. Use it to change the password, replace a lost YubiKey, or get a new recovery code. Creating new keys needs no old credentials; older chains keep their old key set and remain restorable with the old credentials. It is offered only when an existing key set would be reused.
- **Cancel** ends the run; nothing is written.
- There is no "force differential": when the automatic rules choose full, a differential would violate a configured limit or has no valid base.

**Needed space.** The exact changes of a differential are known only after the password is entered (the full backup's manifest is encrypted), so the preflight estimates them from the directory listing: files whose last-write, creation or change time is at or after the full backup's creation count as changed. The change time matters for copies on some network drives, which keep the old creation time too (2.4.0 SF-91); it comes from one more listing per folder, not from opening each file. It shows `about <changed> (files changed since the full backup); up to <all files> if everything is backed up again`. The estimate misses files in folders moved or renamed since the full backup (they keep their times but get a new path), and on FAT and exFAT, which have no change time, also files that were moved or renamed themselves or got old times; the differential stores them anyway. Once the keys are unlocked, the backup compares the folders measured for the plan with those in the full backup's manifest and adds the files of folders that aren't in it to the total of the progress (2.4.0 SF-92); that needs no second look at the source.

- The free-space check of the backup directory fails only when even the estimate does not fit. When only the estimate fits, the preflight shows a warning; if the space then runs out, the backup stops and removes the unfinished set (4.7).
- Choosing a full backup or new keys when the estimate was used checks the free space again against all files, before anything is written.

### 6.3 Credentials

**Existing key set** (the normal case):
- Modes 1/2: prompt the password **once** (no confirmation needed; the slot validates it). Wrong password: up to 3 attempts, as in 1.x.
- Modes 2/3: the YubiKey PIN and one touch (4.4.3).
- Before the key set is reused, the set it was read from is authenticated (4.4.1): its first manifest chunk must decrypt with `man_key` derived from the unlocked V and that set's `header_hash`, and the key set in that header must be equal, field by field, to the one the plan read before the user unlocked it. The two reads are minutes apart, and a backup directory someone else controls can answer them differently; without the comparison, one key set would be proven and another copied. If it does not, the key set is not reused and nothing is written; the run stops with an error naming the set ("its header was changed or doesn't belong to these keys") and the remedy to remove that set or to choose **New keys + full backup**. RestoreSafe never falls back silently to an older set's key set.
- The unlocked key set is used for every directory in the run, full and differential alike.
- The YubiKey doesn't unlock the key set (modes 2/3): a YubiKey that was reset or is another one doesn't know the credential and can never unlock it again, but Windows reports this, wrong PINs and a cancelled prompt with the same error. So the backup asks (`YubiKeyRefused`): try again, or new keys + full backup, which shows the preflight with new keys (6.2) and asks again whether to start, or cancel (nothing written). The question says whether the key set has a recovery code, which keeps opening the older backups.

**Enrollment** (no usable key set, configuration changed, or new keys chosen in the preflight):
1. Modes 1/2: new password + confirmation; minimum length and strength enforced (6.6).
2. Modes 2/3: register the YubiKey and derive its secret (two Windows prompts, as in 1.x). A YubiKey without a FIDO2 PIN gets one in the first prompt: Windows asks for a new PIN.
3. If `recovery_code: true`, and always in modes 2/3: show the code with the warning of 4.4.2; the user stores it (copy button or paper) before the backup starts. There is no retype step.
4. Generate V, create all slots, and check each slot unwraps with the in-memory KEK before anything is written. For the recovery slot, the check starts from the **displayed** text: it is parsed with the input rules of 4.4.2, its KEK derived again, and the slot must unwrap to V. A code that would not work when typed in is never shown as valid.

The preflight states exactly which prompts will appear (password, YubiKey, recovery code).

### 6.4 Exclude patterns

```yaml
exclude:
  - "node_modules"
  - "*.tmp"
  - "~$*"
  - "Thumbs.db"
  - "/Cache"
```

- Applies to all source directories. Matching is case-insensitive (Windows semantics) with `path.Match` syntax (`*`, `?`, `[...]`).
- A pattern without `/` matches a file or directory **name** at any depth. A pattern containing `/` is anchored at the source directory root; a leading `/` is optional (`/Cache`, `Projects/*/build`).
- A trailing `/` matches directories only (`logs/`). Backslashes are treated as `/`.
- A matching directory is skipped including its whole subtree.
- Excluded entries are not recorded in the manifest. The active pattern list is recorded in the manifest header, and the count of excluded entries is logged per directory.
- Changing the list does not force a full: newly excluded files disappear from the next differential (like deletions); newly included files appear as new files.
- Invalid patterns are rejected at startup (config validation), not during the backup.

#### 6.4.1 What the walk records

The walk classifies every entry by its attributes and reparse tag, not by what a library reports as "regular":

| Entry | Recorded as | Notes |
|---|---|---|
| Directory without reparse point | `t:"d"`, walked | |
| File without reparse point | `t:"f"` | |
| File or directory whose reparse tag is **not a name surrogate** (`IsReparseTagNameSurrogate` false): cloud files (`IO_REPARSE_TAG_CLOUD*`, OneDrive, iCloud), WOF-compressed files (`compact /exe`), deduplicated files, and any tag not listed here | like the same entry without reparse point (`t:"f"`, or `t:"d"` and walked) | They hold the user's data. A cloud file that is online-only is downloaded by Windows when it is read; the preflight counts such files (`FILE_ATTRIBUTE_RECALL_ON_DATA_ACCESS`) and their size, and says they will be downloaded. A file Windows can't provide (offline, sync error) is unreadable (6.5). |
| **Name surrogate** (symbolic link, junction, mount point), or an app alias (`IO_REPARSE_TAG_APPEXECLINK`, such as `python.exe` in `%LOCALAPPDATA%\Microsoft\WindowsApps`; no name surrogate, but it leads to a program elsewhere and can't be opened; 2.4.0 SF-99) | not recorded, never followed | Following could leave the source or loop. |
| Socket (`IO_REPARSE_TAG_AF_UNIX`), pipe or device (also those of WSL, `IO_REPARSE_TAG_LX_FIFO`, `_CHR`, `_BLK`), or other non-file | not recorded | It holds no data and can't be opened. A warning, whatever `on_unreadable_file` says; retention isn't held back (2.4.0 SF-99). |
| Any entry whose name Windows can't create (5.2.1), checked first | not recorded, with its subtree | A warning: renaming it backs it up. |

Every entry that is not recorded is counted per kind, and its path is written to the log; the result and the preflight of the next run state the count ("12 links were not backed up"). Nothing is left out without a word. The source directory itself may be a junction or mount point (a redirected Documents folder): it is resolved once, and its target is walked. Where Windows doesn't know the target's path, as on some virtual drives, the link itself is walked; a source that is no folder any more ends the backup, so it never passes for an empty one (2.4.0 SF-58).

#### 6.4.2 Overlapping folders

- The backup directory, when it lies inside a source, is left out of that source with its whole subtree, like an exclude pattern, and the preflight says so in the folder's row. It is left out by whatever path the two are configured (a junction, a `subst` letter, a mapped network drive; 2.4.0 SF-44). Where names are case-sensitive, a folder with the same name but for case is another one and stays in (2.4.0 SF-59).
- A source that lies inside the backup directory, or equals it, is rejected (`SOURCE_INVALID`): its backup would contain the backup sets.
- A whole drive or network share (`D:\`, `\\nas\data`) is rejected as well (`SOURCE_INVALID`): it has no folder name to call its backup by (2.4.0 SF-56). So is a folder whose name Windows reserves for a device, or whose backup files would have names of more than 255 characters (2.4.0 SF-60).
- A source that lies inside another source is backed up twice, once in each; the health check reports it as information (`SOURCE_NESTED`) and the preflight says so in its row, so the user can exclude it on purpose.
- The comparison uses the resolved final paths (6.4.1), case-insensitive; for two that differ in case only, Windows is asked whether they are one folder, as a folder can have case-sensitive names (2.4.0 SF-57). Two entries whose final paths are equal, through a junction too, are the same folder (`SOURCE_DUPLICATE`).

### 6.5 Unreadable files

`on_unreadable_file: fail | skip` (default `fail`).

A file is unreadable when it cannot be opened (e.g. locked by another process, access denied), a read fails, or it changes while it is being copied. A directory is unreadable when it cannot be listed.

"Changes while it is being copied": the size, last-write time and change time are read from the open handle (`GetFileInformationByHandleEx`) before the first byte is copied and again after the last; any difference makes the file unreadable. The manifest records the values read **before** the copy, so if a change slips between the two reads unnoticed (a write within the time resolution), the next differential still sees new metadata and stores the file again. On FAT and exFAT the times say nothing about a file that is open for writing (6.8), and little about one written in the last 5 minutes (2.4.0 SF-53); such a file is read a second time after the copy, and other content makes it unreadable.

A file or directory deleted while the backup is running is not unreadable: it is simply not part of the backup, like a file deleted before the backup started. The count is logged per directory; this applies to both settings, so temporary files vanishing mid-run never abort a backup. When the source folder itself can't be reached any more, its files weren't deleted: the drive was pulled out or the network share is gone. The backup of the folder then fails (2.4.0 SF-35). An entry counts as deleted only when Windows says twice that it doesn't exist, with the source folder in reach before and after; otherwise it is unreadable. An entry with a reparse point is classified once, for its record and for the walk (2.4.0 SF-41).

- `fail`: abort the backup of that directory with a clear message naming the file (1.x behavior). No set is created for that directory.
- `skip`:
  - Full backup: record the file as `t:"s"` with the reason. An unreadable directory is recorded as `t:"s"` and its content is not backed up.
  - Differential backup, file present in the base: keep the base's entry (`o:"F"`) and mark it stale (`x:1`); the restore point contains the older version.
  - Differential backup, file not in the base: record as `t:"s"`.
  - If the failure happens after the file's TAR header was written, the remaining bytes are zero-padded and the entry gets `v:1` so restore skips the void TAR entry.
  - The log lists every skipped and stale file and ends with "Backup completed with warnings"; the result reports the run as finished with warnings (GUI spec BR-7).
  - Retention is skipped for a directory whose newest set contains skipped or stale entries, so an older backup that still contains those files is never deleted as a consequence.

### 6.6 Password minimum

When a new key set is created in modes 1 and 2, the password must have at least `password_min_length` characters (default 12). The value is configurable but never below 8; lower values are rejected at startup so a typo cannot allow trivially short passwords. Characters are counted, not bytes. The rule only applies to enrollment; unlocking an existing key set accepts whatever password was set.

**Strength.** Length alone accepts `aaaaaaaaaaaa`. A new password is also refused when it is easy to guess: digits only, few different characters, or mostly common words, names, years, repetitions and rows of keys. The rules, texts and tests are in [SPEC-password.md](SPEC-password.md).

**Encoding.** The password's bytes for the KDF are the UTF-8 encoding of exactly the UTF-16 text the edit control returns: no Unicode normalization, no trimming of spaces, no case folding. Text that is not valid UTF-16 (a lone surrogate) is rejected, at enrollment and at unlock, instead of being replaced. A password must be typed the same way on every PC that restores, possibly with a different keyboard layout; while a field of the enrollment dialog holds a character outside printable ASCII, a line of information under the fields says so ("Your password has a character that not every keyboard has. Make sure you can type it on the PC you'll restore on.") without refusing it. The line names no character, as the password is never shown (GUI spec 13.1); the dialog checks the fields as the user types, in buffers it zeroes, and keeps the line's place, so it doesn't change its size. At most 1,024 characters.

### 6.7 Creating a full backup

As today (walk -> TAR -> encrypt -> split), plus:
- The TAR producer computes SHA-256 of every file's bytes as they are copied into the TAR and emits a manifest entry per entry (including `off`). The manifest is held in memory only (about 300 bytes per entry, see 5.3) and never written to disk in plaintext; after the data section is finished, it is encrypted as the manifest section.
- Exactly `hdr.Size` bytes are copied per file (`io.CopyN`); a size change during the copy is an unreadable file (6.5).

### 6.8 Creating a differential backup

1. Load and validate the base manifest (5.2) into a map.
2. Walk the source in the same order as a full backup. For each entry:
   - Directory: record in the manifest.
   - File present in base as `t:"f"`, not stale, with identical `s`, `m`, `c`, `b` and `a`: record with the base's `h` and `o = "F"`. Not read. All of them are read from the file itself: the listing of its folder has the old size while a program has the file open (2.4.0 SF-45). When `c` is `0` (FAT/exFAT), only size, times and attributes decide; a change that keeps all of them is missed, as described in D6. There, a write through an open file changes no time until the program closes or flushes it (measured on exFAT, FAT32 and exFAT on a share; NTFS and ReFS update the times with each write). So on a source whose file system is of the FAT family, that of the drive its final path leads to (Windows names the local drive for a symbolic link to a share; 2.4.0 SF-55), and for any file without a change time, a file that a program has open for writing counts as changed: Windows refuses to open it for a reader that allows no writers (`ERROR_SHARING_VIOLATION`) (2.4.0 SF-49). A drive whose file system Windows doesn't name counts as one of the FAT family, and a file it doesn't answer for as open (2.4.0 SF-62).

     Times have a resolution: 2 s on FAT32, 10 ms on exFAT, a tick of the clock (up to 16 ms) on NTFS and ReFS. A file written again within it, right after the full backup read it, keeps its times. Measured: on FAT32 and exFAT, local and as shares, a second write straight after the first left the times as they were in 30 of 30 rounds (29 on the exFAT share). So when a base entry's last-write or change time is later than 5 minutes before the full backup's `created_at` (the margin covers the clock of a file server), the file is read, and it counts as unchanged only if its content has the base's hash (2.4.0 SF-53).
   - Otherwise (new or changed): stream into the TAR, hash while copying, record with `o = "D"` and `off`.
   - Unreadable: see 6.5.
3. Paths in the base but not in the walk are deleted; they simply do not appear in the new manifest.
4. Header gets `chain_id` (= base's chain ID), `diff_number` (highest existing number of the chain + 1), `run_id`, `base_date`, `base_manifest_sha256`, and the base's key set.
5. If nothing changed, a differential is still written (empty TAR + manifest). It is a valid, cheap restore point and documents that the run happened.

### 6.9 Post-backup verification and retention

- `verify_after_backup: true` verifies each new set per section 8. For a differential, only its own data section is checked (every new or changed file against its hash); the base is not re-read. So this result says nothing about the base, which may have been written while the setting was off, and the restore point counts as verified only when the newest result of the base is good too (GUI spec 11.4; 2.4.0 SF-108).
- Unchanged rule: if verification fails, retention is skipped.

## 7. Restore workflow

### 7.1 Selection

Restore points are listed per backup run, newest run first; every complete set is a restore point, and a differential is shown with the full backup it needs (GUI spec 7). The user selects sets of one run, and the frontend passes them to the workflow with the destination as a request (`restore.Request`, `verify.Request`; GUI spec 12.3); the workflow does not ask for them. Incomplete sets cannot be selected. A differential whose full backup is missing or incomplete is rejected in the preflight with the reason.

### 7.2 Preflight

Lists every set required (for a differential: `→ with full backup <name> (parts: N)` below the differential) with part count and completeness status. The space estimate adds the full backup's size for a differential, because both are read. What a differential restores can be much smaller, when files were deleted or stored in both: the preflight refuses only what the full backups in the selection need, and a differential that may not fit gives a warning (`RESTORE_SPACE_UNCERTAIN`). Once the keys are unlocked, the sizes in the manifest decide, for every set and before anything is written (2.4.0 SF-48). Each set is restored into a new folder `<destination>\<backup name>`, which must not exist yet, and neither may `<destination>\<backup name> (incomplete)` (7.7); existing files are never overwritten.

The preflight also checks the destination's file system (`GetVolumeInformation` of its nearest folder that exists):

- FAT32: a file of 4 GiB or more in the restore point (from the manifest's sizes once unlocked; before that, from the size of the restore point as an upper bound, a warning) is an error before anything is written: not even the `(incomplete)` folder stays.
- FAT32 and exFAT: a warning that timestamps are rounded (FAT32: 2 seconds) and that the restored files can't be compared by change time; the restore still checks every hash.
- A file system that doesn't report persistent ACLs or is a network share: no check; 7.6 applies as far as the target keeps times and attributes, and a failure to set them is a warning per file, not a failed restore. The log names each one with the reason; the result counts them per folder (GUI spec RW-8).

#### 7.2.1 Writing inside the destination

- The restore writes into `<destination>\<backup name> (incomplete)`, created with a call that fails when it exists (`CreateDirectory`) at the start of the restore, not only checked in the preflight; if it exists by then, the restore stops before writing. Only after the final checks of 7.7 pass is it renamed to `<destination>\<backup name>` (a rename that fails when the target exists). A rename that fails, for example because a virus scanner still holds a file, is retried for up to 30 seconds; if it still fails, the restore is reported as complete and verified, in the folder with the `(incomplete)` name, with the remedy to rename it.
- The destination folder and the restore folder must not be reparse points (junctions, symlinks, mount points). Before each directory or file is created, its parent directory is checked again: if a folder of the restore tree has become a reparse point (another process replaced it), the restore stops as failed.
- Every file and directory is created exclusively (`CREATE_NEW`; a directory with `CreateDirectory`); a name that exists already, also by a case-insensitive collision, is a hard error, never an overwrite. Windows may give a long name a short one that another entry really has (`rechnung 2020.pdf` becomes `RECHNU~1.PDF`, too, and the backup holds a `rechnu~1.pdf`). So in each folder the entries whose names look like short ones are created first, files as empty ones that keep the name free until their content comes; Windows then gives the long name another short one (2.4.0 SF-54).
- Files are opened without following reparse points, and long paths use the `\\?\` form, so 5.2.1 is the only rule on names.

### 7.3 Credentials

One unlock per distinct key set in the selection (normally one). The user authenticates with the regular factor (password and/or YubiKey) or chooses the recovery code instead (`ChooseUnlockMethod`) when the key set has a recovery slot.

### 7.4 Restoring a full

1. Decrypt the manifest.
2. Create all directories listed in the manifest.
3. Stream the data section, extract every file whose manifest entry has content in this set, and hash every file while writing. Skip TAR entries marked `v:1`.
4. Final steps (7.6, 7.7).

Binding of TAR entries to the manifest (7.4 and 7.5): a TAR entry is accepted only when it is a regular file (`TypeReg`; PAX extended headers for long names are allowed, any other type flag, links included, is a hard error), its name equals the `p` of a manifest entry whose content is in this set, its header starts at that entry's `off`, and its size equals the entry's `s`. A TAR entry that matches no such entry is a hard error, except the void entries marked `v:1`. Entries after the TAR end-of-archive marker, or data section bytes after it other than padding, are a hard error.

### 7.5 Restoring a differential

1. Decrypt the differential's manifest (target state). Decrypt the base's manifest; check `SHA-256(base manifest) == base_manifest_sha256`, that `chain_id`, `directory_name`, and `base_date` match the base header, and that both use the same key set. One unlock (7.3) opens both sets.
   Before anything is written, every target entry with `o = "F"` (stale ones included) must have a base entry with the same path, `t:"f"`, the same `s` and `h`, content in the base's data section and no `v:1`. Any entry without one is a hard error naming it, so a broken pair fails in seconds instead of after the base's data section has been read.
2. Create all directories listed in the target manifest.
3. Stream the base's data section: extract only files whose target entry has `o = "F"`; skip everything else (superseded or deleted files are never written). For each extracted file, the hash must equal the target entry's `h`.
4. Stream the differential's data section: extract every file with a target entry `o = "D"` and a matching hash; skip TAR entries marked `v:1`. Any other TAR entry is a hard error.
5. Final steps (7.6, 7.7).

### 7.6 Timestamps and attributes

The manifest holds times as nanoseconds since 1970 in 64 bits, which cover 1677 to 2262. An earlier or later time, which some programs set by mistake, is stored modulo 2^64; as every Windows time is a multiple of 100 ns, the remainder tells it apart, and the restore sets the original (2.4.0 SF-61).

After each file's hash is confirmed: set creation and last-write time (`SetFileTime`), then attributes (`SetFileAttributes`; read-only last). After all files are written: set directory times and attributes, deepest directories first (writing files changes the parent directory's times). Uses `golang.org/x/sys/windows`, already a dependency.

Still not restored (README "Known limitations"): symlinks/junctions, permissions/ACLs/ownership, last-access time, alternate data streams, EFS encryption and NTFS compression flags.

### 7.7 Final checks

- Every file entry of the target manifest was written exactly once with a matching hash and size; a file whose name Windows can't create (5.2.1) was read and checked instead of written.
- No TAR entry was ignored except those explicitly skipped (superseded in 7.5 step 3, `v:1`).
- Skipped and stale files are listed in the log and counted in the result (GUI spec RW-8): files that are not in this restore point because they could not be read during backup, and files restored in an older version from the full backup's date.
- The files are on the drive before the folder gets its final name, so that a power cut can't take content from a restore that counts as complete (2.4.0 SF-40). On NTFS and ReFS the data of each file is written when it is finished (`NtFlushBuffersFileEx`, data only), and once at the end the journal and the drive's cache (`FlushFileBuffers` on the folder); measured on an SSD, that costs 0.3 ms per file, about half of a full flush for each. On other file systems each file is flushed completely. On a network drive each file is flushed completely too, whatever drive the server has: Windows may send what it holds of a file only after the file was closed, and then nobody learns that the server was full or gone (2.4.0 SF-43; measured on a share, 0.7 ms per file, 5 %). The drive that the final path leads to counts: Windows names the local drive for a symbolic link to a share (SF-50). A flush that fails fails the restore, unless the file system knows no flushes.
- On any failure, cancellation included: stop, report which entries are affected, leave the partially restored folder in place under its `(incomplete)` name (7.2.1), and state clearly that the restore is **incomplete** (the log lists the missing/invalid paths). A file whose hash or size did not match is deleted, so no file with wrong content is left under its real name. The folder is never renamed to its final name and never presented as a successful restore; its name keeps saying so after RestoreSafe is closed.

## 8. Verify workflow

Verify performs the restore algorithm of section 7 with all writes replaced by hashing to `io.Discard`. A full verify therefore checks decryption, TAR structure, **and every file hash** against the manifest (stronger than 1.x). Verifying a differential verifies the complete restore point (base + differential). When the error is in the base, the base gets a failed result too, not only the differential (2.4.0 SF-107). A verification that fails because Windows can't read the set (the network drive is gone, a file is in use, access is denied) says nothing about the set: its result is marked as `unreadable` and never makes the set a damaged one (6.1, 9). Any other error of a drive that can't read its own data back (a bad sector, a checksum of ReFS that doesn't match) means that the set is damaged, in a verification as in a restore or a backup that comes across it (2.4.0 SF-109, SF-114). So does content that decrypts well but doesn't have the form RestoreSafe writes, such as a TAR header that is wrong (2.4.0 SF-116). The recovery code can be used, as in restore.

What a restore would not bring back as it was is listed in the log and counted as a warning, as in 7.7: files that could not be read during backup, files held in an older version, and names Windows doesn't allow (5.2.1) (2.4.0 SF-64).

## 9. Retention

**When retention runs for a directory.** At the end of a backup run, per directory, and only when all of these hold:

1. This run wrote a new complete set for the directory. A directory whose backup failed, was cancelled, or was not reached is left untouched.
2. That new set was read back from disk after its rename and passes the checks of 4.6 (header parsed and matching its file names, trailer valid, part sizes adding up), and, with `verify_after_backup`, its verification (8) passed.
3. The set contains no skipped or stale entries (6.5).
4. The metadata of every set of the directory could be read, and every log of a run.

**What it never deletes:** the sets this run wrote; the chain of the directory's newest complete set; a set dated in the future (6.1.1); anything not matching the 2.0 naming pattern.

**Counting.**

- `retention_keep` = number of **chains** to keep per directory: 0 keeps all, otherwise at least 2. Retention deletes right after the new set's last flush, and a backup directory whose flushes are not durable (a NAS whose SMB server confirms a flush before the data is on disk) can lose the new set's last writes in a power loss shortly after; the second chain is then the backup that is left. A 1 in the file is used as 2 and reported (`CONFIG_ADJUSTED`, GUI spec 11.8), so the file still loads and restores keep working (refactoring after 2.1.0 RF-123). Only chains whose full is complete count; they are ordered by their full's `created_utc`, sets dated in the future excluded from the ranking (they are kept in addition). The chain this run wrote to comes first whatever its date: after a clock that was some hours ahead was corrected, older backups are dated later (2.4.0 SF-42).
- A chain whose full backup can't be read isn't one of the chains to keep: another one would be deleted in its place, perhaps the last good one. Its structure, which is all the plan can check without the keys, may still be complete. So before a run deletes anything of a directory, it decrypts and validates the file list of every full backup there that counts as kept, as it does for a base (6.1). When one fails, its chain is kept in addition, the next older chain counts instead and is checked in turn, and the run warns. Only damage to the file list is found this way; damage to the files themselves is what a verification finds (8). A full backup with other keys than the run's can't be checked and counts. A damaged chain goes when enough good ones are newer, as any other, or by hand (9.1) (2.4.0 SF-105).
- A chain with a set whose newest verification failed (6.1) doesn't count either, and is kept in addition, with all its differentials: an older one may be good. The plan knows this, so its list of removals is right (2.4.0 SF-107).
- Deleting a chain deletes its full and all its differentials, complete or not: the differentials first, highest number first, the full last, so an interrupted cleanup never leaves differentials without their full. The differential numbers decide the order, not the dates, which a clock that was set back can turn around.
- A log file is deleted when no remaining set has its run ID as `run_id` (header). A set whose header can't be read doesn't name its run; the logs of its date are kept. So is a log that names a remaining set as damaged (2.4.0 SF-107).
- `differential.retention_keep_differentials` (0 = keep all) limits the **complete** differentials within **each** kept chain; the oldest (lowest numbers) are deleted first. The newest complete differential is always kept, and so is any differential with a higher number (complete or not), so differential numbers are never reused. The two settings are independent: either one alone enables cleanup.
- Incomplete sets (no valid trailer) are never deleted by themselves, only with their chain when its complete full backup goes. Such a set can be a backup that the user is moving back into the backup directory, and its files are then the only copy; what a crash leaves looks the same. The health check names each of them (11), and the user can delete it by hand (9.1; 2.4.0 SF-98).
- Nothing is deleted of a chain that got a set, or files of a set, during the run, other than what the run wrote: the plan the user confirmed didn't list it. Such a chain doesn't count for `retention_keep` in this run; the next one treats it like any other (2.4.0 SF-98).
- The parts of a set are deleted the last one first, after a check that each of them can be deleted: a part in use leaves the set whole, and what a crash leaves still has its header, so it counts as incomplete, doesn't stop later cleanups, and can be deleted by hand. A part that isn't there counts as deleted already only while the backup directory can be reached (2.4.0 SF-36, SF-37).
- Every deletion is logged with the set's name; a deletion that fails is logged, the remaining deletions of that chain are not attempted (a chain is never left with a deleted full and kept differentials on purpose), and the run ends with warnings.

### 9.1 Deleting a backup by hand

The user can delete a backup on Restore backup (GUI spec BK-10); retention stays the only deletion that runs by itself.

- **What is deleted.** The sets of one backup run, as Restore backup selects it (BK-4): all its folders, or only the one its folder filter shows (2.4.0 SF-86), so the run keeps its other folders; or one incomplete set, which belongs to no run. A full backup takes every set of its chain with it, complete or not, also the differentials that later runs wrote: none of them can be restored without it. A differential takes nothing else, since the others need only the full backup. `plan.Deletion` computes the list; the window and the workflow use it both.
- **A run without sets,** which was cancelled or failed before a folder was backed up, or whose sets were deleted by hand, has only its log: deleting the run deletes the log, under the same lock, and writes none itself. When the log holds the newest result of a verification of a set that is still there, such as the damaged full backup of a differential deleted before, that result goes into the log of the set's own run first; if it can't, the log isn't deleted (2.4.0 SF-113). A run that has a complete set again since the window showed it keeps its log (2.4.0 SF-101).
- **The list is checked again.** The workflow takes the lock, reads the inventory and computes the list once more; if it differs from the list the window showed (sets added, deleted or changed in Explorer or by another PC since), nothing is deleted and the user is asked to look at the list again.
- **The lock** is the exclusive one of a backup (14), with its wait for a lock this PC left behind; no restore, verification or backup runs beside it. The window offers no deletion while one of its own operations runs.
- **Order.** Chain by chain, as retention deletes (9): the differentials first, the highest number first, the full backup last. A deletion that fails stops there, and so does a cancel, which takes effect between two sets: what is left is never a differential without its full backup. The parts of a set are deleted as retention does (9); a set whose deletion stopped in its parts is incomplete and is reported as such by the health check (11).
- **Never deleted:** anything that isn't a part of the listed sets: other sets, 1.x files, `.tmp` leftovers, and logs, except that of a run without sets.
- **The log.** The deletion appends to the log of the selected run: the list, each set as it is deleted, and a `delete` fact (GUI spec 11.4). The log isn't deleted with the sets, so a run without sets stays on Restore backup with the link to its log (BK-1), until the user deletes it or the next cleanup of old backups removes it like any log without sets (9). A set whose header can't be read, such as an incomplete one, names its run only when it is a full backup, whose chain ID is the ID of its run; otherwise the deletion writes a log of its own, dated today.
- **No password.** Whoever can write to the backup directory can delete its files anyway; the window says so. Deleted files don't go to the recycle bin: a network drive has none, and the sets can be larger than it.
- **Keys.** When the deleted sets were the newest, the next backup takes its keys from the newest set that is left (6.2), or creates new ones when none is. There is no stronger warning for the last backup of a folder: typing the word the window asks for is the confirmation (owner, 2026-12-18; to be looked at again after the owner tests).

## 10. Security considerations

- File names, file contents, and all metadata of backed-up files are only in encrypted sections, with the exception of the log file below.
- Plaintext header content: directory name, dates, `created_utc` (to the second), `app_version`, IDs, backup type, key set ID and creation time, slot types and labels, Argon2 parameters, YubiKey credential IDs and hmac salts. None of these is secret, but the credential ID links all key sets made with one YubiKey.
- Plaintext trailer and file sizes: the data section length reveals the stored size of each set (for a differential, how much changed), and the manifest section length the approximate number of entries (about 250-300 bytes each, 5.3).
- **The log file** (`YYYY-MM-DD_RUNID.log`) is plaintext in the backup directory. It names the source paths and, for skipped, stale or failed files, their relative paths and the OS error; at `log_level: "debug"` more file paths. The README and the Create backup window, in its note when new keys are created (the one screen every mode passes then), say that the backup directory therefore reveals these names; links that were not backed up are named too (6.4.1). Facts in the log (GUI spec 11.4) are unauthenticated: they feed display (warnings, verification badges) and never a decision to reuse keys or to delete. One fact counts for a backup, and only towards caution: a failed verification leads to a full backup instead of a differential and to more backups kept (6.1, 9). Someone who forges one gains nothing but disk use; someone who removes one could as well delete the backup.
- Header, slots, and sections are authenticated; any tampering fails decryption rather than producing wrong data.
- The recovery code is a full alternative credential: it bypasses the YubiKey in mode 2. It is always created in modes 2 and 3, and optional and off by default in mode 1 (4.4.2).
- The key set is reused until the user creates new keys (6.2). Compromise of the password (mode 1) exposes all backups using that key set, as with 1.x when the same password was used. Creating new keys is the documented response to a suspected compromise.
- No credentials or keys are ever written to disk outside the encrypted slot format. Unattended operation is permanently out of scope (1.3).

## 11. Startup health check and migration

- Reads the header and trailer of every set (no password). Reports: incomplete sets, differentials with missing/incomplete base, header/file-name mismatches, unexpected `.tmp` files.
- A differential whose full is missing is reported with the chain ID, e.g. *"[Documents] differentials DIFF001-DIFF004 of chain ABC123 can't be restored: the full backup `[Documents]_ABC123_2026-09-01_FULL-*.enc` is missing. Restore the FULL files of ABC123 from your copy, or delete the DIFF files of ABC123."*
- Shows the current key set summary (created date, slot types) and whether the configuration requires new keys at the next backup.
- If 1.x files are found (`[Name]_DATE_ID-SEQ.enc`, `.challenge`): report them as information (`LEGACY_1X`, GUI spec 11.8): RestoreSafe 2 cannot restore them, RestoreSafe 1.0.2 can, and 2.x never modifies or deletes them. This never blocks a backup.

## 12. Configuration

Keys introduced or changed in 2.0 (the other 1.x keys keep their meaning, except the removed `io_diagnostics` below). The complete list with defaults is `config-SAMPLE.yaml` and the README's option table; later keys such as `reminder_days` are specified where they are used (GUI spec decision 2).

```yaml
# Number of backup chains (a full backup plus its differential backups) kept per
# source directory. 0 = keep all (default); otherwise at least 2 (section 9). A 1
# is used as 2, with a warning.
retention_keep: 0

# Files and directories to leave out of every backup. See README for the syntax.
# Default: none
exclude: []

# What to do when a file cannot be read (e.g. locked by another program):
# "fail" = abort the backup of that directory (default)
# "skip" = continue, list the file as skipped, and mark the backup with a warning
on_unreadable_file: "fail"

# Create a recovery code when new keys are created. The code can restore every
# backup made with those keys, even without password or YubiKey. Store it offline.
# Modes 2 and 3 always create one, so a lost YubiKey doesn't lose the backups.
# Default: false
recovery_code: false

# Minimum password length (in characters) when new keys are created.
# Default: 12  |  Minimum: 8  |  Maximum: 256
password_min_length: 12

differential:
  # Create differential backups when a valid full backup exists.
  # false = every run creates a full backup.
  enabled: true
  # Create a new full backup when the latest full backup is at least this many days old.
  # Range 1-365. Default: 30
  full_backup_interval_days: 30
  # Create a new full backup when the latest differential backup has reached this
  # percentage of the full backup size. Range 1-100. Default: 50
  max_size_percent: 50
  # Differential backups kept per chain (oldest deleted first). 0 = keep all.
  retention_keep_differentials: 0
```

Changing `authentication_mode`, or `recovery_code` in mode 1, requires new keys; the next backup announces this in the preflight and creates full backups.

Removed settings: `io_diagnostics` (2.0; `log_level: "debug"` includes the I/O diagnostics of a backup: progress every 2 seconds, a warning when no data moves for 10 seconds, write calls and part sizes) and `yubikey_spare` (2.1; there is no spare YubiKey). A file that still contains one loads and the setting is ignored; at start, RestoreSafe names it and offers to remove it (GUI spec 11.6, ST-10).

## 13. Optional future enhancements (not implemented)

### 13.1 Content-based change detection

`differential.change_detection: metadata | content`. In `content` mode every source file is hashed and compared against the base's `h`, so changes that leave size and both timestamps untouched (writes through a mapped view, raw disk writes, deliberate timestamp forging) are also detected. Costs one full read of the source per differential. No format change.

### 13.2 Block-level differentials

For large files that change partially (VM images, databases, PST files): store changed fixed-size blocks (or content-defined chunks) instead of the whole file. Requires per-block hashes in the base manifest (e.g. `"bl":[...]` per 4 MiB block) and a new entry kind for "patch against base block list". Would raise `manifest_version`.

### 13.3 Constant-memory comparison

Sort manifest entries by a component-wise path order that matches the walk order and compare base and source as a streaming merge instead of a map. Only needed for multi-million-file sources.

### 13.4 Compression

Compress data and manifest sections before encryption, skipping already-compressed file types. Uses the reserved `compression` header field. Needs a fast codec to not slow down large backups (Go's standard `compress/flate` is slower than the current pipeline).

### 13.5 Single-file and folder restore

Browse or search a restore point's manifest and restore selected paths. Uses `off` and the fixed chunk size to decrypt only the needed chunks.

### 13.6 Recovery mode for damaged backups

When a chunk fails authentication (bit rot, bad sector), restore all files that do not overlap the damaged chunk(s) and list exactly which files are lost, instead of stopping at the first error. Uses `off`, `s`, and the fixed chunk size.

### 13.7 Volume Shadow Copy

Back up from a VSS snapshot so open/locked files are captured consistently. Requires administrator rights; would complement `on_unreadable_file`.

### 13.8 Per-source exclude patterns

Allow `exclude` per source directory in addition to the global list.

## 14. Error handling principles

- An error message names the affected folder or set once and has a remedy where the user can do something; the log writes it as `<message> Remedy: <remedy>`. The rules of messages are in CONTRIBUTING section 6.
- Never fall back silently: when a differential is impossible, the preflight says so and why, and the run writes a full.
- A differential is never written if its base cannot be fully validated (header, trailer, manifest decryption, manifest validation).
- The plaintext manifest exists only in memory; it is never written to a temp file.
- Key material (password, hmac-secret, KEK, V, derived keys, recovery code) is zeroed after use, as 1.x does for passwords.
- The existing backup lock serializes backup runs; restore/verify never change a set: the only thing they write in the backup directory is their run's log file.
- **The lock** is a byte-range lock (`LockFileEx`, first byte) on `restoresafe.lock` in the backup directory, taken without waiting: a backup takes it exclusively, restore and verify shared, so any number of restores and verifications run together but never beside a backup, and retention never deletes parts another process reads. The lock is held from before the first file of the backup directory is read until the run's last write. The file's existence means nothing: a lock file left behind by a crash never blocks, since Windows releases the lock with the process, and the file is kept on release. On a medium where the lock file can't be created or opened, a backup refuses to start (`BACKUP_DIR_NOT_WRITABLE`), and restore and verify go on with the warning `BACKUP_DIR_NOT_LOCKED`.
- **No locks at all.** Only `ERROR_LOCK_VIOLATION` (and `ERROR_IO_PENDING`) says that another process holds the lock. Any other error, and a lock file that can't be created, means that the directory can't be locked, as on a read-only medium or a drive or server without file locks: a restore or verification then goes on with a warning (`BACKUP_DIR_NOT_LOCKED`), a backup ends with the reason (2.4.0 SF-47).
- **The holder line.** A backup writes one line at offset 4096, a page after the locked byte, as JSON: computer, Windows user, process ID, process start time, and the time it took the lock; it empties the file on release. Restores and verifications, which share the lock, write none. A run that can't get the lock reads the line (the locked byte doesn't cover it; a line at offset 1 couldn't be read on the Mac, which refused the read as if it touched byte 0, presumably rounded down to a sector or page) and words the refusal:
  - another PC: "RestoreSafe on PC-OFFICE is backing up in "…" since 08:12.", with the remedy to wait, which adds that the lock is released within a few minutes if that PC was switched off or lost its connection;
  - this PC, and the process of the line is a running RestoreSafe: "Another RestoreSafe window is backing up, restoring or verifying in "…"." (a restore or verification: "A backup is running in "…"."). It counts as running when all three match: the process ID exists, its image has this program's name, and it started no later than the time in the line (Windows reuses process IDs); a process whose details can't be read counts as running. The process itself never counts: it runs one operation at a time and holds no lock when it starts one, so its own line is left from an earlier run whose close a server kept after a network drop (the Mac doesn't, other servers may). Without a line, the lock counts as held by a RestoreSafe on this PC when another RestoreSafe process runs here;
  - otherwise (this PC and the process doesn't run, or no line and no other RestoreSafe process here) the lock is probably left by this PC: a network share keeps the lock of a client that disappeared (switched off, crashed) for a few minutes, 2 min 22 s measured on the Mac (refactoring plan RF-126). The run says so in its window ("…is locked, probably by this PC after a lost connection. A network drive releases such a lock within a few minutes; RestoreSafe tries again every 5 seconds.", `interact.UI.WaitingForLock`) and tries again every 5 seconds for up to 5 minutes; **Cancel** of the window ends the wait. After 5 minutes it fails with "The backup directory "…" is still locked, probably by this PC after a lost connection."
- **Network drops.** A drop doesn't need its own handling of the lock (measured, refactoring plan RF-126): a handle kept open through a drop of minutes reattaches with its lock, and a handle closed during a drop (a run that ends with a network error) leaves nothing behind once this PC reconnects. A server may also hold up the open of `restoresafe.lock` itself while a client that disappeared still has it open, until it drops that open; the run then never sees the lock held and doesn't show the wait, and its window seems to hang for those minutes (seen once on the Mac, for a restore).

## 15. Tests

What the tests must keep covering is in [SPEC-test.md](SPEC-test.md).
