# V2 · Multiple machines and shared sessions

[Implementation guide](IMPLEMENTATION_PLAN.md) · [V1 remote sessions](V1_REMOTE_SESSIONS.md) · [V3 workflows](V3_WORKFLOWS.md)

**Release test.** An owner pairs two machines with a project called Store on each. A reviewer can inspect one invited session and comment on a pinned diff. The owner transfers control, recovers it and revokes the invitation while a peer channel is open. No event or command reaches the other Store project. Run the same isolation tests for every supported agent.

## Ownership and routing

```mermaid
flowchart TD
    Owner["Owner browser"] --> Auth["API membership and session grants"]
    Reviewer["Reviewer browser"] --> Auth
    Owner <-->|"Permitted live updates"| Reviewer
    Auth --> Control["Current controller and generation"]
    Control --> Router["Authorized command route"]
    Router --> M1["Laptop bridge"]
    Router --> M2["Second machine bridge"]
    M1 --> A["Session A"]
    M2 --> B["Session B"]
```

A workspace groups people. Each machine still has a pairing owner and local policy. Workspace membership alone grants no session access. Keep V1 personal workspaces intact. Let an owner share selected sessions into a team context through explicit grants. A machine stays bound to its original authority. Never copy its credential into a team.

Lift the V1 active-machine limit after recording the owning installation, workspace, machine, provider instance, project and native session for existing data. Require a machine selection for new sessions when several machines match. An offline source leaves its session stale. Never route an action to another matching directory.

### Proposed module layout

| Path | Responsibility |
| --- | --- |
| `services/bridge/internal/provider/codex` and `claude` | Provider-specific transport, version probes, mapping, local receipts and fixtures. |
| `services/bridge/internal/review` | Resolve permitted Git references, capture changed files and produce a filtered, versioned review snapshot. |
| `apps/api/src/workspaces`, `sharing` and `control` | Membership, invitations, session grants, exclusive control and revocation. |
| `apps/api/src/signaling` and `reviews` | Authenticated room membership, short-lived peer setup and version-bound review records. |
| `apps/web/app/workspaces/` and `sessions/[sessionId]/` | Machine selector, viewer list, takeover banner, comment threads, review and connection state. |
| `packages/event-schema/fixtures/v2/` | Common adapter assertions and collaboration races. Keep the V1 compatibility set. |

## Provider experiments

Use the [provider bridge guide](PROVIDER_BRIDGE.md) for source references, local protocols and failure tests. Give every adapter the same discover, snapshot, subscribe, capabilities and execute tests. Keep version-specific translations on the machine. For each operation record provider version, adapter version, OS, session origin, process ownership, proof fixture, observed response and any limitation in `documentation/provider-matrix.md`.

The [T3 importer](PROVIDER_BRIDGE.md#where-each-call-runs) records history for later continuation. Keep imported records read-only until the provider confirms a live binding or the user explicitly resumes the selected conversation. An OpenConnect control transfer cannot overrule a writer held by another local client. Never restore deleted history during import.

| Provider | First proof | Failure boundary |
| --- | --- | --- |
| OpenCode | Repeat V1 on both machines with identical titles and overlapping native IDs in simulated instances. | If identity changes on reconnect, require remapping before accepting writes. |
| Codex | Using the [App Server reference](https://developers.openai.com/codex/app-server/), test local initialization, thread listing, thread resume, turn start, interruption and approval handling. Correlate a turn with its thread. | Distinguish visibility of an existing thread from control of an active turn in another client. Never resume by most recent thread. |
| Claude Code | Using [session handling](https://code.claude.com/docs/en/agent-sdk/sessions), test explicit session ID, project context, history, continuation and permission callbacks. If needed, isolate an SDK helper behind a local typed channel. | Resuming a stored conversation does not prove attachment to a running process. Label forks as new sessions. |

Classify every operation as verified, unavailable or unverified for attached and managed sessions separately. Expose only verified actions. Require a real scoped read and a targeted follow-up with provider evidence for each new provider on at least one supported path. If a provider only supports reading, publish that limitation and keep the full integration gate open.

## Access rules and data

| Record | Relationships and invariant |
| --- | --- |
| Workspaces and memberships | Unique workspace and user pair. Membership expiry or removal invalidates dependent grants. Preserve personal ownership. |
| Invitations and grants | One invitation binds session, recipient, role, permitted content, expiry and issuer. Consume once. Keep a revision and revocation time on the resulting grant. |
| Control | One row per session with holder, generation, expiry and transfer state. Conditional updates require the previous generation. |
| Presence and signaling | Participant, room, session, grant revision and short expiry. Keep transient signaling data out of durable history. |
| Comments and assignments | Link author, session, optional event or review snapshot and assignee. Assignment gives no additional access. |
| Review snapshots and findings | Bind project, machine, session, base revision, head or working-tree identity, filtered file list and tests to a snapshot. Anchor comments to that snapshot. |
| Audit | Record issuer, recipient, affected session, control generations and outcome. Exclude peer connection details and content bodies. |

| Action | Viewer | Reviewer | Active controller | Owner |
| --- | --- | --- | --- | --- |
| Read shared activity | Scoped | Scoped | Scoped | Yes |
| Inspect diff | Separate scope | Scoped | Scoped | Yes |
| Comment and request changes | No | Yes | With review access | Yes |
| Prompt, interrupt or resume | No | No | Verified capabilities | Only while holding control |
| Decide tool permission | No | No | Separate explicit permission and local approval policy | While holding control and allowed locally |
| Invite, revoke or reclaim control | No | No | Can release | Yes |

Treat all control as temporary. If a reviewer receives control, retain the reviewer role when control ends. The owner can reclaim control before acting. A handoff never grants machine administration, a standing tool permission or Git publication rights.

## Control transfer and failure recovery

```mermaid
sequenceDiagram
    participant O as Owner
    participant A as API
    participant B as Bridge
    participant R as Reviewer
    O->>A: Transfer A at generation 7
    A->>A: Check grant and pause new writes
    A->>B: Invalidate generation 7 and prepare 8
    B-->>A: Fence acknowledged and in-flight receipts
    A->>A: Commit new holder and publish generation 8
    A-->>R: Active control of A
    O->>A: Old draft at generation 7
    A-->>O: Stale control
    R->>A: Scoped action at generation 8
    A->>B: Revalidated command
```

Persist a transfer ID and pending generation before sending the fence. A duplicate request returns its recorded status. If the bridge drops, leave writes suspended until it confirms the current generation. Reconcile after restart and never decrement the generation. A previously submitted effect can still finish. Attribute it to the original actor. Reject queued commands that have not passed the final check.

Revocation immediately blocks API reads and command routing. Bump the grant revision, close subscriptions, cancel future delivery and instruct peers to stop. A disconnected peer cannot receive that instruction immediately. Require the sender to stop after a short authorization lease expires even during signaling loss. Test and record the worst observed delay. Previously delivered content cannot be recalled.

### Live sharing and Git review

1. Use authenticated API signaling for one session at a time. Issue short-lived ICE credentials. Exercise [direct and TURN relay paths](https://webrtc.org/getting-started/peer-connections). Allow only already filtered and authorized live data on the peer channel. Commands, durable comments and control transitions go through the API.
2. If session policy disallows peer connections, skip signaling. On setup failure or when the sending client leaves, use the authorized server stream only when allowed. Otherwise show live sharing unavailable. Keep cursors so switching paths deduplicates events.
3. Capture base and head, or a working-tree snapshot, before showing a diff. Mark untracked, binary, excluded and truncated files explicitly. Omit disallowed files and raw paths. A shared checkout can contain unrelated work. Label uncertain attribution.
4. Pin test results, change explanations, risk notes and a draft pull-request summary to the snapshot. Link claims to files, hunks and tests. Mark the review stale if content changes. Require a new review before any later publication. V2 stops at a draft.

### HTTP and events

Use the existing `/v1` API prefix for compatible additions. Product release numbers and protocol versions evolve independently.

| Endpoint | Result or failure |
| --- | --- |
| `POST /workspaces`, `GET /workspaces/{id}/members`, `DELETE /workspaces/{id}/members/{userId}` | Manage participants. Removing membership revokes derived access. |
| `POST /sessions/{id}/invitations`, `POST /invitations/{id}/accept`, `DELETE /grants/{id}` | Recipient-bound, expiring access. Reject a wrong recipient or an invitation replay. |
| `GET /sessions/{id}/control`, `POST /sessions/{id}/control/transfers`, `POST /sessions/{id}/control/release` | Return current generation. Require expected generation and transfer ID. Reject concurrent losers. |
| `POST /sessions/{id}/peer-tickets`, `/v1/ws/client` | Authorize one room. Check ticket and grant revision on offers, answers, ICE and lease renewals. |
| `POST /sessions/{id}/comments`, `POST /sessions/{id}/assignments` | Authorize the referenced anchor and assignee. Prevent links to hidden sessions. |
| `POST /sessions/{id}/reviews`, `GET /reviews/{id}`, `POST /reviews/{id}/decisions` | Capture, read and decide on one revision. Return conflict for a changed snapshot. |

Publish `GrantChanged`, `ControlTransferPending`, `ControlChanged`, `ParticipantLeft`, `ReviewStale` and `CommentAdded` only to current recipients. A removed participant receives a content-free access change and loses private drafts and cached views. Recheck before sending queued alerts.

## Pull request backlog

| ID | Depends on | Change and proof |
| --- | --- | --- |
| V2.01 | V1.19 | Relax pairing limit after validating existing records. Test distinct live destinations with duplicate project names and replacement after revocation. |
| V2.02 | V2.01 | Add machine selector, health and explicit launch target. Suspend one machine and verify the other continues. |
| V2.03 | V2.01 | Run shared adapter tests for duplicate native IDs across accounts, child events, imported history, unsupported actions and stale callbacks after restart. |
| V2.04 | V2.03 | Implement the [Codex app-server handshake](PROVIDER_BRIDGE.md#codex), thread list and read, explicit start and resume. Report an active writer without taking over. |
| V2.05 | V2.04 | Map Codex turn and server request IDs to run and request IDs. Prove a targeted follow-up, an early completion, an interrupt and a rejected stale reply. |
| V2.06 | V2.03 | Prototype the [local Claude SDK helper](PROVIDER_BRIDGE.md#claude-code). Verify SDK and executable compatibility, discovery, account isolation and exact session resume. Reject mismatched working directories. |
| V2.07 | V2.06 | Map Claude question and permission callbacks, results and interrupts. Demonstrate a follow-up and fail closed when the helper exits mid-decision. Show only verified controls. |
| V2.08 | V2.01 | Add memberships, recipient-bound invitations and grants. Test expired invitations and cross-workspace enumeration. |
| V2.09 | V2.08 | Add scoped activity, presence, comments and assignments. Check notification and history isolation after removal. |
| V2.10 | V2.08 | Add control generation and bridge fence. Race two transfers, replay a pending transfer and recover after bridge restart. |
| V2.11 | V2.09, V2.10 | Build sharing UI, reclaim control and revocation. Test a previous controller's unsent draft and separate tool permission. |
| V2.12 | V2.11 | Implement signaling, peer lease and server fallback. Exercise direct, TURN-only, policy denial and missing signaling. |
| V2.13 | V2.08 | Add filtered Git capture and revision-bound test evidence. Change one tracked file and invalidate the old review. |
| V2.14 | V2.13, V2.09 | Add review UI, anchored comments, change summaries and conflict warnings. Test omitted files and stale decisions. |
| V2.15 | V2.02, V2.05, V2.07, V2.12, V2.14 | Run cross-provider isolation and handoff suite. Publish the compatibility matrix and sharing runbook. |

## Release checklist

- [ ] **V2-01.** Give a reviewer access only to A. Confirm B and its history, diff, signals, commands and notifications remain hidden. Transfer twice and revoke with a peer channel open.
- [ ] **V2-02.** Review a diff, alter its base or working tree and reject a stale decision. Confirm a draft summary cannot publish changes.
- [ ] **V2-03.** Pair two machines with confusingly similar names. Drop one connection while commands are pending. Confirm no rerouting or action on the wrong machine.
- [ ] **V2-04.** Run actual provider smoke tests alongside simulated failure cases. Record unsupported operations honestly. Preserve the V1 phone demo.
- [ ] **V2-05.** Exercise concurrent transfers and revocation while signaling is offline. Measure the peer cutoff delay and record which effects were already accepted.
