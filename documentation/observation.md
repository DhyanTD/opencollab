# V1.06 · Local OpenCode observation

The bridge watches an approved project on one OpenCode instance. It subscribes before reading active runs, pending forms and permission requests. The local consumer receives opaque IDs and state changes. Observation cannot answer a request or launch a run.

The adapter and its tests live in `services/bridge/internal/provider/opencode`. The bridge shares its retry timing with `internal/protocol`. The root `package.json` exposes the disposable server check.

**Failure example.** A form opens while the first snapshot is loading. A disconnect then hides its reply. Opening the form twice or keeping it actionable after the gap would mislead the owner. The bridge must reconcile the new snapshot, preserve a still-pending request once and withdraw a request that disappeared.
