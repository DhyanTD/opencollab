# OpenConnect implementation plan

**30 December 2026 · Approved scope · M2 complete · Verified through V1.06**

[V1.01 and V1.02 passed](../../documentation/transport.md#evidence-on-30-december-2026). After a lost acknowledgement, the Go bridge delivered the same synthetic `AgentStarted` event twice. Elysia recorded one event and applied one state change. [V1.03 passed](../../documentation/connection.md#verification-on-30-december-2026) with a fresh handshake on reconnect. [V1.04 passed](../../documentation/provider-matrix.md) on two disposable OpenCode 2.3.2 servers. [V1.05 passed local project checks](../../documentation/projects.md) for approved roots, stable identity and revocation. [V1.06 passed](../../documentation/observation.md) with one pending form across a reconnect on each disposable server. Next is V1.07, identity and workspace records, followed by Google sign-in after the migration.

The first useful phone demo comes later. On a laptop running three OpenCode sessions across two projects, answer a question in exactly one session from a phone. Switch networks before the receipt arrives. Verify the result against the laptop and confirm the other sessions continued untouched.

## Release guide

| Milestone | Detailed work | Exit evidence |
| --- | --- | --- |
| M0 | [Checkout baseline](#checkout-baseline) | Separate verified repository facts from tooling and provider checks still due. |
| M1 to M5 | [V1 · Remote sessions](V1_REMOTE_SESSIONS.md) | One owner on one paired machine passes the phone demo, all remote actions, deletion and revocation tests. |
| M6 | [V2 · Collaboration](V2_COLLABORATION.md) | A second machine and two extra providers have tested capability reports. A reviewer sees only the invited session. Control changes hands safely. |
| M7 | [V3 · Workflows](V3_WORKFLOWS.md) | Three authoring methods create the same executable workflow. An interrupted execution resumes without repeating successful work. |
| M8 | [V4 · Distribution and integrations](V4_DISTRIBUTION.md) | A second operator restores an installation. Every integration passes scoped access and revocation tests. |

For V1.04 through V1.06 and V2.03 through V2.07, use the [provider bridge implementation guide](PROVIDER_BRIDGE.md). It maps T3 Code's local adapter calls to OpenConnect tasks and distinguishes reading history, resuming a conversation and controlling a live run. Keep the first Go-to-Elysia transport proof independent of all three providers.

Each row in a release backlog is a proposed pull request. The dependency column identifies earlier rows. Independent work can start once those rows pass. A release gate requires **every row in its release**. Record observed evidence with the task ID. The transport proof covers a synthetic session. Provider actions and release gates remain unverified.

### Which decisions apply

The [original product plan](OPENCONNECT_PLAN.md) preserves earlier proposals, sample data and regression IDs. The confirmed scope below takes precedence where the documents differ. The [glossary](../../GLOSSARY.md) defines project language.

| Confirmed decision | Consequence |
| --- | --- |
| [Attach to OpenCode first](../adr/0001-attach-to-existing-opencode-sessions.md) | An explicit managed launch creates a separate session. Never replace an attached conversation silently. |
| [Elysia on Bun, PostgreSQL and Drizzle](../adr/0002-elysia-bun-postgres-drizzle.md) | Replace the earlier Express receiver proposal. Keep the Go bridge and Next.js frontend. |
| [Filtered history](../adr/0003-filtered-conversation-history.md) | Keep it until manual deletion by default. Allow shorter project policies. Both hosting modes can read retained content. |
| [One codebase and Google sign-in](../adr/0004-shared-hosting-and-google-sign-in.md) | Test managed and self-hosted configurations in V1. V4 adds operator tooling and enterprise identity. |
| [Approved roots](../adr/0005-discover-projects-under-approved-roots.md) | Discover projects locally. Enforce the V1 one-machine limit per owner. Relax it in V2. |
| [One controller](../adr/0006-transfer-control-per-session.md) | Many participants can view or review. Only the active controller can direct that session. |
| V3 authoring | Visual templates, YAML and JSON, and reviewed natural-language drafts all use the same execution rules. |
| V4 clients and integrations | Include native Android and iOS, VS Code, CLI, API, SDK, webhooks, MCP, SSO, organization policy and a plugin marketplace. No standalone desktop app in this scope. |

**Engineering proposals.** Paths, schemas, route names, example limits, task order and library choices beyond the confirmed stack are proposals. Prove risky assumptions with the tests in each release before committing to a particular integration. Estimate dates after the first transport and provider experiments have actual results.

## Checkout baseline

Observed on `master` at `5e76957` on 30 December 2026.

| Area | Finding | Reproduce or resolve |
| --- | --- | --- |
| Repository | Verified. Root package and origin still use `opencollab`. The product name is OpenConnect. MIT license. | Check `git log -1 --oneline`, `package.json` and `LICENSE`. Leave repository identity unchanged. |
| Workspace | Partial. pnpm 9.0.0 pinned, Turbo 2.9.16 in lockfile. Workspace covers `apps/*` and `packages/*`. No root test task. | Inspect `pnpm-workspace.yaml` and `turbo.json`. Run Go separately. |
| Runtime | Partial. Node 24.22.0 available. Go and Bun absent from the inspected shell's PATH. pnpm version selection timed out. With automatic selection disabled the launcher reported 12.14.0. | Check `go version`, `bun --version`, `node --version` and `pnpm --version` in the actual build shell. Resolve setup before updating the lockfile. |
| Web | Starter only. Next 16.2.0 requires Node 20.9 or newer per the lockfile. Root manifest says 18 or newer. Broken Next link, missing root dependencies and an old `apps/docs` lockfile entry. | Compare `apps/web/package.json` and `pnpm-lock.yaml`. Diagnose a frozen install before any dependency edits. |
| Bridge | Starter only. `services/bridge/go.mod` declares `agent-bridge` and Go 1.26.2. `main.go` prints Hello World. | Inspect the two files. Transport and local discovery are missing. |
| API and contracts | Missing. No registered API workspace, schema package, application entities or tests. | Check `git ls-files apps packages services`. The T3 reference describes another project. |
| Provider support | Unverified. OpenCode binary contains a 2.3.2 marker. Its version command could not open its log in this environment. Codex CLI 0.177.4 and Claude Code 2.1.333 were reported locally. | Recheck versions before each experiment. A CLI version does not establish attachment or control support. |
| Later releases | Missing. No product sharing, workflow engine, MCP service, packaging or native clients in this checkout. | Compare the V2 to V4 backlogs with the tracked tree at the start of each release. |

## System boundaries

```mermaid
flowchart TD
    Provider["Local coding agent"] <--> Bridge["Go bridge"]
    Bridge -->|"Outbound WSS connection"| API["Elysia API on Bun"]
    Phone["Next.js web or native client"] <-->|"HTTPS and WSS"| API
    API <-->|"Drizzle transactions"| DB[("PostgreSQL")]
    DB --> Worker["Delivery and workflow workers"]
    Worker -->|"Scoped commands"| API
    Worker --> Push["Push service"]
    Push --> Phone
```

The bridge opens the connection. Traffic flows both ways once the API authenticates the machine. The API authorizes each operation and finds the live destination. The bridge has the last word on local policy, project identity and provider capability. A worker cannot bypass that path. Start with one API process and a durable work queue in PostgreSQL. Add cross-process routing when the multi-instance tests require it.

The local protocol ends at the Go bridge. Use HTTP and server-sent events for the OpenCode experiment, bidirectional JSON-RPC over child process pipes for Codex, and a local Claude Agent SDK helper for the Claude experiment. Only typed OpenConnect commands, filtered events and receipts cross the bridge connection. T3 Code is a source reference and adds no runtime dependency.

| Path relative to the repository | Responsibility |
| --- | --- |
| `services/bridge/` | Independent Go module. Keep provider credentials, actual root paths and the command journal local. |
| `apps/api/` | Elysia routes, WebSockets, access decisions, Drizzle schema and workers. Use separate entry points for workers when needed. |
| `apps/web/app/`, `packages/ui/` | Responsive client and shared accessible controls. Keep the existing Next.js layout convention. |
| `packages/event-schema/` | Wire schemas, versioned examples, invalid fixtures and compatibility checks used by Go and TypeScript. |
| `packages/sdk/`, `apps/vscode/`, `apps/android/`, `apps/ios/` | Add in V4 when public clients need them. Give native projects their own build commands. |
| `documentation/` | Short usage and operations summaries shipped alongside each implemented feature. Plans stay in `docs/plan/` and architectural decisions in `docs/adr/`. |

Keep pnpm as the single workspace installer. Run Bun explicitly for the backend and Node for Next.js. Keep workspace tasks for lint, type checks and build. Add package test scripts and a Turbo test task. Run cross-process, database and device scenarios without relying on cached results.

## Contract shared by all releases

```mermaid
sequenceDiagram
    participant C as Client
    participant A as API
    participant B as Bridge
    participant P as Provider
    C->>A: Intent with stable ID and expected state
    A->>A: Authorize and reserve target
    A->>B: Bound command with expiry
    B->>B: Recheck and journal before submission
    B->>P: Submit once
    alt Confirmed
        P-->>B: Evidence of acceptance
        B-->>A: Receipt and subsequent state events
    else Outcome uncertain
        B-->>A: Mark unknown and reconcile
    end
    C->>A: Read status by command ID
    A-->>C: Latest authorized evidence
```

1. **Identity.** Give each owner a personal workspace in V1. Scope records by installation and workspace. The API derives the actor from login and the machine from its credential. Use opaque IDs in public routes. Keep provider IDs scoped to their instance.
2. **Compatibility.** Use versioned JSON contracts. Reject incompatible major versions before accepting data. Allow additive optional fields inside a supported version. Never interpret an unfamiliar action as a prompt. Test old fixtures against new readers and new optional fields against the previous reader.
3. **Delivery.** Distinguish recorded, delivered, provider accepted and run completed. Retry reads within rate limits. An ambiguous mutation requires reconciliation. Protect command IDs and request reservations against concurrent duplicates.
4. **Privacy.** Separate removable content from durable receipts. Use identifiers, timestamps, counts and outcome codes in operational logs. Keep raw prompts, paths, tokens and tool output out of diagnostics. Check access on every read, subscription, callback and retry.
5. **Recovery.** On reconnect, refresh authority, capabilities and state before enabling actions. An expired cursor requires a fresh snapshot and a visible history gap. Reconcile unknown effects before scheduling dependent work.

## How to close a task

- [ ] Record the task ID, affected paths, approved behavior and one failing example before implementing it. Follow the repository's current contribution rules.
- [ ] Attach passing unit and integration evidence and a failure case. Record versions, commands, expected and actual results, and a redacted trace ID. For device tests include network and device conditions.
- [ ] For schema changes, describe entity fields, constraints, existing data, backfill needs, compatibility and rollback checks. Plan a migration handoff to Dhyan. Hold dependent database tests until the required schema is available.
- [ ] Add a short `documentation/` summary covering purpose, usage or API, failure behavior and operational caveats. Update terminology and decisions when they materially change.
- [ ] Run relevant local checks. A failed authorization test, wrong-session effect, duplicate side effect or deleted-content resurrection blocks release. Restore read-only behavior for an affected capability until fixed.
- [ ] Treat deployment, image publication and release exercises as separate operator work. A task ID does not authorize publication.

Measure time from request to accepted answer, mobile resolution rate, event lag, reconnect time, queue bytes, duplicate effects and unresolved outcomes. Record unresolved cases separately. Establish a baseline with one session, the three-session demo and burst traffic before setting performance targets.
