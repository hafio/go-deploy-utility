# Plan W: one atomic write (`atomicfile`)

Approved by the owner 2026-12-10, with the answers below. Drafted the same day for road piece 5
of [2026-12-06-plan-t-clients.md](2026-12-06-plan-t-clients.md) ("Road to the breaking tag").
It adds one package and changes no tool and no tag.

Checked against the decisions (docs/todo.md item 7, "gdu 7"; surface review questions S11 and
Q5, both answered 2026-11-17; review item 9), the tools' write sites (A, branch
`adopt/go-deploy-utility`: `cmd/solmq-conn-util/main.go` `emit`, `internal/runner/runner.go`
`WriteFile` and `PodmanRemove`, `internal/examples/examples.go` `Write`,
`internal/libs/libs.go` `writeAtomic`; B, `main`: `internal/cli/helpers.go` `emitOrWrite`,
`internal/container/manager.go` `writeArtifact`, `internal/container/limits.go`,
`internal/k8s/deploy.go`), read 2026-12-10, and M itself, which writes no file today.

## Decided before this plan

- 2026-11-14 (gdu 7): one new small package holds the helper, and docs/developer.md names it
  as the module's one file-writing helper. The sequence: a temporary file in the target
  directory, the mode set, the write, a sync, the rename.
- 2026-11-17 (S11): a `generate` output takes its mode from the umask, like a shell redirect
  (0666 less the umask), for every output, secrets included. A path that is a symbolic link
  is refused. The "overwrite?" question stays in each tool. The temporary file is opened with
  0666 so the kernel applies the umask.
- 2026-11-17 (Q5): an installed unit is written 0600 through the same helper, its directory
  0755.

## Owner's answers (2026-12-10)

- **A. The package's name:** `atomicfile`.
- **B. Windows, where a rename fails while another program has the target open:** fail at
  once. No retry and no write in place. The error says to close the program that has the file
  open and to run again. The previous file stays whole.
- **C. A's jar download:** covered. The helper has a reader form, and A's download moves to it
  at adoption with its size cap and checksum inside the reader it hands over.

## Found in the tools (corrects the record)

docs/todo.md item 7 says the helper "lifts solace-util's sequence". B's temp-and-rename is on
its `--out` writer only (`emitOrWrite`), and it has no sync. B's unit install
(`writeArtifact`) is a plain `os.WriteFile`, as A's is. So both tools' unit installs change.
A's jar download is the one other temp-and-rename, also without a sync. No site in either tool
has Windows-specific code, and only B's `--out` writer refuses a symbolic link.

## W files and names

New package `atomicfile` at the module root, standard library only, imported by no other
package of M.

| Name | Signature | Use |
| --- | --- | --- |
| `Output` | `(path string, content []byte) error` | a `generate` output: mode by umask (S11) |
| `Install` | `(path string, content []byte, mode os.FileMode) error` | an installed file: exact mode (Q5) |
| `InstallFrom` | `(path string, r io.Reader, mode os.FileMode) error` | `Install` for content that is read (point C) |
| `Check` | `(path string) (exists bool, err error)` | what a write would refuse, before a tool asks its question |

Files: `atomicfile/atomicfile.go` (the package doc, the four functions and the one write
sequence), `atomicfile/atomicfile_test.go`, and `atomicfile/unix_test.go` behind
`//go:build unix` for the umask, FIFO and symbolic-link rows.

## Settled at drafting (build notes, no owner decision)

1. **One sequence, three entries.** `Output`, `Install` and `InstallFrom` run the same steps:
   the refusals of point 2; for an install, `MkdirAll` of the directory; a temporary file
   created beside the target; for an install, the mode set on it before the first byte; the
   content copied; `Sync`; `Close`; `Rename` over the target. Any failure closes and removes
   the temporary file and returns an error that names the step and the path. The target is
   never opened for writing, so the previous file is whole until the rename.
2. **What is refused before anything is created.** An empty path. A target that exists and is
   a symbolic link (also a dangling one), a directory, or anything else that is not a regular
   file. An install mode with a bit outside the permission bits (setuid, setgid, sticky, a
   type bit), or without owner read and write (0600): both tools pass 0600 or 0644. Only the
   last element of the path is checked; a directory on the way may be a link.
3. **`Check(path)`** runs the target refusals of point 2 alone and reports whether a regular
   file is there. B refuses a link before it asks "overwrite?", and A skips an existing
   example or jar; both need the fact and the refusal before the write, and one rule in M
   keeps them from drifting. A target that does not exist is `(false, nil)`.
4. **The mode.**
   - `Output`: the temporary file is created with 0666, so the kernel applies the umask, and
     no chmod follows. The file is a new one, so an existing file's mode does not carry over.
   - `Install`: the temporary file is created with 0600 and then set to the exact mode with
     `Chmod` on the open file, before the first byte, whatever the umask is.
   - On Windows the permission bits only say whether the file is read-only; both entries
     leave it writable.
5. **The directory.** `Output` creates none: a missing directory is an error, as in both
   tools today. `Install` and `InstallFrom` create missing directories with 0755 (less the
   umask), as every install site in both tools does (Q5).
6. **The temporary file** is `.atomicfile-<16 hex digits>.tmp` in the target's directory, the
   digits from `crypto/rand`, created with `O_EXCL` so a file or link planted under that name
   is never opened; a name that exists is tried again with new digits, a few times. The
   leading dot and the `.tmp` ending keep it out of every directory reader the tools write
   for (`*.container`, `*.conf`, `*.yaml`). The same directory is what makes the rename
   atomic.
7. **A link planted after the check** is replaced by the rename, not written through: the
   check refuses the link an operator can see, and the rename closes the window between the
   check and the write.
8. **Windows (point B).** One rename, no retry. When it fails on Windows the error adds: the
   file may be open in another program; close it and run again. The test of the operating
   system is `runtime.GOOS` behind the package's seam, so no file of the package is built
   for one system only and the local gates compile all of it.
9. **No sync of the directory.** The decided sequence syncs the file. After a power loss the
   directory may still name the old file, which is whole; it never names half a file.
10. **Seams, no globals.** The file operations (lstat, mkdir, create, rename, remove, the
    random source, the operating system's name) sit in one unexported struct that the
    exported functions fill with the real ones. Tests fill it with one failing step each, as
    `rootless.Host` and the client core's clock do.
11. **Errors** start with `atomicfile:`, name the path (an operator's own argument, never a
    secret) and the step, wrap the cause, and say what to do where there is something to do
    (a link: name the real file; a directory missing under `Output`: create it). No content
    is ever in an error.
12. **What a rename costs, stated in the package doc.** The new file belongs to whoever ran
    the tool; the old file's owner, mode, hard links and extended attributes do not carry
    over. Replacing a file needs write permission on the directory, not on the file.
13. **Least privilege.** The package raises nothing: no chown, no sudo, no mode wider than
    asked. `Install` narrows a mode a careless umask would have left wide, and `Output`
    never widens past the umask.

## W tests

All new, in package `atomicfile`:

- `Output`: a new file with the content; a replaced file is whole and is a new file (the old
  mode does not carry over); the mode under umask 022, 077 and 002 (unix); a missing
  directory is an error and creates nothing.
- `Install`: the exact mode under umask 077 and under 000 (unix); the mode is set before the
  first byte (the seam records the order); missing directories are created; an existing 0644
  file becomes 0600; each refused mode creates nothing.
- `InstallFrom`: a reader that fails half way, and one that fails at its end (A's checksum),
  leave the previous file whole and no temporary file.
- The refusals, through each entry and through `Check`: an empty path; a symbolic link whose
  destination stays untouched; a dangling link; a directory; a FIFO (unix). `Check` on a
  regular file, and on nothing.
- The sequence: `Sync` before `Rename`; the temporary file's name and directory; a name that
  exists is tried again; a random source that fails.
- Each failing step (mkdir, create, chmod, write, sync, close, rename) returns an error that
  names the step, leaves the previous file whole and removes the temporary file.
- A link planted between the check and the rename is replaced, and its destination is
  untouched (unix).
- The Windows hint is in a rename error when the seam says `windows`, and absent otherwise.
- Two writes to one path at once leave one of the two contents, whole.

The umask rows set the process umask and restore it, so that file runs no test in parallel.
Symbolic-link rows skip where the system refuses to create a link.

## W docs, in the same step

- README.md: an `atomicfile` row.
- docs/developer.md: a build-order row; the package in the layout; one sentence under "Rules
  for shared code" that `atomicfile` is the module's one file-writing helper and that
  renderers still write no file; the import line (standard library only).
- docs/test.md: a row for every test, and the counts.
- docs/smoke.md: a section, not yet run: a unit installed into the real quadlet directory
  (mode 0600, the generator reads it, the SELinux label of a renamed file); `generate -o`
  under umask 022 and 077; a target open in an editor on Windows (the error and its hint, the
  previous file whole); `-o` to a link.
- docs/todo.md item 7: the name, the Windows ruling, and the correction above.

## W effect on the tools (for the adoption plan; nothing changes now)

- A `emit` -> `Output`: the mode goes from 0600 to the umask's (accepted 2026-11-17), a link
  is refused, and `-o /dev/stdout` with it (it is a link; leaving `-o` out prints).
- A `runner.WriteFile` -> `Install(path, unit, 0o600)`: the unit goes from 0644 to 0600 (Q5).
- A `examples.Write` -> `Check` and `Output`; the skip and `--force` stay in A.
- A `libs.writeAtomic` -> `InstallFrom(dst, reader, 0o644)`, the cap and the checksum inside
  the reader; A's own sequence goes.
- B `emitOrWrite` -> `Check`, its question, then `Output`: the mode goes from 0600 to the
  umask's.
- B `writeArtifact` -> `Install(path, body, 0o600)` for the unit and the sysctl drop-in.
- B `DeployBroker`'s `keepYAML` write has no caller that sets it; the adoption plan decides
  whether it goes.
- In both: someone who may write an existing output file but not its directory can no longer
  overwrite it, and the new file belongs to whoever ran the tool. B's `--out` already works
  this way.

## W not in this step

Removing a file (both tools' unit removal stays a plain remove), the "overwrite?" question,
`-` as a name for stdout, a retry on Windows, a sync of the directory, and any change to A
or B.

## W verification

`./scripts/dev.sh all scan`, `DEV_RACE=1 ./scripts/dev.sh test` and `./scripts/dev.sh cov`
against the 99.9% floor. The local gates run on Linux; the tag pipeline runs every gate on a
Windows runner as well, which is the first run of the Windows rows.

## W as built (2026-12-10)

- The gates passed on the first run: build, vet, test, the race test and scan, with every
  statement of the package covered (99.9% in total).
- 31 tests: 22 in `atomicfile_test.go` and 9 in `unix_test.go`.
- A missing directory under `Output` is recognised when the temporary file cannot be created
  there, since the check of the target itself finds only that nothing is at the path.
- A read that fails in `InstallFrom` and a write that fails are reported as the same step,
  "write the temporary file"; the reader's own error is wrapped either way.
- An empty path is refused before the mode and the reader are looked at.
- The test of two writers at once skips on Windows, where one writer's rename may fail while
  the other holds the file; that is point B's behaviour, not a fault.
- Not run on Windows yet: nothing here was. `Chmod` on the open temporary file is the call
  to watch in the tag pipeline's Windows run.

