# V1.05 · Local projects

The bridge reads approved roots from local JSON, finds Git worktrees up to four levels deep and inspects at most 10,000 entries per root. The owner can include non-Git directories explicitly. Only an opaque project ID and a neutral or owner-approved label belong in the project list.

The implementation covers `services/bridge/internal/config`, `internal/projects`, `internal/provider/opencode` and the bridge command in `main.go`.

**Failure example.** The owner selects a project named Review. Another directory replaces it under the same name before OpenCode discovery. The old ID must fail before the bridge contacts OpenCode, even if the replacement also has the label Review.

## List projects locally

Save a private configuration file outside the checkout. Use a stable, unique machine ID for this bridge installation. Replace the example paths with existing directories.

```json
{
  "version": 1,
  "machineId": "laptop-01",
  "roots": [
    {
      "path": "/home/example/work",
      "projects": [
        { "path": "store/api", "label": "Store API" },
        { "path": "notes" }
      ]
    }
  ]
}
```

Run `go run . projects /absolute/path/to/projects.json` from `services/bridge`. The command emits a JSON array of `projectId` and `label` pairs. Running the bridge without arguments still uses the transport test input.

- Use canonical absolute parent directories. The bridge rejects the filesystem root and symlinks in root paths. The config must fit in 64 KiB. An empty `roots` array revokes every root.
- Automatic discovery starts at each root's children. It recognizes a `.git` directory or a worktree file starting with `gitdir: `. It never runs Git or follows a marker to another repository. It skips symlink entries, Git metadata, dependencies and build output. A scan over the entry limit fails in full.
- Each optional `projects` entry selects a relative directory, including a non-Git project or a deeper directory. In-root aliases resolve to one project. An escaping or broken mapping, skipped destination or conflicting label fails the listing.
- Use a printable label of up to 80 characters without path separators or surrounding whitespace. The default is `Project` followed by eight characters of the ID. Different projects may share a label.
- On Linux the ID incorporates the machine ID, canonical directory, device and inode. Content edits and bridge restarts preserve the ID. Renames and replacements with a different inode require reselection. Filesystems that reuse an inode at the same path can defeat that distinction. A project ID alone never grants access.

## OpenCode

`Catalog.Resolve` accepts a discovered ID. The bridge reloads the configuration and checks the selected directory before each session page and before returning the list. Revocation discards in-flight results. Removing a root leaves local processes untouched. Another approved root that independently covers the same directory still grants access.

This step covers read-only discovery on Linux. Session creation must recheck the binding at launch. The bridge does not send paths, machine configuration or provider responses through the project list.

## Verification on 30 December 2026

- Go 1.27.5 on Linux amd64. In `services/bridge`, `go test -race -count=1 ./...`, `go vet ./...`, `go build .` with a temporary output path and ten runs of the projects and OpenCode tests passed. Workspace tests, lint, type checks and build passed.
- Local CLI trace `V1.05-cli` returned three distinct IDs for a Git checkout, a linked worktree and an explicitly included non-Git directory. Two shared one approved label. Separate invocations produced identical output. Revocation returned an empty array. An explicit escape returned an error with no path or partial result. The CLI accepted 10,000 entries and rejected 10,001.
- `TestReplaceBeforeOpenCodeProbe` rejected the old ID before any HTTP request. `TestRevokeDuringPagination` removed the root after the first simulated HTTP page. The client discarded the page and made no second request.
- Dhyan confirmed that `pnpm test:opencode` passed both the configured and bridge-owned server cases with project authorization enabled.
