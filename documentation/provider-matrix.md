# V1.04 · OpenCode discovery

The Go probe in `services/bridge/internal/provider/opencode` reads the running server's version and lists existing sessions for one project. The root `package.json` exposes the disposable integration test. Run the configured server case first, then the bridge-owned case. Keep personal sessions, provider accounts and model calls out of both cases.

**Failure example.** A list keyed by title collapses two conversations named `Review` into one. The test must retrieve two distinct native IDs through pagination, exclude a third conversation from a different project and find the same two IDs after restart.

## Verification on 30 December 2026

Dhyan ran `pnpm test:opencode` on Linux amd64. Both disposable servers reported OpenCode 2.3.2 through authenticated loopback HTTP. The discovery test created three empty sessions on each server before discovery. Two shared the title `Review` under Store API. The third belonged to Admin web. Each row required two matching IDs, zero cross-project results and unchanged IDs after a server restart with the same profile.

| Test trace | Server owner | Session origin | Observed receipt | Sanitized fixtures |
| --- | --- | --- | --- | --- |
| `TestOpenCodeDiscovery/configured` | External test harness | Pre-existing test sessions | Passed. Two sessions in three pages before and after restart. One excluded. The same server answered after the observer disconnected. | [Info and pages](../services/bridge/internal/provider/opencode/testdata) |
| `TestOpenCodeDiscovery/bridge-owned` | Bridge test process | Pre-existing test sessions | Passed. Two sessions in three pages before and after restart. One excluded. The bridge stopped its own child. | [Info and pages](../services/bridge/internal/provider/opencode/testdata) |

The discovery fixtures reproduce the response shape with synthetic IDs, paths, cursors and PID. The third page is empty. The [wrong-project fixture](../services/bridge/internal/provider/opencode/testdata/other.json) simulates a broken directory filter. The client rejects the entire result, including earlier pages.

| Capability | Configured | Bridge-owned |
| --- | --- | --- |
| Detect 2.x and list existing root sessions | Verified | Verified |
| [Observe a pending form across a stream gap](observation.md) | Verified | Verified |
| Observe an active model run or permission request | Fixture only | Fixture only |
| Answer a form or decide a permission | Unverified | Unverified |
| Follow up, interrupt or resume | Unverified | Unverified |
| Create a managed session from OpenConnect | Unverified | Unverified |

Empty fixture creation exercises only test setup. The probe offers no live controls. Neither a personal server nor a running model was part of this test.

## Usage and limits

- `pnpm test` runs offline tests. `pnpm test:opencode` requires the local `opencode` binary and permission to bind loopback. It uses separate temporary profiles, ephemeral ports and private passwords. It checks authentication and the child PID before creating fixtures. Only the test harness issues POST requests.
- `NewClient(port, password)` connects to IPv4 loopback. `Probe(ctx)` checks JSON from `/api/info`. A missing route or non-JSON page allows a legacy `/global/health` check. A 401 or 403 stops immediately. The 1.x check has fixture coverage only. Listing requires 2.x.
- As of [V1.05](projects.md), `Discover(ctx, catalog, projectID)` requires an approved project ID. The bridge resolves and rechecks its local directory. The probe lists unarchived root sessions via `GET /api/session` with a page size of one to exercise pagination. A malformed page, duplicate ID, repeated cursor, project mismatch, 256-page limit with more data or 15-second deadline fails the listing. `Close()` releases idle HTTP connections.
- Local checks passed with Go 1.27.5. Run `go test -race -count=1 ./...` and `go vet ./...` from `services/bridge`. Workspace tests, lint, type checks and build passed. The sandbox returned `EPERM` on listen, so the live results above come from Dhyan's terminal.
