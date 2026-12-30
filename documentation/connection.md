# V1.03 bridge connection lifecycle

V1.03 covers `packages/event-schema`, `apps/api` and `services/bridge`. At V1.02 a socket with a valid credential could submit an event immediately. Two sockets could both submit events for the same machine, and a delayed frame from the first could still change the projection.

Require a compatible handshake before accepting events. The newest successful handshake wins. Keep a generation separate from event identity so a replay survives a reconnect. Send heartbeats every 15 seconds and expire a connection after three misses. Limit a foreground delivery to four attempts and stop on permanent errors.

## Running the check

Run `pnpm test` and `pnpm test:transport` at the repository root. The [loopback check](transport.md) still expects two accepted deliveries, one event and one run update. It now requires a fresh handshake after the first connection closes. A separate probe checks the heartbeat echo, invalid credentials, payload conflicts and rejected frames.

## Wire behavior

Use a fresh authenticated socket to `/v1/ws/bridge` for each attempt. The [shared control fixtures](../packages/event-schema/fixtures/v1/connection.json) show the JSON fields. The receiver limits frames to 8 KiB and binds this test credential to one synthetic machine.

1. Send `Hello` with the bound machine ID and supported major versions within three seconds. The API selects version 1 if offered. An incompatible or malformed handshake leaves the current connection intact.
2. Read `Ready`. It contains the selected version, an opaque generation and `heartbeatMs` set to 15000. Only a valid handshake can replace the current connection. A delayed close on the old socket cannot close the replacement.
3. Wrap the unchanged [start event](../packages/event-schema/fixtures/v1/started.json) in `{"type":"Event","version":1,"generation":"g_1","event":…}`. Use the actual generation from `Ready`. Only the inner event participates in duplicate detection. Check the generation and version on the acknowledgement as well as the event ID, stream and sequence.
4. While waiting for an acknowledgement, Go sends a numbered `Heartbeat` every 15 seconds. The server echoes it. Replayed heartbeat numbers, old generations and expired connections cannot extend the deadline. At 45 seconds without a fresh heartbeat, the connection expires. This leaves the run state unchanged. Even with healthy heartbeats the foreground client waits at most 60 seconds for an acknowledgement per attempt.

## Failure handling

| Condition | Response |
| --- | --- |
| Missing or invalid credential | HTTP 401 before upgrade. Stop. |
| Lost acknowledgement in the test | Close 4001. Reconnect and replay the original event. |
| No compatible version | Close 4002. Stop. |
| Superseded socket, wrong generation or stale heartbeat | Close 4003. Stop. |
| Missing or invalid handshake or frame | Close 4004. Stop. |
| Handshake or heartbeat expires | Close 4005. Retry within the remaining budget. |
| Invalid event, identity conflict or mismatched acknowledgement | Reject the delivery and stop. |

The bridge allows one initial attempt and up to three retries for transient connection failures. Each wait uses a random delay in the upper half of a 250 ms, 500 ms or 1 s window, respectively. The integration runner imposes its own 15-second child timeout to catch hangs. The fake-clock tests cover the longer expiry periods.

This is a foreground proof for one machine, one stream and one event. It exits after acknowledgement or failure. Closing the connection does not stop a run. Process restarts forget connection generations and event state. The proof has no durable queue, provider sessions or remote commands.

## Verification on 30 December 2026

- `pnpm test` passed all 22 Bun tests and the Go suite. `pnpm lint`, `pnpm check-types` and `pnpm build` passed.
- In `services/bridge`, `go vet ./...` and `go test -race -count=1 ./...` passed. `go test -count=25 ./internal/transport` passed with an in-memory WebSocket upgrade and simulated time. The tests cover authentication failure, incompatible negotiation, stale replies, jitter limits and the acknowledgement deadline.
- A temporary integration check ran the Go WebSocket client over an in-memory pipe and forwarded frames to the Elysia handler with a simulated socket. Three runs returned two deliveries, one recorded event and one state update for `evt_1`.
- Dhyan ran `pnpm test:transport` on Linux loopback and reported `{"eventId":"evt_1","deliveries":2,"events":1,"updates":1}`. The runner printed this result after reconnecting with a fresh handshake, acknowledging the replay and checking the heartbeat echo, credential rejection, conflicts and invalid events. The sandbox still denies loopback binds, so the live evidence comes from Dhyan's terminal.
