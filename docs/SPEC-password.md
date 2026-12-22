# Specification: Strength of new passwords

| | |
|---|---|
| Status | Agreed 2026-12-22. Implemented in RestoreSafe 2026-12-22 (SF-32), not released; not implemented in MountSafe |
| Applies | RestoreSafe (new keys in modes 1 and 2, SPEC-core 6.3, 6.6) and MountSafe (Create vault in modes 1 and 2, MountSafe SPEC-core 6.1) |
| Origin | Review of the encryption after RestoreSafe 2.3.0: the password of mode 1 is the weakest link, and only its length is checked |
| Copies | Identical in RestoreSafe and MountSafe (`docs/SPEC-password.md` in each). RestoreSafe is the master, as for SPEC-kdf |

## 1. Why

An attacker with a copy of the files guesses offline, without limit (SPEC-kdf 1). Argon2id makes each guess expensive, but `Password2026!` is among the first guesses, whatever one costs. With `password_min_length` alone, `aaaaaaaaaaaa` is accepted.

**Goal:** refuse passwords an attacker tries early. **Not a goal:** to measure strength. A password that passes isn't proven strong, and neither program says that it is.

## 2. When the rules apply

- Only when a password is **chosen**: new keys in RestoreSafe, Create vault in MountSafe. Never when unlocking, so every existing backup and vault opens as before.
- In mode 2 as in mode 1: the password is what is left once the YubiKey and its PIN are stolen.
- The rules can't be switched off. `password_min_length` stays (default 12, at least 8) and is checked first.

## 3. The rules

A password is refused when one of these holds, checked in this order:

| # | Rule | Refuses, for example |
|---|---|---|
| PW-1 | It has fewer characters than `password_min_length`. | |
| PW-2 | It has only digits and separators (space, `-`, `.`, `/`), and fewer than **20** digits. | `739104628157`, two dates |
| PW-3 | It has fewer than **5** different characters, regardless of case. | `aabbccddaabbccdd` |
| PW-4 | It has fewer than **7** units (3.1). | `P@ssw0rd2026!`, `SommerWinter2026` |

20 random digits are about 66 bits; 12 are only about 40.

### 3.1 Units

A unit is a piece an attacker guesses at once. Go through the password from the left, with letters in lower case. At each position, take the longest of these pieces, count 1, and go on after it. Where none fits, the single character counts 1.

| Piece | Definition |
|---|---|
| Listed word | A word of the list (3.2), or of the personal words (3.3). A typed character also stands for a letter it often replaces: `0` o; `1` and `!` i, l; `3` and `€` e; `4` and `@` a; `5` and `$` s; `7` t; `8` b. |
| Row | At least 4 neighbours, forwards or backwards, in `abcdefghijklmnopqrstuvwxyz`, `01234567890`, `qwertzuiopü`, `qwertyuiop`, `asdfghjklöä`, `yxcvbnm`, `zxcvbnm`. |
| Repetition | At least 3 characters that also start at an earlier position of the password; the two may overlap. |
| Year | 4 digits starting with `19` or `20`. |

`P@ssw0rd2026!` is `P@ssw0rd` + `2026` + `!`: 3 units.

### 3.2 The word list

- One word per line in lower case, sorted, embedded in the program: `internal/security/password/common.txt`. The first version, of 2026-12-22, has 8,338 words; the units of 7.1 belong to it.
- **Source:** the entries of `10k-most-common.txt` of SecLists (MIT) that consist of at least 4 letters and nothing else, plus a short own list: German and English seasons, months and weekdays, `passwort`, `kennwort`, `geheim`, `backup`, `sicherung`, `tresor`, `restoresafe`, `mountsafe` and the like.
- The file starts with comment lines that name the source, its date and the MIT licence text.
- The list may change in any release: it affects only passwords chosen later.

### 3.3 Personal words

The Windows user name and the computer name, each split at characters that aren't letters, count as listed words where a part has at least 4 letters.

## 4. What the user sees

**Hint** of the password field, in place of the length alone:

> At least 12 characters. Safe choices: one your password manager creates, or six random words.

RestoreSafe adds, as before: "You need it for every backup and every restore."

**Refusals**, under the fields, where the length error is today:

| Rule | Text |
|---|---|
| PW-1 | as today |
| PW-2 | *"A password of digits only needs at least 20 of them. Use one your password manager creates, or six random words."* |
| PW-3, PW-4 | *"This password is too easy to guess: it is mostly common words, names, years, repetitions or rows of keys. Use one your password manager creates, or six random words."* |

- The text never says **which** part was recognised: the dialog may be seen by others.
- There is no strength meter and no "strong": the check can't know it (section 1).
- **RestoreSafe** checks on **Next**, as it does the length. A refused new password no longer ends the backup after three tries: nobody is guessing here, and **Cancel** is always there. The limit of three stays for unlocking.
- **MountSafe** checks while the user types, like the other fields of the window. The text appears once the password has the minimum length, and **Create** stays disabled.

## 5. Security of the check itself

- The password is checked in `[]byte` and `[]rune` buffers that are zeroed afterwards, never as a Go string (RestoreSafe SPEC-gui 13.1).
- **Nothing about the result is logged**, neither the refusal nor its rule. RestoreSafe's log lies in plaintext next to the backups and would tell an attacker where to look.
- Nothing is sent anywhere: no lookup in online lists of leaked passwords.

## 6. Code

- Package `internal/security/password`: `Check(pw []byte, minLength int, personal []string) error`. It returns one of `ErrTooShort`, `ErrDigitsOnly`, `ErrGuessable`, or nil. `personal` holds the names as Windows gives them; `Check` splits them (3.3). It does no input or output, imports only the standard library, and is copied to MountSafe unchanged.
- **RestoreSafe:** `readNewPassword` (`internal/workflow/backup/keys.go`) calls it in place of its own length check. The words belong to `internal/gui/view/strings.go`. New package in `internal/architecture`, coverage floor in `scripts/ci/test-coverage-floors.txt`.
- **MountSafe:** the Create vault window calls it on every change; the vault package calls it again before it creates the keys.

## 7. Tests

### 7.1 Vectors

With `password_min_length` 12 and no personal words, unless stated. The units must match exactly, so both programs decide alike. They depend on the list; a new list may change them.

| Password | Units | Result |
|---|---|---|
| `aaaaaaaaaaaa` | 2 | PW-3 |
| `aabbccddaabbccdd` | 9 | PW-3 |
| `abcdefghijkl` | 1 | PW-4 |
| `qwertzuiopas` | 3 | PW-4 |
| `Password2026!` | 3 | PW-4 |
| `P@ssw0rd2026!` | 3 | PW-4 |
| `Passwort1234` | 2 | PW-4 |
| `SommerWinter2026` | 3 | PW-4 |
| `RestoreSafe2026` | 2 | PW-4 |
| `iloveyou iloveyou` | 3 | PW-4 |
| `Liebe Familie Schatz` | 5 | PW-4 |
| `739104628157` | 12 | PW-2 |
| `31.12.1980 24.12.2026` | 12 | PW-2 |
| `83016457290318465027` | 20 | accepted |
| `kT9vQ2mXw7Lp` | 12 | accepted |
| `correct horse battery staple` | 18 | accepted by the rules, although famous |
| `umpire deftly gravel oxidize salvage ripple` | 33 | accepted |
| `Mozartkugel77!` | 9 | accepted: a limit of the check (8) |
| `xk7Qw2Lp`, minimum 8 | 8 | accepted |

### 7.2 Others

- Each limit at, below and above its value; each row in both directions; each replaced character.
- Personal words: the user name in the password lowers the units; a name of 3 letters does nothing.
- Unlocking with `aaaaaaaaaaaa` works for keys that have it.
- After an enrollment with refused passwords, the log holds nothing about them.
- A fuzz target: no panic on any bytes, and the units never exceed the number of characters.
- The existing RestoreSafe tests of the enrollment that used passwords refused now (`long enough pw`, `a long password`, `äöüßäöüß`) got others, and the test of the limit of three tries went with the limit.

## 8. Measured with a prototype

2026-12-22, 20,000 random passwords per row:

| Password | Wrongly refused |
|---|---|
| 6 random words (EFF list, German list), with or without spaces | 0 |
| 4 random EFF words with spaces | 0 |
| 12 random letters, or letters and digits | 0 |
| 32 random hex digits | 0 |
| 8 random letters and digits (only with `password_min_length: 8`) | 1.4 % |

Of the 10,000 most common passwords with `!2026!` appended, 95 % of those with at least 12 characters are refused; with `2026` or `1234` appended, 97 %. The list comes from the same source, so this shows that the rules work, not how they do against other lists. One check takes less than 0.1 ms.

**Limits.** A rare word with a number passes (`Mozartkugel77!`), and so does a line from a song. The hint in the dialog matters more for these than the rules do.

## 9. Not included

| What | Why |
|---|---|
| Creating a passphrase in the program | Useful, but needs word lists in good quality and a dialog of its own. Password managers do it. |
| Warning at unlock that an existing password is weak | Possible later: the password is known at that moment. It must appear only in the window, never in the log. |
| A larger or German list | SecLists' common passwords are mostly English. Add one when a source with a clear licence is found. |

## 10. Decisions

Decided by the owner, 2026-12-22:

| # | Question | Decision |
|---|---|---|
| Q1 | Refuse, or warn and let the user go on? | **Refuse.** |
| Q2 | The same rules in mode 2, although the YubiKey protects too? | **Yes**, as for the length: once the YubiKey and its PIN are stolen, only the password is left. |
| Q3 | Drop the limit of three tries for a new password in RestoreSafe? | **Yes** (section 4). The limit stays for unlocking. |
