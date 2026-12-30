# V1.06 · Local OpenCode observation

The bridge watches an approved project on one OpenCode instance. It subscribes before reading active runs, pending forms and permission requests. The local consumer receives opaque IDs and state changes. Observation cannot answer a request or launch a run.

The adapter and its tests live in `services/bridge/internal/provider/opencode`. The bridge shares its retry timing with `internal/protocol`. The root `package.json` exposes the disposable server check.

**Failure example.** A form opens while the first snapshot is loading. A disconnect then hides its reply. Opening the form twice or keeping it actionable after the gap would mislead the owner. The bridge must reconcile the new snapshot, preserve a still-pending request once and withdraw a request that disappeared.

## Watch an approved project

From `services/bridge`, use [the local projects configuration](projects.md) and an existing OpenCode 2.x server on IPv4 loopback. Supply its password through `OPENCODE_PASSWORD` if required. Use a distinct, stable instance ID for each server or account. Replace the example project ID and port.

```sh
go run . projects /absolute/path/to/projects.json
go run . observe /absolute/path/to/projects.json prj_example local-work 4096
```

The command prints one JSON change per line. Ctrl+C detaches the observer and leaves the provider running. The adapter makes only GET requests. No observation leaves the machine through the transport proof.

- The adapter waits for `server.connected` on `/api/event` before enumerating approved root sessions. It reads `/api/session/active` and each session's pending forms and permissions. It checks the local project binding before each page and request and before releasing a snapshot.
- Treat `ObservationStale` as a gap. Preserve the last known state until `ObservationCurrent` confirms a fresh snapshot. A child session finishing cannot finish a parent. Losing activity without a terminal outcome yields `unknown`.
- `SessionDiscovered` and `SessionUnavailable` describe membership. `AgentStarted`, `RunFinished` and `RunStateChanged` describe execution. Run IDs use the session's busy timestamp when available. `QuestionOpened` and `PermissionOpened` identify pending requests. `RequestResolved` means a request is no longer pending. It does not establish how the user answered.
- IDs are scoped by project and provider instance. Only state changes advance a session revision. Sequence numbers order local output within this observation. They are independent of provider sequence numbers and restart with the observer.

## Recovery and limits

The bridge keeps one pending refresh signal. A change during a snapshot invalidates that read. It retries up to eight reads before resubscribing. Logs never enter the output. The bridge also checks state every 15 seconds. It can miss transient states that open and close between reads. This is a current-state feed with no durable history.

A broken connection, a skipped sequence for the same session, a frame over 1 MiB or 45 seconds of silence forces a fresh subscription. The initial handshake has a 10-second deadline. The observer permits four attempts total with the [foreground jitter limits](connection.md). Authentication errors stop immediately. A new subscription starts with fresh provider sequence tracking. The last reconciled state survives a reconnect in memory.

## Verification on 30 December 2026

- Dhyan ran `pnpm test:opencode` with OpenCode 2.3.2 on Linux amd64. Both `TestOpenCodeObservation/configured` and `TestOpenCodeObservation/bridge-owned` saw two sessions, one form opening, one gap and two current snapshots. The fixture posted a form on a disposable session, dropped only the stream and found the same request after reconnect. Both discovery tests also passed. The sandbox blocked loopback startup.
- `TestObservationGap` injected a form during the first snapshot, repeated sequence 102, skipped 103 and delivered 104. The observer went stale, reconnected once and resolved the form once. `TestBurstAndChildCompletion` checked 4,096 log updates, a child completion and 512 repeated form notifications. Active runs and permissions used [synthetic fixtures](../services/bridge/internal/provider/opencode/testdata). No model ran.
- With Go 1.27.5, the bridge passed `go test -race -count=1 ./...`, `go vet ./...`, a build and 25 runs of the adapter tests. Workspace tests, lint, type checks and build passed.
