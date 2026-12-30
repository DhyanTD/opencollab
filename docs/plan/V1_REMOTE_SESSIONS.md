# V1 · Remote sessions

[Implementation guide](IMPLEMENTATION_PLAN.md) · [V2 collaboration](V2_COLLABORATION.md)

**Release test.** An owner leaves three real OpenCode sessions running on one laptop. From a phone on mobile data, they answer A, leave B alone and give completed C a follow-up. Losing connectivity after submission must never send the answer twice. Test creation, permission decisions, interruption and resume separately before calling V1 complete.

## First working connection

Use `services/bridge/main.go` as the foreground entry point. Keep the initial receiver under `apps/api` so subsequent tasks extend the same service. Limit this experiment to loopback and synthetic fixtures.

1. **V1.01** verifies the environment. Capture versions, resolve the pnpm pin and restore the existing web dependencies with a frozen install. If it fails, record the exact mismatch before reconciling the lockfile. Check the stale docs importer and align the Node engine with the web package. Keep the declared Go version. Pin a Bun version after verifying Elysia and Drizzle compatibility. No system installation is implied by the plan.
2. **V1.02** adds the smallest cross-language test. Put valid and malformed JSON in `packages/event-schema/fixtures/v1/`. Give Go and TypeScript the same expected results. Use an ephemeral loopback port. Have the receiver validate a test machine credential and schema before applying an event to an in-memory projection.
3. Force a close between application and acknowledgement. Reconnect with the same event ID, stream and sequence. Assert two deliveries, one event, one state update and a matching acknowledgement. Send a changed body with the same ID and a different ID with the same sequence. Both must report conflict. An invalid credential, missing session or unsupported version must leave counts unchanged.
4. Reproduce with one proposed root script, `pnpm test:transport`. It should start both processes, bound the wait, collect only IDs and counts and clean up on failure. A process restart clears this proof's memory. V1.09 repeats it across an API restart with durable database state.

Proposed positive fixture for the test machine and a pre-bound synthetic project and session.

```json
{
  "version": 1,
  "type": "AgentStarted",
  "eventId": "evt_1",
  "machineId": "m_1",
  "projectId": "store",
  "sessionId": "A",
  "runId": "run_7",
  "streamId": "A_1",
  "sequence": 1,
  "occurredAt": "2026-12-30T10:00:00Z",
  "payload": { "state": "running" }
}
```

```json
{"version":1,"type":"Ack","eventId":"evt_1","streamId":"A_1","through":1}
```

## Runtime layout

```mermaid
flowchart TD
    Provider["OpenCode instance"] <--> Adapter["Go adapter"]
    Roots["Approved roots and local policy"] --> Adapter
    Adapter <--> Journal["Local journal and filtered event queue"]
    Journal <-->|"WSS"| API["Elysia routes and live connections"]
    API <-->|"Commit then acknowledge"| Store[("PostgreSQL")]
    API <--> UI["Next.js inbox and session detail"]
    Store --> Notify["Notification worker"]
    Notify --> UI
```

| Proposed path | Responsibility |
| --- | --- |
| `services/bridge/internal/config` and `projects` | Validate local configuration, canonical roots and project bindings. Store credentials outside the repository. |
| `services/bridge/internal/provider/opencode` | Discover, snapshot, subscribe, report capabilities and execute typed actions with cancellation. |
| `services/bridge/internal/transport` and `journal` | One socket writer, heartbeat, bounded spool, reconnection and crash recovery. Use a local transactional store for command receipts. |
| `apps/api/src/auth`, `machines`, `sessions` and `commands` | Google login, enrollment, connection routing, authorization, event ingestion and command status. |
| `apps/api/src/db/schema` and `workers` | Drizzle definitions, durable inbox, push attempts, retention and cleanup. |
| `apps/web/app/` | Home inbox, `pair/`, `projects/[projectId]/`, `sessions/[sessionId]/` and settings. Reuse `packages/ui` for common controls. |

### Discovery and capability evidence

The owner registers parent directories locally. Start with bounded scans for Git worktrees and an explicit local mapping for projects without Git. Skip dependency trees and directories outside the root. Resolve symlinks, collapse aliases and fail closed on ambiguity. Recheck directory identity immediately before launch. An opaque project ID travels over the network. Send only an approved display label. Removing a root stops discovery and remote actions for that scope and leaves the local agent running.

Follow the [OpenCode bridge experiment](PROVIDER_BRIDGE.md#opencode) and check the [OpenCode API reference](https://opencode.ai/docs/build/api) against the running server. The Go bridge uses local HTTP calls and server-sent events. Its WebSocket to Elysia carries the normalized OpenConnect protocol. Record the endpoint type, version, operating system, session origin, server ownership, test date, sanitized fixture and observed receipt for each capability. Never infer a pending question from punctuation in a chat message.

Test the configured server first. Reconnecting must preserve pending requests, working directories and permission rules. Verify that closing the dashboard or detaching the bridge leaves external work running. A session created through the bridge on a user-owned server gives the bridge no authority to shut that server down.

| Capability | Required observation | If the probe fails |
| --- | --- | --- |
| Discover and subscribe | Two existing sessions with the same title and project remain distinct across restart. | Show unavailable or ambiguous. Never guess from process order. |
| Read and answer | A pending form has a stable request ID, allowed response shape and final resolution. | Show read-only context. A normal prompt cannot stand in for an answer. |
| Follow up | A new run starts in the same conversation with the old result intact. | Keep draft and explain provider limit. |
| Permission | One exact operation supports a single approval or a denial. | Require local decision. Never translate to a persistent grant. |
| Interrupt and resume | Provider confirms termination of the targeted run and continuation of its context. | Show unsupported. Do not start a new conversation or replay the last prompt. |
| Create | The provider returns a new session identity under the selected root. | Reconcile uncertain creation before allowing another attempt. |

Run the matrix separately for attached and managed sessions. For unsupported attachment, let the user explicitly start a managed session and keep the original visible. Probe all actions early. A missing required action is an open release gap until verified on a supported path or explicitly removed from scope.

## Storage and ownership

These are logical records for Dhyan's migration review. All tenant-owned references must remain in the same workspace. Use database constraints for invariants that concurrent requests could violate.

| Records | Identity and invariant |
| --- | --- |
| Users, identities, workspaces, memberships | Unique verified issuer and subject per installation. Create one personal workspace and owner membership atomically. |
| Pairings, machines, connections | One-time expiring challenge, owner, credential verifier, revoked time, active generation. Serialize pairing per owner and allow only one non-revoked machine in V1. |
| Projects, provider instances | Machine plus opaque local reference is unique. Keep discovery status, sanitized label, capability revision and retention policy. |
| Sessions, runs, requests | Bind machine, instance and native session ID to one session and verified project. Each run belongs to a session. Each request belongs to a run and captures a kind, scope, revision and resolution. |
| Events, session projections, cursors | Unique event ID and unique stream plus sequence. Store occurrence and receipt time, current state revision, last contiguous sequence and a committed feed position. |
| Content, deletion markers | Removable filtered bodies keyed by source item and revision. Retain content-free suppression markers across replay and snapshot refresh. |
| Commands, receipts | Unique actor and command ID within workspace. Bind operation, target, body fingerprint, deadline and result. One active reservation per request. Keep evidence separate from deletable text. |
| Inbox, push subscriptions, outbox, audit | One logical alert per recipient and trigger. Separate delivery attempts by device. Record actor, target and outcome without conversation text. |

Pairing starts in the authenticated browser. Display a short-lived challenge, bind it to a pending local bridge and confirm the correct installation and account locally. Complete only after both sides agree. Issue a revocable device credential to the bridge. Do not put a Google token on the bridge. Reject a second machine even when the first is asleep. Replacement requires explicit revocation. A new machine never inherits the old one's pending commands.

## HTTP and WebSocket contracts

All HTTP routes below use `/v1`. Use a browser session cookie with appropriate secure, HTTP-only and same-site settings. Validate origin and CSRF protection on mutations. Verify Google issuer, audience, expiry, state and nonce with a maintained library. Limit sign-in scopes to identity. Authorize the workspace and resource before exposing details.

| Route or channel | Caller and result |
| --- | --- |
| `GET /auth/google/start`, `GET /auth/google/callback`, `POST /auth/logout` | Browser sign-in and sign-out. Invalidate live subscriptions and clear private client state on logout. |
| `POST /pairings`, `POST /pairings/{id}/claim`, `POST /pairings/{id}/confirm` | Owner starts, bridge claims after local approval, owner confirms. Only the claiming bridge may redeem the resulting credential once through `POST /pairings/{id}/redeem`. |
| `GET /machines`, `GET /projects`, `POST /machines/{id}/revoke` | Owner status and discovery. Revoke the credential, fence old connections and disable outstanding actions. |
| `GET /sessions`, `GET /sessions/{id}`, `GET /sessions/{id}/events?after=…` | Filter by project and state. Return stable page cursors, snapshot revision, capabilities, pending requests and authorized history. |
| `POST /projects/{id}/sessions` | Submit `CreateSession` with command ID and selected provider instance. Return a command reference until the bridge confirms the new session. |
| `POST /sessions/{id}/commands`, `GET /commands/{id}` | Submit a typed action or resolve a timeout. The read route has no side effects. |
| `PATCH /projects/{id}/retention`, `DELETE /sessions/{id}/history` | Owner changes future and existing expiry policy or removes saved content through the current boundary. Return cleanup status. |
| `GET /inbox`, `POST /push/subscriptions`, `DELETE /push/subscriptions/{id}` | Inbox and per-device push preferences. Recheck authorization on every deep link. |
| `/ws/bridge` and `/ws/client` under `/v1` | Separate machine and browser authentication. Negotiate version and connection generation. Subscribe only to authorized cursors and scope. |

Use `202` for a newly recorded command, `200` for an identical retry with its status, `409` for a changed payload, stale request or conflicting reservation, `422` for unsupported shapes and `503` for an unavailable live bridge. Unauthenticated requests fail with `401`. Hide resources outside the caller's scope. Rate-limit repeated attempts and bound frame size before parsing.

### Delivery evidence

Persist each transition with an actor, timestamp and evidence source. Start at `recorded` after the API reserves the command. Report `delivered` after the bridge journals it, and `accepted` only after provider confirmation. Before submission, a proven denial or expiry can close the command as `rejected` or `expired`. A possible submission without evidence is `unknown`. Never treat a disconnected laptop as proof of failure. Reject new live commands while offline and preserve the draft for review.

### Ordering and reconnect

Use `Hello`, `Ready`, `Heartbeat`, `Ack`, `ReplayRequested` and `Snapshot` as control frames. Use `SessionDiscovered`, `AgentStarted`, `QuestionOpened`, `PermissionOpened`, `RequestResolved`, `RunFinished` and `ContentRemoved` for durable changes. Validate declared machine and project against the authenticated connection.

- Serialize writes per session. Commit the event, projection, cursor and any alert together. Acknowledge only the highest contiguous sequence. Reject a superseded connection even if it later recovers.
- If 104 arrives after 102, ask for 103. Buffer within limits. If replay has expired, establish a fresh snapshot and stream baseline, mark the gap and reject late updates from the old stream.
- Give the browser a feed cursor consistent with its snapshot. Replay intervening commits before live delivery. Keep the browser cursor separate from provider stream sequences. Preserve order across transactions by serializing feed position allocation within the workspace.
- Start with a 15-second heartbeat and mark stale after three missed intervals. Test with a fake clock. Retry with jitter and a ceiling. Cap queues by bytes, reserve capacity for decisions and collapse noisy deltas first. If state cannot be preserved, require resync before control.
- Keep connectivity separate from run states `idle`, `running`, `waiting_input`, `waiting_approval`, `completed`, `failed`, `stopped` and `unknown`. Only state changes advance the command revision. A log chunk must not invalidate a pending reply.

### Remote actions and lost receipts

```mermaid
sequenceDiagram
    participant U as Phone
    participant A as API
    participant B as Bridge
    participant O as OpenCode
    O-->>B: Pending question in A
    B-->>A: QuestionOpened with run and request
    A-->>U: Inbox event and private alert
    U->>A: AnswerQuestion with stable command ID
    A->>B: Reserved decision and current generation
    B->>B: Verify live request and record intent
    B->>O: Answer that request
    alt Receipt delivered
        O-->>B: Resolution and run update
        B-->>A: Accepted and fresh state
    else Bridge disconnects
        U->>A: Read command status
        A-->>U: Outcome unknown
        B->>O: Reconcile after reconnect
        B-->>A: Evidence or still unknown
    end
```

Example command for a question opened at revision 104. The API supplies actor, machine and connection generation. The expiry is bounded by server policy.

```json
{
  "version": 1,
  "commandId": "cmd_812",
  "type": "AnswerQuestion",
  "sessionId": "A",
  "runId": "run_7",
  "requestId": "req_17",
  "expectedStreamId": "A_1",
  "expectedStateRevision": 104,
  "expiresAt": "2026-12-30T10:02:00Z",
  "payload": {"text": "Include the final day and add a boundary test."}
}
```

| Command | Preconditions and success evidence |
| --- | --- |
| `AnswerQuestion` | Live matching question and valid form answers. Resolution refers to the same request. |
| `SendPrompt` | Session ready for a new instruction. Reserve the prior revision once and link the new run to the same session. |
| `DecidePermission` | Show exact operation and scope. Accept only `allow_once` or `deny` for that request. If scope is hidden, changed or locally forbidden, require local review. |
| `InterruptRun` | Active matching run. Show pending until the provider confirms stop. A completion that wins the race stays completed. |
| `ResumeRun` | Confirmed provider support and a resumable target. Record whether it continues the run or creates a linked successor. Preserve prior evidence. |
| `CreateSession` | Live authorized project and provider. Deduplicate before creating. Keep initial prompting separate until an identity is confirmed. |

Journal the intent before provider submission and persist the receipt before acknowledging upstream. An identical retry returns the existing result. Never release an uncertain reservation solely because a timer elapsed. If the provider shows a local answer but cannot identify who sent it, resolve the question and leave command attribution unknown. Fail closed when the journal is unavailable.

## Phone, storage and operations

Put pending questions, permissions and failures first. Keep machine, project, session and current action above the keyboard. Bind drafts to the session, request and revision. Preserve scroll position, provide a latest-event shortcut and announce state changes accessibly. Use a desktop split view with the same permissions. Keep text drafts in memory by default and clear them on access loss.

Notify once per actionable request. Use generic lock-screen text and opaque deep links. A tap opens the current state. It cannot submit an action. Coalesce disconnect alerts, honor quiet hours for completions and keep the inbox usable when push is off. Retry a committed notification independently of provider commands.

Filter on the bridge before upload and before persisting user-authored content on the API. Default to selected conversation text and status. Exclude credential fields, raw tool dumps, paths and environment data. Treat markup as untrusted. Disclose that filters can miss sensitive prose. Offer shorter retention or zero saved text per project. Deliver live commands without placing raw text in retry queues.

On deletion, hide content immediately, remove bodies, invalidate cached copies and suppress historical reimports. Ask an offline bridge for a new content baseline on return. If stable source identifiers are unavailable, skip old transcript backfill and resume with verified new items only. Keep incoming live decisions separate from deleted text. Preserve content-free duplicate protection. Document backup expiry and require deletion reconciliation before a restore becomes readable.

## Pull request backlog

M1 covers V1.01 to V1.03. M2 covers V1.04 to V1.06. M3 covers V1.07 to V1.12, with pairing and privacy checks before the first real remote feed. M4 covers V1.13 to V1.17. M5 closes out alerts and release checks in V1.18 and V1.19.

Paths below refer to the runtime layout above. Each row includes its regression test.

| ID | Depends on | Change and proof |
| --- | --- | --- |
| V1.01 | None | [Passed](../../documentation/transport.md#evidence-on-30-december-2026). Reconcile root tooling, pinned versions and starter build. Record reproducible commands and outstanding setup failures. |
| V1.02 | V1.01 | [Passed](../../documentation/transport.md#evidence-on-30-december-2026). Add the shared fixtures, Elysia loopback receiver, foreground Go sender and lost acknowledgement test described above. |
| V1.03 | V1.02 | [Passed](../../documentation/connection.md#verification-on-30-december-2026). Negotiate the protocol, check heartbeats, reject frames from replaced connections and bound retries. Reject incompatible clients and delayed frames. |
| V1.04 | V1.02 | [Passed](../../documentation/provider-matrix.md). Probe the OpenCode server generation and verify actual session enumeration in disposable projects. Record configured and bridge-owned server results separately. Publish the capability matrix and sanitized fixtures. |
| V1.05 | V1.04 | [Local checks passed](../../documentation/projects.md). Add local root configuration, project discovery and stable mapping. Test symlinks, aliases, revoked roots and duplicate titles. |
| V1.06 | V1.05, V1.03 | [Passed](../../documentation/observation.md). Subscribe before snapshot, reconcile active runs, forms and permissions, then normalize filtered events. Test burst traffic, a lost sequence, a child completion and a pending request during reconnect. |
| V1.07 | V1.02 | Define Drizzle identity and workspace records. After Dhyan's migration, implement Google sign-in, logout and account isolation. |
| V1.08 | V1.07, V1.03 | Add pairing, single-machine enforcement, device credentials and revocation. Race two confirmations and replay an expired challenge. |
| V1.09 | V1.08, V1.06 | Persist project bindings, runs, requests, projections, event cursors and outbox atomically. Kill the API after commit and replay. |
| V1.10 | V1.09 | Add removable content, policy changes, purge and replay suppression. Delete offline and verify after a snapshot refresh. |
| V1.11 | V1.10 | Implement authorized list, snapshot, history and live routes. Insert an event between snapshot and subscription and recover it once. |
| V1.12 | V1.11 | Replace starter web page with pairing, inbox, session detail and filters. Test keyboard, navigation, offline history and second-account denial. |
| V1.13 | V1.09 | Add command reservation, local journal, expiry, evidence and status lookup. Inject a crash before and after each provider call. |
| V1.14 | V1.12, V1.13 | Route form replies and new prompts separately. Preserve native answer options. Race a local answer, double tap and log burst. |
| V1.15 | V1.14 | Add one-time permission UI and adapter. Reject modified scope, stale IDs and persistent grants. |
| V1.16 | V1.14 | Add interrupt and resume. Test early Stop, completion racing Stop and lost receipts. Reopening conversation history cannot pass the run resume test. |
| V1.17 | V1.14 | Add managed creation from the approved project picker. Race duplicate creation and a changed binding. Test detach on both configured and bridge-owned servers. |
| V1.18 | V1.12, V1.15 | Add push registration, outbox delivery and deep links. Test disabled push, expired subscriptions and resolved requests. |
| V1.19 | V1.16, V1.17, V1.18 | Add redacted diagnostics and operator setup for both hosting modes. Run the full device suite and record supported versions. |

## Release checklist

- [ ] **V1-01 to V1-04.** Use A and B with identical titles under Store API and C under Admin web. Reply to A, give C a new task, preserve B and lose a receipt. Compare provider transcripts locally. Count one effect per intent.
- [ ] **V1-05 to V1-07.** Sleep past the replay window, reorder events, change networks and resolve a question locally before opening its alert. Show stale state, recover gaps and refuse stale submissions.
- [ ] **V1-08 to V1-10.** Exercise unauthorized reads, subscriptions and writes, unsupported controls, synthetic secrets, untrusted markup, bounded queues, disabled push and per-session drafts.
- [ ] **V1-11 to V1-13.** Demonstrate one-time approval and denial, interruption and resumption, and new session creation under a selected root. Verify each against a real supported OpenCode path.
- [ ] **V1-14.** Test a revoked machine, sign-out, simultaneous pairing attempts, indefinite and finite retention and offline deletion. Test the same build with two isolated hosting configurations.
- [ ] Run `go test -race ./...` in `services/bridge`, `bun test` in `apps/api`, the root transport test, workspace lint, type checks, build and browser tests. Capture redacted results in `documentation/v1-release.md`. Include pairing, stale bridge and unknown-command troubleshooting.

Implementation references include [Elysia WebSockets](https://elysiajs.com/patterns/websocket), [Drizzle on Bun](https://orm.drizzle.team/docs/connect-bun-sql), [Google OpenID Connect](https://developers.google.com/identity/openid-connect/openid-connect) and [OWASP WebSocket guidance](https://cheatsheetseries.owasp.org/cheatsheets/WebSocket_Security_Cheat_Sheet.html).
