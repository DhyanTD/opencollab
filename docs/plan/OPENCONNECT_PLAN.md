# OpenConnect — AI Agent Orchestration Platform

**Product and engineering plan · 30 December 2026 · Working draft**

OpenConnect lets a developer step away from a laptop, see which coding sessions need attention, answer the right agent from a phone, and leave the others running. The agents and their working directories stay on the developer’s machine. The longer-term goal is to let a team supervise and coordinate work across agents, projects and machines.

**First release test** — Start three OpenCode sessions across two projects. Walk away from the laptop. On a phone, find the session waiting for input, read enough context to answer, send one instruction and see that same session resume. Lose the connection, reconnect and verify that nothing was submitted twice. The other two sessions must be unaffected.

**Where to start** — Check what the repository already does against [the verification checklist](#repository-check). Then implement or repair the first missing link in [the delivery sequence](#delivery-sequence). The first engineering proof is a Go bridge event arriving at the Node backend. The first product proof is a real session unblocked remotely.

## How to read this plan

This document reconstructs the available planning discussions and project descriptions. The full transcript and local checkout were unavailable during consolidation. Verify implementation status against the repository before using this handoff as a release checklist.

| Label | Meaning |
| --- | --- |
| **Direction** | A goal, constraint or technology Dhyan specified or accepted. |
| **Reported** | A capability described in the July project summary. Verify the code and run it before treating it as delivered. |
| **Earlier proposal** | A recommendation or feature from the planning discussions. Its priority or implementation can change. |
| **Working proposal** | A concrete design, example, test or sequencing choice added here to make the plan implementable. It can be replaced by an existing, working repository convention. |

The history and roadmap preserve the original scope. The detailed protocols, policies, tables, task breakdown and test cases that follow are working proposals unless explicitly attributed.

### Contents

- [Product goals and boundaries](#product-goals-and-boundaries)
- [How the plan evolved](#how-the-plan-evolved)
- [Version roadmap](#version-roadmap)
- [Phone and desktop experience](#phone-and-desktop-experience)
- [Architecture and project layout](#architecture-and-project-layout)
- [Bridge and agent integrations](#bridge-and-agent-integrations)
- [Sessions, events and commands](#sessions-events-and-commands)
- [Storage and API](#storage-and-api)
- [Access, privacy and collaboration](#access-privacy-and-collaboration)
- [Workflow orchestration](#workflow-orchestration)
- [Repository check](#repository-check)
- [Delivery sequence](#delivery-sequence)
- [Acceptance tests and rollout](#acceptance-tests-and-rollout)
- [Decisions still open](#decisions-still-open)
- [Discussion record and engineering references](#discussion-record-and-engineering-references)

## Product goals and boundaries

### The problem we started with

A developer runs several OpenCode sessions in parallel. One is writing an API, another is fixing a UI issue and a third is running tests. During a coffee break, one finishes early, one needs a decision and another continues working. The developer keeps returning to the laptop simply to find out which is which. If a teammate could answer the question, they would need enough context and permission to participate in that specific session.

The cost is the time between **an agent needing a human** and **the right person taking a useful action**. That interval is the most important outcome to measure. A second outcome is how often a developer can resolve the interruption entirely from a phone.

### What users should be able to do

| Situation | What OpenConnect should make possible |
| --- | --- |
| Several projects are active | See project, task, provider, machine, state and last meaningful activity in one view. Switch without losing the current draft or scroll position. |
| An agent needs a decision | Read the question, inspect the relevant context and reply to that exact session. Distinguish a question from a permission request. |
| A task finishes early | Review its result and give the same session the next task without returning to the laptop. |
| An agent appears stuck | Inspect recent progress and errors. Interrupt or resume only when the provider supports it. Treat silence as uncertainty. |
| A teammate can help | Share the narrowest useful view, let them comment or take control when authorized, and keep a record of who acted. |
| Several tasks depend on each other | Later, route work between sessions, enforce review points and explain failures or retries. |

**Direction.** Keep the project open source and mobile-first. Start with a responsive web application and a local Go bridge. Support existing coding agents. The value is a shared view of their activity and the ability to act on it across sessions.

**Boundaries.** V1 does not require a new model, a full IDE, a general remote desktop, remote shell access, a repository mirror, a native mobile client or a visual workflow builder. A local agent may edit its authorized project under its own policy. The phone should only expose deliberate session actions. A sleeping or powered-off laptop cannot be treated as an available execution host.

### Relationship to adjacent ideas

| Project | Primary responsibility | Relationship to OpenConnect |
| --- | --- | --- |
| OpenConnect | Observe, control and eventually coordinate live coding sessions. | This product. |
| OpenWorkBoard / Open-WorkBoard | A collaborative engineering canvas where people and agents create and edit architecture diagrams through tools and MCP, with live collaboration over WebRTC. | Possible future integration. A diagram could link to a task or an approved agent investigation. Keep the canvas and its synchronization model separate. |
| OpenInsight / CodeLens AI | An earlier proposal for codebase search and investigation with source references. | Optional future source of investigation tasks or context. Indexing, retrieval and model training are outside the core roadmap. |

The name `opencollab` appeared in the linked repository entry. Confirm its relationship to the local checkout before relying on it as the canonical remote. No rename, repository split or merge is implied.

## How the plan evolved

| Discussion | Decision or change | Consequence |
| --- | --- | --- |
| 26 May 2026 · initial idea | **Direction.** Monitor multiple OpenCode sessions, help blocked agents, assign follow-ups, switch projects and collaborate remotely. | Prioritize seeing who needs help and acting from a phone. A scrollable terminal alone would leave most of that work to the user. |
| 26 May · product framing | **Direction.** Expand remote session management into an AI agent workspace and orchestration platform. **Earlier proposal.** Roll it out across four versions. | Preserve the multi-agent ambition while giving the first release one measurable job. |
| 26 May · web versus desktop | **Earlier proposal, reflected in the chosen stack.** Build a responsive web dashboard with a background bridge. | One web client serves phones and desktops. Revisit native packaging when it solves a proven problem. |
| 26 May · fork versus build | **Earlier proposal.** The existing OpenCode web UI was considered too basic for the desired mobile experience. Build a dedicated dashboard around multiple agents. | Treat OpenCode as the first integration. Study rendering and protocol ideas independently. Check the exact upstream license and attribution requirements before reusing any source. |
| 3 June · project structure | **Direction.** Go bridge, Node.js backend and Next.js frontend. **Earlier proposal.** Use one Turborepo with shared event contracts. | Validate the Go-to-Node connection first. Keep the release units separate even in one repository. |
| 10 June · Go tooling | **Earlier proposal.** The bridge is a long-running runtime. Start with the standard library and small dependencies. | Keep discovery, transport and execution separate from CLI argument parsing. Add command frameworks when the command surface warrants one. |
| 26 July · expanded scope | **Reported.** Open-source platform targeting OpenCode, OpenAI Codex and Claude Code. The description included a Go daemon, Node.js/Express, remote internet access, WebRTC session sharing, role-based access control (RBAC) and MCP. | Check for those implementations first. Retain working features. Validate OpenCode end to end before claiming equivalent capabilities across providers. |
| 5–6 August · naming and boundaries | **Direction.** OpenConnect is the orchestration product. OpenWorkBoard covers collaborative architecture and planning. | Share integration contracts where useful. Keep the canvas out of the core session experience. |
| 30 December · consolidation | **Working proposal.** Reconcile this plan with the actual checkout, then use the earliest unmet acceptance test to select the next task. | Avoid starting over from a hypothetical empty repository. |

### Resolving differences in the earlier notes

- **Express or Fastify.** Fastify appeared in the early backend recommendation. Express appeared in the later project description. Use Express as the planning baseline. Keep a working server framework if the checkout differs and record the choice.
- **OpenCode or several providers.** OpenCode is the first acceptance target. The product scope includes Codex and Claude Code. Preserve any existing integrations and test each separately.
- **WebSockets, Socket.IO or WebRTC.** Give each transport an explicit job. Use a compatible protocol at both ends of the bridge connection. Reserve peer collaboration for shared-session features. Details are in [architecture](#architecture-and-project-layout).
- **Collaboration already described or still V2.** The roadmap expresses release priorities. The July description may reflect work already underway. Verify what exists and close gaps instead of postponing a working capability.
- **A bridge or a CLI.** Keep the daemon responsible for session continuity. A CLI starts, configures or inspects it and may exit without ending the agent sessions.

## Version roadmap

The four versions below preserve the earlier proposal. Exit tests are new working criteria. They describe what a demonstrable release should do, regardless of the order in which code was written.

### V1 — Remote session management

**Outcome.** A single developer can supervise several real OpenCode sessions away from the development machine.

- Pair one computer, identify its availability, discover existing supported sessions and group them by project.
- Show running, waiting, completed and failed work. Include a live activity stream, readable logs, recent history, project filters and quick switching.
- Send a prompt or follow-up to an identified session. Offer stop, resume and specific permission decisions only for integrations that can confirm their effect.
- Provide a phone-friendly inbox, push notifications for meaningful transitions, deep links and reconnect recovery.
- Enforce owner-only access by default. Make it possible to revoke a device, diagnose a lost connection and tell whether a command actually arrived.

**Exit test.** Complete the three-session phone scenario at the top of this document using a real provider, two projects and an intentional connection loss. Include a push alert and a second, unauthorized account test.

### V2 — Collaboration and Git context

**Outcome.** A developer can bring in another person without granting access to the whole machine.

- Support workspaces, team membership, scoped session invitations, presence, comments, task assignment and explicit transfer of control.
- Start with read-only sharing. Add live WebRTC collaboration, permission changes and revocation with a documented fallback.
- Show branch and base revision, files changed, diff, test evidence and conflicts. Add change explanations, review risks and pull-request summaries with links to the underlying changes.
- Separate review, prompting, permission decisions and any future Git write actions. Keep human approval explicit for publication.

**Exit test.** A reviewer can inspect one shared session and comment on a change. They cannot see another project or prompt the agent. A temporary controller can act once granted access and loses that ability after revocation.

### V3 — Orchestration and observability

**Outcome.** A developer can delegate a multi-step workflow while retaining control over dependencies, risky steps and cost.

- Versioned workflow templates, task dependencies, capability-based routing, independent parallel branches and human approval gates.
- Per-step status, artifacts, timelines, time spent waiting, attempt counts, failure categories, manual intervention, retries and recovery.
- Usage and cost reporting where a provider supplies adequate data. Track throughput and completion time by provider and task. Label estimates and leave missing values unknown.

**Exit test.** A failed test blocks review. An authorized retry resumes only the failed branch. Restarting the coordinator neither repeats completed work nor bypasses an approval.

### V4 — Distribution and integrations

**Outcome.** Individuals and teams can run and extend OpenConnect in environments they control.

- Prioritize self-hosting, configuration, upgrades, backups and recovery. Add enterprise authentication and team policy where required.
- Expand the CLI and consider a VS Code extension, desktop client, additional model or agent integrations, a documented API, SDK, plugins, webhooks and analytics exports.
- Introduce extensions through versioned contracts with explicit permissions. Choose the next surface using actual developer friction.

**Exit test.** A second developer can deploy a clean instance, pair a machine, upgrade and restore it using documentation. A sample integration consumes scoped events without coupling to internal tables.


## Phone and desktop experience

### A concrete walk-through

The following three sessions are example data for the first demo. Each runs on the same laptop. A and B belong to the same project, so project identity alone cannot route a command.

| Session | What the phone shows | Useful next action |
| --- | --- | --- |
| A · Store API · Order filters | **Needs input** · “Should the end date include the entire final day?” | Open the question, read the last turn and answer “Include the whole final day in the store time zone. Add a boundary test.” |
| B · Store API · Import tests | **Running** · 18 of 31 tests finished | Leave it running. A’s reply must never appear in B’s timeline. |
| C · Admin web · Export dialog | **Completed** · 3 files changed, tests passed | Inspect the result, then send “Add the empty-state test.” Start a new run under the existing session. |

When A asks its question, the phone receives one notification. The developer taps it, replies and sees the command move through delivery to provider acceptance. A becomes **Running** only when fresh provider evidence arrives. The developer switches to C while A continues. After a network change, the client catches up using the last event it saw. If a teammate has already answered A, the original alert opens the resolved question and disables the stale reply.

### Screens and interaction rules

| Screen | Information and actions | When something goes wrong |
| --- | --- | --- |
| Pair a machine | Sign in, name the machine, confirm the pending pairing on the development system, select approved project roots and check the bridge status. | Show whether no machine is paired, a pairing expired, the bridge is offline or the provider cannot be reached. |
| Home / Needs attention | Put pending questions, permission requests and failures first. Show active and completed work below. Filter by project, machine, provider and status. | Keep the last known state and its timestamp. Mark stale rows visibly and disable actions that require a live bridge. |
| Project | Group sessions by task with provider identity, current activity, last update, unread changes and optional branch. | Distinguish an empty project from an unavailable source. Show ambiguous session matches separately. |
| Session | Keep project, machine, session title, provider and status visible above the timeline. Put the question and relevant evidence near the reply box. Let a user expand logs, file previews, errors and usage. | Show truncated sections, missing events and unsupported actions explicitly. Never imply that a timeout means the action failed. |
| Activity and history | Search prior sessions and filter meaningful events. Deep-link an alert to its exact question, decision or result. | Recheck access on each open. For expired access, reveal no cached project details. |
| Sharing and review · V2 | Show current viewers, controller, grant expiry, comments and Git evidence. | On takeover or revocation, close the old control path and explain who may act now. |

**Mobile interaction.** Keep the session name and project visible above the keyboard while replying. Preserve drafts per session and bind each draft to the original request ID. Group noisy tool output into expandable blocks. Avoid auto-scrolling when someone is reading history. Offer a jump to the latest event. Use text and icons alongside color and provide screen-reader labels for state changes.

**Desktop interaction.** Use the extra width for a persistent project list and session detail side by side. Share the same state model, permissions and action semantics. The earlier design references were Linear for scanning work, Vercel for project navigation and GitHub Actions for inspecting runs.

**Later experiments.** Voice prompts, screenshots and richer file previews came up in the original discussion. Test them after text actions work reliably. Show the transcription or selected attachment before sending. Respect project content rules and provider support.

### Notification policy

| Trigger | Proposed behavior |
| --- | --- |
| New question or permission request | Notify once per request. Open the exact unresolved item. A notification tap alone cannot approve anything. |
| Failure or paused workflow | Show a short reason and a link to the evidence. Suppress repeated identical alerts for the same failure. |
| Run completed | Respect project preferences and quiet hours. Offer a next-task shortcut after the developer opens the result. |
| No recent activity | Show the age of the last event. A configurable warning may be useful for unusually long silence. Do not infer failure or auto-retry. |
| Machine disconnected | Debounce short reconnects. Notify if actionable work is affected. Coalesce affected sessions by machine. |
| Ordinary output, token updates or heartbeats | Update the screen without sending push alerts. |

Use a private lock-screen message by default, such as “A coding session needs your input.” Keep the in-app inbox authoritative if push is disabled or delivery is delayed. Mark an alert resolved when its underlying request is answered from any authorized client.

## Architecture and project layout

**Direction.** The Go bridge runs alongside the local agents. A Node.js backend brokers authenticated access over the internet. A Next.js web application gives mobile and desktop users one view.

**Working proposal.** Have the bridge initiate the remote connection. This keeps the agent listener private and avoids requiring inbound connections to the laptop.

```mermaid
flowchart TD
    subgraph Machine["Developer machine"]
        O["OpenCode"] <--> B["Go bridge and adapters"]
        C["Codex or Claude Code"] <--> B
        B <--> L["Local cursor and command journal"]
    end
    B <-->|"Outbound authenticated WSS"| A["Node.js API and event router"]
    A <--> P[("PostgreSQL")]
    A <--> R[("Optional Redis")]
    A <-->|"HTTPS and live events"| W["Next.js phone or desktop"]
    A --> N["Push delivery"]
    N --> W
    W <-->|"V2 authorized WebRTC sharing"| V["Collaborator"]
    V <-->|"Access and signaling"| A
```

| Component | Owns | Boundary |
| --- | --- | --- |
| Go bridge | Local discovery, provider lifecycle, normalization, allowed commands, local policy, reconnect and bounded buffering. | Agent credentials and actual filesystem paths remain local. Operate only on explicitly registered projects. |
| Node.js / Express baseline | Identity, machine pairing, project and session authorization, event ingestion, history, command routing, notification decisions, audit and later signaling. | A connected client never selects an arbitrary machine connection or submits executable shell text as a transport command. |
| Next.js web | Session views, filters, accessible mobile actions, live updates, history and notification links. | The UI reflects capabilities. Enforcement belongs to the API and bridge. |
| PostgreSQL | Durable identities, grants, session projections, selected events, commands and delivery records. | Recover state and explain each command after process restart. |
| Redis, when justified | Ephemeral presence, bounded rate counters or routing between API replicas. | Losing Redis must not lose a decision, a pending request or the only record of a command. |
| Push worker | Deliver committed notification intents and record retries. | Notification delivery must not execute agent actions. |

### Transport choices

1. **Bridge to API.** The June proof used ordinary WebSockets. With Gorilla WebSocket in Go, provide a compatible WebSocket endpoint on Node. Use WSS outside isolated local development. Negotiate a protocol version and authenticate the machine before accepting events or commands.
2. **Browser to API.** Use HTTPS for snapshots, history and mutations. Stream authorized updates over WebSocket or an existing Socket.IO endpoint. Socket.IO has its own framing. A plain Gorilla client needs a separate WebSocket endpoint if the browser uses Socket.IO. See the [Socket.IO protocol notes](https://socket.io/docs/v4/).
3. **Shared session.** WebRTC is a collaboration option for approved participants. Use the backend to authorize room membership and exchange signaling. Restrict peer traffic to approved live data. Keep durable decisions, command authority and audit on the API path.
4. **Provider to bridge.** Each adapter speaks its provider’s supported local protocol. Hide protocol details behind a small capability interface. Provider choice should not change the web client’s command model.

### Repository organization

**Earlier proposal.** Use a Turborepo monorepo while the contracts, daemon, API and UI are evolving together. A single change can update schemas, clients and replay fixtures. Keep independent builds and release versions for the Go binary, API and web app. Separate repositories become attractive when ownership, distribution or access boundaries diverge.

| Suggested location | Purpose |
| --- | --- |
| `apps/web/` | Next.js dashboard, responsive views, notification handling and client state. |
| `apps/api/` | Node server, authorization, persistence, live connections, notification delivery and workflow coordination. |
| `services/bridge/` | Independent Go module, daemon entry point, adapters, configuration, discovery, transport and journal. |
| `packages/event-schema/` | Versioned schemas, examples and compatibility tests consumed by Go and TypeScript. |
| `packages/shared-types/` | TypeScript contracts derived from or validated against the wire schemas. |
| `packages/sdk/` | Shared client library when real consumers warrant it. Avoid duplicating API logic in several clients. |
| `docker/` | Local dependencies and reproducible deployment examples. |
| `docs/architecture/` and `docs/decisions/` | Protocol, trust boundaries, integration matrix, diagrams and decisions with tradeoffs. |
| `turbo.json` | Tasks for builds, tests and schema checks. Invoke Go tooling explicitly. Keep the Go module usable independently. |

These are proposed paths. Map the existing files to responsibilities before moving anything. If the repository already uses another layout, keep it unless a concrete integration problem warrants migration.

## Bridge and agent integrations

### Daemon lifecycle

1. Load a small versioned JSON configuration. Resolve approved root directories locally and read device credentials from protected storage. Maintain stable machine and project identities across restarts.
2. Establish one authenticated connection with a unique connection generation. Exchange supported protocol versions, adapter versions, capability flags and replay cursors. Reject incompatible major versions with a useful diagnostic.
3. Discover supported provider instances within configured scopes. Enumerate sessions, take an initial snapshot and subscribe to changes. Reconcile on a timer or reconnect where needed.
4. Associate every native session with a machine, provider instance and project. Never guess a destination from a display name, active terminal, process ID or most recently used directory.
5. Normalize events, redact sensitive content before transmission and serialize state updates per session. Allow independent sessions to progress concurrently. Bound memory, spool size and log chunk size.
6. Validate incoming commands against the live session, local policy, expected request or revision and provider capabilities. Record the command ID before attempting a side effect. Return evidence of the outcome.
7. On disconnect, keep agents running, retain records of pending decisions within limits and reconnect with exponential backoff plus jitter. On shutdown, flush cursors and close subscriptions. Do not kill externally started sessions.

### Go implementation notes

**Earlier proposal.** Start with the standard library, `os/exec` for explicitly supported process operations, Gorilla WebSocket, Zerolog and plain JSON configuration. Separate the session manager, discovery, event collector, WebSocket client, command executor, notifications and local storage. Use simple flags while the binary has only a few options.

**Working proposal.** Keep the entry point thin. Give adapters cancellable contexts, serialize writes to each connection, use bounded queues and provide graceful shutdown. Prefer structured provider APIs. Process discovery can establish that an agent is running. Require a provider signal before showing what the agent needs or accepting a command.

| Potential CLI action | Behavior |
| --- | --- |
| `login` or `pair` | Authorize this machine with a visible, expiring pairing flow. |
| `start` | Run the bridge in the foreground first. Add background service management after behavior is reliable. |
| `status` | Show connection health, pairing, provider versions, session counts and last successful sync. |
| `logs` | Show redacted diagnostics with optional scope and time filtering. |
| `doctor` | Check config, agent availability, connectivity and protocol compatibility without mutating sessions. |

Check the actual binary’s help output before trying these proposed commands. The earlier recommendation was Kong once subcommands are useful, with Cobra reserved for a larger CLI. Keep daemon logic independent of that choice.

### Provider contract and scope

**Working proposal.** Each adapter implements `Discover`, `Snapshot`, `Subscribe`, `Capabilities` and `Execute`. An adapter may be read-only. Capability flags can vary by installed version, instance, session and current state. The bridge rechecks support at execution time.

| Provider | First investigation | Evidence required before enabling remote control |
| --- | --- | --- |
| OpenCode | Identify the running local instance, list its sessions, bind one to its project and follow structured events. Check the installed API against the [OpenCode reference](https://opencode.ai/docs/build/api). | Attach to two already-running sessions in the same project. Send one follow-up, identify its provider receipt and observe a new run only in the target session. |
| OpenAI Codex | Review [Codex App Server](https://developers.openai.com/codex/app-server/) for thread and turn semantics, event delivery, approvals and reconnect behavior. | Prove which existing threads are attachable, which can only be resumed, and whether an active turn accepts input. Distinguish a new thread from an existing one. |
| Claude Code | Review [Agent SDK session handling](https://code.claude.com/docs/en/agent-sdk/sessions) for session identity, continuation, permissions and supported lifecycle. | Demonstrate continuity for the exact working directory. Document limits for externally launched sessions. Never silently start a replacement session. |

Check these capabilities separately for every provider and version — discover, observe live, read history, prompt, interrupt, resume, answer a question, decide a permission, inspect a diff and report usage. Record each as **verified**, **read-only**, **unsupported** or **unknown** with a test date and fixture. Do not infer live control from the ability to read history. If attachment is unavailable, offer a clearly labeled bridge-managed launch as a separate opt-in path.

**MCP.** The July description named Model Context Protocol (MCP). Its exact OpenConnect role is still open. A useful first experiment is a read-only, scoped tool that returns a session summary. A later tool could request a workflow action through the same authorization and audit path as the UI. Keep provider discovery and transport independent of MCP. The canvas-specific drawing tools belong to OpenWorkBoard.


## Sessions, events and commands

### The identities that prevent misrouting

A **machine** is a paired bridge installation. A **project** maps an authorized workspace to a local root on that machine. A **session** is a continuing conversation with a provider. A **run** is one unit of work within that conversation. A **request** is a specific question or permission decision. A **command** is a user’s intent to act. An **event** records what happened.

For example, session C can complete run 7 and accept a prompt that starts run 8. The record of run 7 stays complete. An answer addressed to a request from run 7 cannot be applied to run 8.

### State model

Track machine connectivity separately from execution. A disconnected bridge leaves the latest observed run state intact with a stale timestamp. Keep a session’s archive status separate from run completion.

| Run state | Evidence | User action |
| --- | --- | --- |
| `idle` | Session is available with no active run. | Send a new task if supported. |
| `running` | Provider reports an active turn, tool call or test. | Observe, inspect progress or request interruption. |
| `waiting_input` | A promptable question or clarification is open. | Answer the exact request. |
| `waiting_approval` | A provider permission request is open. | Review scope and approve or deny that request if authorized. |
| `completed` | Provider reports a successful end to the run. | Review the result or begin another run. |
| `failed` | Provider reports an error ending the run. | Inspect evidence, correct the issue and explicitly retry eligible work. |
| `stopped` | Provider confirms an interruption or cancellation. | Resume only where supported or issue a new task. |
| `unknown` | No reliable state is available or a stream gap requires reconciliation. | Refresh from the provider before acting. |

“Thinking”, “editing” and “running tests” are optional activity details within a live run. A blocked dependency belongs to workflow state. A user clicking Stop records a request to stop. It does not establish that execution has stopped.

### Event contract

The original bridge proof used a minimal message.

```json
{"type":"AgentStarted","sessionId":"123"}
```

The early vocabulary also included `AgentStopped`, `AgentWaiting`, `AgentCompleted`, `PromptSent`, `PromptReceived`, `SessionCreated`, `SessionDeleted` and `NotificationCreated`. Preserve the meaning if the checkout uses different names. Introduce distinct failure, permission, connection and snapshot events where needed. Define who produced each event and which acknowledgement it represents.

A proposed versioned example for the phone scenario follows. The request text is synthetic.

```json
{
  "version": 1,
  "eventId": "evt_104",
  "type": "AgentWaiting",
  "machineId": "dev_01",
  "projectId": "store_api",
  "sessionId": "sess_A",
  "runId": "run_7",
  "streamId": "stream_A_1",
  "sequence": 104,
  "occurredAt": "2026-12-30T10:00:00Z",
  "payload": {
    "state": "waiting_input",
    "requestId": "req_17",
    "question": "Should the end date include the entire final day?"
  }
}
```

The API derives workspace and machine authority from authentication and verifies the supplied identifiers against that scope. Store a server receipt time as well as the event time. Use the stream and sequence for ordering, independent of clock drift.

### Command contract

The browser submits an intent to the session’s command endpoint. The backend derives the actor and route, then binds that intent to the currently authorized machine connection. The example targets the event above.

```json
{
  "version": 1,
  "commandId": "cmd_812",
  "type": "AnswerQuestion",
  "sessionId": "sess_A",
  "runId": "run_7",
  "requestId": "req_17",
  "expectedStreamId": "stream_A_1",
  "expectedStateRevision": 104,
  "expiresAt": "2026-12-30T10:02:00Z",
  "payload": {
    "text": "Include the whole final day in the store time zone. Add a boundary test."
  }
}
```

Use the latest state-changing sequence as the state revision. Routine log chunks must not invalidate a reply. The API bounds the expiry and rejects stale or already-resolved requests. A general prompt, a question reply, an interruption and a permission decision are different operations.

```mermaid
sequenceDiagram
    participant P as Phone
    participant A as API
    participant B as Bridge
    participant O as Agent
    O->>B: Question with request ID
    B->>A: AgentWaiting and sequence
    A->>P: Saved event and alert
    P->>A: Answer with command ID
    A->>A: Check grant and reserve request
    A->>B: Deliver authorized command
    B->>B: Validate target and journal ID
    B->>O: Submit answer once
    alt Provider confirms
        O-->>B: Accepted and run update
        B-->>A: Receipt and fresh event
        A-->>P: Show confirmed state
    else Receipt lost
        A-->>P: Outcome unknown
        B->>O: Reconcile current request
        B-->>A: Report available evidence
        A-->>P: Update or request review
    end
```

### Delivery rules

- **Duplicate events.** Deduplicate by event ID and enforce uniqueness of stream plus sequence. Persist the event, update the current session view and enqueue any notification in one transaction. Acknowledge only after commit.
- **Missing events.** Track the last contiguous sequence for each stream. On a gap, request replay. If history has expired, fetch a full snapshot with a new baseline and mark the gap. An old connection generation cannot overwrite a new one.
- **Duplicate commands.** Retrying the same intent reuses its ID. Return the saved status for an identical request. Reject reuse with different content. Enforce a single winning decision per open request even if two controllers submit different IDs.
- **Unknown outcome.** A server receipt means the command was recorded. A bridge receipt means it reached the machine. Provider acceptance and task completion are separate milestones. If the agent might have acted before a crash, reconcile against the journal and provider history. Do not replay an ambiguous mutation automatically.
- **Offline operation.** Reject new live commands while the bridge is unavailable and retain the draft for review. Expire outstanding decisions. On return, refresh grants, capabilities and session state before allowing another attempt.
- **Backpressure.** Batch log deltas, bound queues by bytes and protect control events from noisy output. If content must be discarded, show a gap with a reason and refresh state. Never silently discard a pending decision.

## Storage and API

### Suggested durable model

Use existing database conventions where possible. Map these responsibilities to existing tables before planning a migration.

| Records | Required information and invariants |
| --- | --- |
| Users, workspaces, memberships | Identity and role with workspace scope. A session ID alone grants no access. |
| Machines and pairing requests | Owner, credential reference, status, generation, last seen, version and revocation. Pairing challenges expire and can be consumed once. |
| Projects and bindings | Workspace, machine, display label and opaque root reference. Resolve actual paths on the bridge. |
| Sessions and runs | Internal ID mapped to machine, provider instance and provider session ID. Keep current state, state revision, run boundaries and capability snapshot. |
| Events and cursors | Event identity, sequence, stream, timestamps, schema version and filtered payload. Index ordered replay and project activity. |
| Requests, commands and receipts | Target run, decision scope, actor, ID, status, expiry and provider evidence. Enforce unique commands and one resolution per request. |
| Notifications and outbox | Recipient, trigger, delivery status, deduplication key and retry time. Keep push metadata minimal. |
| Grants and audit | Session or project, allowed actions, issuer, recipient, expiry and revocation. Record grants, control changes and outcomes without secrets. |
| Workflows, steps and attempts · V3 | Immutable template version, dependency edges, task inputs, result references, budgets, approvals and attempts. |

### First API surface

These routes are examples for contract tests. Preserve working repository names and map their semantics to the table.

| Request | Purpose | Important result |
| --- | --- | --- |
| `POST /v1/pairings` and `POST /v1/pairings/{id}/confirm` | Start and confirm device enrollment. | One authorized machine after explicit confirmation. Reject expired or reused challenges. |
| `GET /v1/machines` and `GET /v1/projects` | List visible machines, health and projects. | Scope every result to the current principal. |
| `GET /v1/sessions?projectId=…&state=…` | Load the dashboard. | Stable pagination, status, freshness and capabilities. |
| `GET /v1/sessions/{id}` | Load one consistent snapshot. | Include open requests, revision and a stream cursor. |
| `GET /v1/sessions/{id}/events?after=…` | Fetch history after a cursor. | Return ordered events or an explicit resynchronization requirement. |
| `POST /v1/sessions/{id}/commands` | Request a typed action. | Return a command ID and current status. The path and body must agree. |
| `GET /v1/commands/{id}` | Resolve a timeout or refresh. | Return only authorized status and evidence. Never resend from this route. |
| `POST /v1/machines/{id}/revoke` | Disconnect a machine. | Prevent future routing and invalidate device access. |
| `POST /v1/sessions/{id}/grants` and `DELETE /v1/grants/{id}` | Create and revoke scoped sharing in V2. | Recompute live access and end invalid subscriptions. |

For live clients, subscribe with the cursor returned by the initial snapshot. Replay intervening committed events before switching to live delivery. Test the race where an event arrives between the snapshot and the subscription. Flattening both operations into “load, then listen” without catch-up would lose updates.

## Access, privacy and collaboration

### Baseline protections

- Pair a device with a short-lived challenge and local confirmation. Issue a revocable machine credential independent of the browser login. Store it outside the repository. Keep provider credentials on the development machine.
- Use authenticated encrypted connections. Check allowed browser origins, validate every message, enforce subscription scope, bound payloads and rate-limit repeated actions. Recheck grants after changes and close invalid connections. See the [OWASP WebSocket guidance](https://cheatsheetseries.owasp.org/cheatsheets/WebSocket_Security_Cheat_Sheet.html).
- Treat provider output as untrusted content. Render it safely. Text in a log cannot create a grant, trigger a tool or count as consent. A permission decision must bind to one live provider request and its exact operation.
- Restrict the bridge to registered roots and typed actions. Resolve paths with symlinks in mind. If the provider cannot enforce the required restrictions, keep that integration read-only. A prompt can induce tool use, so prompting is a privileged capability.
- Separate operational telemetry from session content. Exclude tokens, environment dumps, authorization headers and raw command bodies from diagnostics. Redact before upload. Offer per-project content settings and disclose what the service can read.
- Default to retained state and minimal metadata. Stream filtered content to approved clients where enabled. Require a deliberate retention policy before persisting transcripts, diffs or attachments. Explain when older content can only be recovered from an online machine.
- Provide local disconnect, remote device revocation, audit history and content deletion. Define deletion behavior for caches, exports and backups before broader deployment.

### Proposed role matrix

The July description mentions role-based access control. This is a proposed least-privilege mapping to verify against the implementation. Grants are scoped and time-bounded. A project owner cannot override local provider policy.

| Action within the granted scope | Viewer | Reviewer | Controller | Owner |
| --- | --- | --- | --- | --- |
| View permitted activity | Yes | Yes | Yes | Yes |
| View a permitted diff | By grant | Yes | Yes | Yes |
| Comment and request changes | No | Yes | Yes | Yes |
| Prompt, answer or interrupt | No | No | With active control | With active control |
| Decide a provider permission | No | No | Separate explicit grant | Where local policy permits |
| Invite, revoke or transfer control | No | No | Release own control | Yes |
| Pair a machine or change project policy | No | No | No | Yes, with local confirmation where required |

### Shared-session flow

1. The owner selects one session, recipient, role, content scope and expiry. Show what will be readable before issuing the invitation.
2. The recipient signs in and the API validates membership, grant and expiry. Default to viewing. Show participant identity and presence.
3. For WebRTC, exchange signaling through the authenticated backend. Test direct connectivity and a TURN relay. When peer setup fails, fall back to the authorized server stream if policy permits. Otherwise explain that live sharing is unavailable.
4. Use a short-lived, exclusive control grant with a generation number. On takeover, invalidate the previous controller’s pending actions. Recheck both role and control generation before routing an action.
5. On revocation, stop producing shared data for that peer, close subscriptions, invalidate signaling and end the peer channel. Test the case where the peer connection remains alive after signaling disappears. Enforce short grant renewal at the sender. Revocation cannot recall content already delivered.

For Git review, record the base and head revisions or a working-tree snapshot identifier, changed files, relevant hunks, test results and outstanding conflicts. Invalidate a review if the underlying changes move. Warn when several agents share a mutable checkout. Isolate concurrent write tasks in separate worktrees where feasible, or serialize them. Avoid attributing every local change to an agent without evidence.


## Workflow orchestration

**Earlier proposal.** V3 moves from users switching between agents to a coordinator that can decide which work is ready, identify a suitable session and stop for a human decision when required.

**Working example.** An API change needs a compatible web change. The workflow begins with an agreed contract and ends with a reviewed change set. The example deliberately stops before publication.

```mermaid
flowchart TD
    A["Confirm API contract"] --> B["Implement API"]
    A --> C["Update web client"]
    B --> D["Combine changes and test"]
    C --> D
    D --> E{"Checks pass?"}
    E -->|No| F["Inspect failure and repair"]
    F --> D
    E -->|Yes| G["Human reviews diff"]
    G --> H{"Approved?"}
    H -->|No| I["Return scoped feedback"]
    I --> D
    H -->|Yes| J["Ready for handoff"]
```

- **Inputs.** Save the task description, acceptance criteria, approved projects, workflow version, base revisions, allowed capabilities and limits. Validate the dependency graph before running it. Keep the dependency graph acyclic by representing each repair path in the diagram as a new bounded attempt.
- **Routing.** Filter candidates by project access, provider support, machine availability, concurrency limit and compatibility with the working tree. If none qualify, show the reason and let the user choose another machine or wait.
- **Parallel work.** Run the API and UI branches independently only when their working trees are isolated. Pass the artifact and revision to the next step. Keep the handoff small enough to review. Test the combined revision in a separate integration step.
- **Approvals.** Bind each decision to the task, relevant inputs, artifact revision and permitted action. A changed diff requires a new review. A provider permission and a workflow approval have different scopes.
- **Retries.** Retry an unambiguous transient failure within a configured attempt budget. Stop on a policy denial, ambiguous side effect, exhausted limit or missing human decision. A code change invalidates affected downstream results. Preserve unrelated successful steps.
- **Recovery.** Persist step transitions and attempts. After a coordinator restart, reconcile outstanding operations before scheduling new ones. Cancelling a workflow stops future dispatch and asks active providers to interrupt where supported. Report anything still running.
- **Observability.** Show a single timeline spanning workflow, step, session and command IDs. Separate execution duration from waiting for a human, a machine or a dependency. Track reported usage, pricing assumptions and estimate quality.

## Repository check

**First task in the actual checkout.** Establish a factual baseline without changing code. The following read-only commands assume the shell is already at the repository root.

```sh
pwd
git rev-parse --show-toplevel
git status --short --branch
git log -1 --oneline
ls -la
git ls-files | grep -E '(^|/)(AGENTS\.md|README[^/]*|go\.mod|go\.work|package\.json|pnpm-workspace\.yaml|turbo\.json|compose[^/]*\.ya?ml)$'
```

Read the applicable project instructions, manifests, documentation and tests. Confirm the remote identity locally without pasting credential-bearing URLs into reports. Preserve unrelated changes. Avoid printing environment files, private keys or provider transcripts.

| Area | What to inspect | Evidence to record |
| --- | --- | --- |
| Repository and tooling | Actual module roots, package manager, workspace runner, CI, migrations and test commands. | Commit, working-tree status, correct paths and runnable commands. |
| Bridge | Entry point, configuration, discovery, WebSocket client, reconnect, journal and operator controls. | A redacted trace from one real session, including reconnect. |
| Provider integrations | OpenCode, Codex and Claude Code adapters or prototypes. | Per-version capability matrix with tests for existing versus bridge-launched sessions. |
| API and data | Express or other framework, protocol endpoints, pairing, grants, persistence and push. | One authenticated event trace, command receipt and failed unauthorized attempt. |
| Web app | Next.js routes, mobile layout, history, state store and notification behavior. | Phone demonstration with two projects and distinct session identities. |
| Collaboration and MCP | WebRTC signaling, data channel scope, revocation, role checks and actual MCP tools. | A two-account test and proof of which data or actions each participant can access. |

Record each capability as **verified**, **partial**, **missing** or **unverified**, with file paths, a test command, observed result and next gap. A dependency in a manifest is insufficient proof of a working feature. If the repository is already beyond the first milestones, preserve it and add regression coverage.

## Delivery sequence

The milestones follow dependency order. Estimate delivery dates after M0. Each milestone ends with evidence that another developer can reproduce.

| Milestone | Work | Exit evidence |
| --- | --- | --- |
| M0 · Reconcile | Run the repository check. Resolve naming, actual framework and provider versions. | A short status matrix and one prioritized gap. |
| M1 · Prove transport | Start a minimal Go client and Node receiver. Send the original `AgentStarted` example locally. Add versioning, authentication, heartbeat, acknowledgements and reconnect. | The receiver sees one logical event after reconnect and rejects an invalid machine. |
| M2 · Real discovery | Bind one local OpenCode instance to approved projects. Discover A, B and C. Normalize activity and reconcile a restart. | Stable session identities, real waiting and completion events, and no cross-project mix-ups. |
| M3 · Read-only phone view | Show the simplest live session list, detail, history and connection status. Add cursor recovery and a meaningful activity feed. | A second device can distinguish three sessions and catch up after a temporary outage. |
| M4 · Remote control | Add typed follow-ups and replies first. Test deduplication, stale-request rejection, uncertain results and permission checks. Gate optional actions by capability. | A phone reply reaches only A. A double tap or delayed retry cannot deliver the same reply twice. |
| M5 · V1 release | Finish real pairing, revocation, push, mobile usability, diagnostics, retention choices, recovery tests and setup documentation. | The complete V1 acceptance scenario passes over an external network with an owner and an unauthorized account. |
| M6 · Broaden coverage | Validate any existing Codex and Claude Code support. Add missing capabilities incrementally. Deliver V2 sharing, control handoff and Git review. | Published capability matrix and scoped two-user review with tested revocation. |
| M7 · Coordinate | Implement one V3 workflow from a pinned template with durable attempts, gates, recovery and usage reporting. | A real failure and restart lead to a reviewed result with no repeated completed side effects. |
| M8 · Distribute | Add self-hosting, restore and upgrade documentation. Choose the next CLI, editor or integration feature using observed friction. | A second operator can install, operate and recover a deployment without the author present. |

### First pull request if the transport proof is missing

- [ ] Add one shared `AgentStarted` fixture and an invalid fixture. Run Go and TypeScript contract tests against both.
- [ ] Add a local-only Node receiver and a foreground Go sender using the repository’s established paths. Keep the test independent of a live agent, database or polished UI.
- [ ] Log only a correlation ID, event type, sequence and result. Return an acknowledgement. Exercise disconnect before acknowledgement and replay the same event.
- [ ] Assert a single logical event and one resulting state update. Document reproduction commands, expected output and limitations.
- [ ] Keep a local proof isolated until pairing, authorization, transport protection and retention controls are in place. Move directly to real OpenCode discovery after this test passes.

If the proof already exists, the first pull request should address its earliest uncovered failure case or the next missing milestone. Avoid creating a parallel demonstration stack inside a working product.

## Acceptance tests and rollout

### Regression suite

| ID | Exercise | Pass condition |
| --- | --- | --- |
| V1-01 | Start three sessions, two in the same directory. Give two sessions the same display title. | Distinct stable IDs survive refresh. Selecting A never changes B or C. |
| V1-02 | Answer A from the phone, then send a new task to completed C. | A resumes with its original context. C starts a new run with its prior result intact. B continues. |
| V1-03 | Double-tap Send, retry after a timeout and deliver the same event twice. | One logical prompt, one state transition and one actionable alert. |
| V1-04 | Drop the connection after provider submission but before the receipt. Restart the bridge. | The result is reconciled or visibly unknown. No blind replay. |
| V1-05 | Sleep the laptop while the last visible state is running. Wake it after the replay window expires. | Show stale connectivity during sleep. Fetch a fresh snapshot and disclose any missing history. |
| V1-06 | Deliver events out of order while the phone changes networks. | Catch up by cursor, preserve ordering and reject older state overwrites. |
| V1-07 | Resolve a question locally, then open the old push alert and attempt a reply. | Show it as resolved. Reject the stale action without starting a new task. |
| V1-08 | Try an unsupported action and use a different account to request a session, subscribe and send a command. | Unsupported control is unavailable. Unauthorized reads, subscriptions and mutations all fail. |
| V1-09 | Send a large log burst containing synthetic credential markers and untrusted markup. | Memory remains bounded, the question still appears and protected content is absent from unauthorized views, alerts and diagnostics. |
| V1-10 | Disable push, open the phone keyboard, switch sessions and return to an unsent draft. | Inbox still works, the target remains visible and drafts never migrate between sessions. |
| V2-01 | Share A only. Transfer control twice. Revoke while a peer channel is active. | No access to B. Only the current controller can act. New shared content stops after revocation. |
| V2-02 | Review a diff, change its base or head and attempt to reuse the previous decision. | Review is marked stale and another decision is required. |
| V3-01 | Fail a dependency, restart the coordinator and exhaust one retry budget. | Successful independent steps stay complete. The affected branch waits for intervention. |

### How to test and operate it

1. **Unit and contract tests.** Exercise state transitions, redaction, target binding, schema compatibility, request resolution and role rules. Run race detection for concurrent Go code. Include fixtures for different provider versions.
2. **Integration tests.** Use a controllable fake provider to inject duplicate, missing, delayed and reordered messages. Restart processes at each command boundary. Test database transactions, queue bounds and expired grants.
3. **Real-device tests.** Run the primary scenario with an actual laptop and phone on different networks. Change from Wi-Fi to mobile data, lock and reopen the phone, and suspend the laptop. Confirm the local session transcript matches the phone action.
4. **Deployment.** Start with local development, then an owner-only deployment with HTTPS/WSS, private database access, migrations, backups and rollback instructions. Use an unprivileged bridge account. Add team access after isolation and revocation tests pass.
5. **Operations.** Provide a runbook for pairing failure, disconnected machines, event lag, unsupported agents and unknown commands. For an unknown command, inspect its receipt and the provider timeline before considering any manual retry.

### Measures worth collecting

| Question | Measure |
| --- | --- |
| Does this reduce time waiting for a human? | Median and p95 time from an actionable provider request to its accepted response. Report unresolved requests separately. |
| Can users stay away from the laptop? | Share of actionable requests resolved from a phone, plus a short note when laptop access was still necessary. |
| Is the system trustworthy? | Duplicate effects, wrong-session deliveries, unauthorized reads or actions, and unresolved command outcomes. Treat any confirmed cross-session or unauthorized effect as a release blocker. |
| Is the view current? | Event-to-display lag, reconnect duration, cursor gaps and snapshot recovery rate. |
| Are notifications useful? | Alerts per actionable request, stale alerts, muted projects and actions taken from notifications. |
| Is the bridge light enough? | CPU, memory, spool size, queue depth and lag with one session, the three-session demo and a sustained burst. |

Collect a baseline before promising latency, throughput or cost savings. Keep metrics free of prompt text and private source code.

## Decisions still open

| Decision | Working default | What would settle it |
| --- | --- | --- |
| Which checkout and components are current? | Use the local repository as the source of implementation truth. | Confirm repository identity, branch, existing conventions and tests at M0. |
| How do we attach to sessions? | Prefer supported APIs and existing sessions. Make managed launches explicit. | Reproduce live observation and targeted replies on the installed versions. |
| Which server and transport? | Keep working code. For a new implementation, use Express and a versioned plain WebSocket bridge. | Inspect both ends and run a compatibility and reconnect test. |
| What content may leave a machine? | Minimal metadata, scoped live content and explicit history preferences. | Define trust in the backend, retention periods, redaction limits, deletion and offline history expectations. |
| What is safe to control remotely? | Owner-only text replies first. Treat tool permissions as individual decisions. | Verify provider controls and review the effect of tool-enabled prompts per project. |
| How should sharing behave behind restrictive networks? | Authorized WebRTC with a policy-controlled fallback and clear offline behavior. | Test TURN availability, relay cost, bandwidth, revocation and content policy. |
| Where does MCP belong? | A scoped read-only experiment after the session API stabilizes. | Identify a real client, required tool, permission model and audit requirement. |
| What is the first distribution target? | Responsive web plus the Go daemon on the developer’s existing machine. | Observe adoption, notification reliability and packaging pain before funding native clients. |
| Which open-source license and release process? | Preserve existing licensing and attribution. | Check repository license, dependencies, contribution rules and packaging before public distribution. |

## Discussion record and engineering references

The planning history comes from **Resume Boosting Project Ideas** and related project discussions. Dates below use India time. These notes provide traceability while keeping private conversation links and machine-specific paths out of a potentially public repository.

- **26 May 2026** — original coffee-break use case, multi-session supervision, versioned roadmap, web versus desktop, OpenCode UI reuse and the bridge-first sequence.
- **3 June** — Go, Node.js and Next.js stack, Turborepo versus separate repositories, shared events and the initial `AgentStarted` proof.
- **10 June** — daemon responsibilities, CLI scope and Go library options.
- **26 July** — open-source mobile-first description, additional providers, Express, WebRTC, RBAC and MCP.
- **5–6 August** — product naming and the distinction between OpenConnect and the architecture canvas.
- **30 December** — consolidation for the local repository. The implementation examples and acceptance criteria extend the earlier discussions.

The following implementation references supplement the historical discussion. Verify them against the versions actually installed.

- [OpenCode API](https://opencode.ai/docs/build/api) — session discovery, prompt submission and events.
- [Codex App Server](https://developers.openai.com/codex/app-server/) and [Claude Agent SDK sessions](https://code.claude.com/docs/en/agent-sdk/sessions) — starting points for adapter investigations.
- [Socket.IO introduction](https://socket.io/docs/v4/) — client and server protocol compatibility.
- [OWASP WebSocket Security Cheat Sheet](https://cheatsheetseries.owasp.org/cheatsheets/WebSocket_Security_Cheat_Sheet.html) — origin, authentication, authorization, message limits and logging.
- [WebRTC peer connections](https://webrtc.org/getting-started/peer-connections) — signaling and connectivity.
- [MCP architecture](https://modelcontextprotocol.io/docs/learn/architecture) — host, client and server responsibilities.

**Maintenance rule.** When an open decision is resolved, record the reason, date, affected components and a test or reproducible example. Preserve the difference between planned work and verified behavior. The next contributor should be able to identify the earliest failing acceptance test without reconstructing the conversation.

