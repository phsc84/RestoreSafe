# kdfbench

`kdfbench` measures how long opening the keys takes on the PC it runs on: one Argon2id derivation with the parameters of [SPEC-kdf.md](../../docs/SPEC-kdf.md), called as RestoreSafe calls it. The measurements in section 6 of that spec were made with it. Run it again when the defaults are reconsidered, or to see what a new PC needs.

It is a development tool, not part of RestoreSafe: it imports nothing of the program (`internal/architecture`).

## Run

From the repository root, with other programs closed:

```powershell
go run ./tools/kdfbench                       # the old default, the default, and two others
go run ./tools/kdfbench -m 6144 -t 1 -p 4     # one configuration
```

| Flag | Meaning | Default |
|---|---|---|
| `-m` | Memory in MiB; measures only the configuration of `-m`, `-t` and `-p` | the built-in list |
| `-t` | Passes | 1 |
| `-p` | Lanes (threads) | 4 |
| `-runs` | Derivations per configuration | 3 |
| `-force` | Also run configurations that don't fit into the free memory | off |

It prints the median, the shortest and the longest time of each configuration, and the free memory before it. The median counts.

A configuration that doesn't leave 1 GiB of the free memory is skipped. With `-force` it runs anyway: Windows then moves memory of other programs into the page file, which takes longer, and ends `kdfbench` when it can't provide the memory at all (SPEC-kdf 4.4). Save your work first.
