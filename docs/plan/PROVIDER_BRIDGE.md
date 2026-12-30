# Local provider bridge

[Implementation plan](IMPLEMENTATION_PLAN.md) · [V1 OpenCode](V1_REMOTE_SESSIONS.md#discovery-and-capability-evidence) · [V2 Codex and Claude Code](V2_COLLABORATION.md#provider-experiments)

**V1.04 discovery.** [OpenCode 2.3.2 passed the listing and restart tests](../../documentation/provider-matrix.md) on configured and bridge-owned disposable servers. The test used empty sessions. Live attachment and replies remain unverified.

**V1.06 observation.** [The local observer](../../documentation/observation.md) kept one pending form across a stream reconnect on each disposable server. Execution and permission state have fixture coverage.

**Open live-session proof (V1.14).** Connect to a configured local OpenCode server. Find two sessions in the same approved project, observe an actual pending question in A and answer only A. Disconnect the bridge. Both conversations must remain intact and B must keep running.

This guide traces the sibling `t3code` checkout at [`111110658a40`](https://github.com/pingdotgg/t3code/tree/111110658a40ece0694121e4a67208e11aba13d5). Links point to that revision. The observations come from source and tests. The capability matrix records which Go operations have been verified against a running provider.

## Where each call runs

```mermaid
flowchart TD
    API["Elysia API"] <-->|"Typed commands and filtered events over WSS"| Go["Go bridge on the developer machine"]
    Go <-->|"HTTP and SSE"| O["Local OpenCode server"]
    Go <-->|"JSON-RPC over stdio"| C["Local codex app-server"]
    Go <-->|"Private child process pipes"| H["Local Claude SDK helper"]
    H <-->|"Agent SDK query"| L["Local Claude Code CLI"]
```

T3 Code runs provider adapters in its local server. In OpenConnect, the Go bridge owns that work. The remote API never accepts an executable path, command line, provider URL or provider credentials from the phone. Resolve those from local configuration. Keep the helper optional for users who only run OpenCode or Codex.

| T3 source to inspect | Responsibility in OpenConnect |
| --- | --- |
| [builtInDrivers.ts](https://github.com/pingdotgg/t3code/blob/111110658a40ece0694121e4a67208e11aba13d5/apps/server/src/provider/builtInDrivers.ts#L33) and [ProviderAdapterRegistry.ts](https://github.com/pingdotgg/t3code/blob/111110658a40ece0694121e4a67208e11aba13d5/apps/server/src/orchestration-v2/ProviderAdapterRegistry.ts#L45) | Resolve a configured provider instance. Isolate accounts, environment, working directory and capabilities even when the binary is identical. |
| [ProviderAdapter.ts](https://github.com/pingdotgg/t3code/blob/111110658a40ece0694121e4a67208e11aba13d5/packages/provider-core/src/server/ProviderAdapter.ts#L919) and [ProviderSessionManager.ts](https://github.com/pingdotgg/t3code/blob/111110658a40ece0694121e4a67208e11aba13d5/apps/server/src/orchestration-v2/ProviderSessionManager.ts#L4280) | Separate opening a runtime, binding a conversation, starting a turn, replying to a pending request and stopping a turn. A process can serve multiple conversations. |
| [RunExecutionService.ts](https://github.com/pingdotgg/t3code/blob/111110658a40ece0694121e4a67208e11aba13d5/apps/server/src/orchestration-v2/RunExecutionService.ts#L3049) and [ProviderTurnControlService.ts](https://github.com/pingdotgg/t3code/blob/111110658a40ece0694121e4a67208e11aba13d5/apps/server/src/orchestration-v2/ProviderTurnControlService.ts#L311) | Route start and interrupt through the owning runtime. Return provider evidence to the command journal. |
| [AgentSessionScanner.ts](https://github.com/pingdotgg/t3code/blob/111110658a40ece0694121e4a67208e11aba13d5/apps/server/src/project/AgentSessionScanner.ts#L2316) and [AgentSessionImporter.ts](https://github.com/pingdotgg/t3code/blob/111110658a40ece0694121e4a67208e11aba13d5/apps/server/src/project/AgentSessionImporter.ts#L299) | The scanner covers Claude, Codex and Pi. The importer saves a stopped runtime with instance, working directory and resume cursor. This path supplies no proof of live OpenCode discovery or authority over a running CLI. |

### Go responsibilities

Start in `services/bridge/internal/provider/opencode/`. Extract the shared behavior in `internal/provider/` as the second adapter arrives. Keep native messages and SDK types inside each adapter.

1. **Probe and discover.** Read configured endpoints and permitted project bindings. Keep routine health checks passive. Never start an agent, run hooks or initiate login to populate a list. A missing installation or expired login becomes a local setup status.
2. **Bind and observe.** Keep the OpenConnect session ID stable. Resolve the machine, provider instance, native conversation and approved project together. Track the native run and request separately. Record who created the conversation independently of who owns the process. A bridge-created session can live on an externally owned server.
3. **Execute.** Translate an authorized command only after checking current capability, target revision, local policy and the outstanding native request. Preserve opaque native option IDs and request shape. Keep the mapping from provider request to OpenConnect request local. A new connection cannot answer a stale callback.
4. **Normalize.** Distinguish an accepted submission from a started run. Emit `AgentStarted`, `QuestionOpened`, `PermissionOpened`, `RequestResolved` and `RunFinished` from matching provider evidence. Route child activity by child identity. Child completion cannot finish its parent.
5. **Recover.** On transport loss mark observations stale and reconcile snapshots before accepting writes. If submission may have happened, retain `unknown` until evidence arrives. Never replace a missing conversation with a fresh one or replay a prompt to simulate resume.

| Evidence | Available action |
| --- | --- |
| Transcript or listing only | Display filtered history within policy. Keep live controls disabled. |
| Existing conversation with a verified resume path | Offer explicit continuation under the same identity. Recheck for another writer first. |
| Live run with an actionable request | Offer only the native response types verified for that exact request. |
| Explicit create request | Start a managed conversation under the selected project. Show the new identity separately. |

## OpenCode

**T3 evidence.** [versionProbe.ts](https://github.com/pingdotgg/t3code/blob/111110658a40ece0694121e4a67208e11aba13d5/packages/provider-opencode/src/server/versionProbe.ts#L169) probes the configured server when present and the binary otherwise. [driver.ts](https://github.com/pingdotgg/t3code/blob/111110658a40ece0694121e4a67208e11aba13d5/packages/provider-opencode/src/server/driver.ts#L176) selects a runtime generation. [OpenCode2Server.ts](https://github.com/pingdotgg/t3code/blob/111110658a40ece0694121e4a67208e11aba13d5/packages/provider-opencode/src/server/v2/OpenCode2Server.ts#L186) distinguishes an external connection from a server it owns. [OpenCodeRuntime.ts](https://github.com/pingdotgg/t3code/blob/111110658a40ece0694121e4a67208e11aba13d5/packages/provider-opencode/src/server/OpenCodeRuntime.ts#L645) shows the local `serve` launch. The [2.x event reader](https://github.com/pingdotgg/t3code/blob/111110658a40ece0694121e4a67208e11aba13d5/packages/provider-opencode/src/server/v2/OpenCode2Client.ts#L125) subscribes to `GET /api/event` as server-sent events.

**V1.04 to V1.06.** Start with the generation observed on the test machine. Check the JSON shape of `/api/info` for 2.x or `/global/health` for 1.x. An HTML success page fails the probe. An authentication failure needs local configuration. For a managed process use an explicit loopback bind, a private credential and bounded readiness checks. Verify the running server version even if the installed binary reports another version.

Subscribe before taking the initial snapshot. Buffer bounded events while enumerating authorized sessions and reading active state, pending forms and permissions. Reconcile by native ID and revision. For 2.x, verify listing and pagination against the installed [API](https://opencode.ai/docs/build/api). A known-ID lookup alone cannot pass discovery. Quarantine ambiguous projects and repeat reconciliation after a stream gap.

| Intent | T3 OpenCode 2.x reference | Go proof |
| --- | --- | --- |
| Bind or create | [ensureThread and resumeThread](https://github.com/pingdotgg/t3code/blob/111110658a40ece0694121e4a67208e11aba13d5/packages/provider-opencode/src/server/v2/adapter.ts#L6654) | Use `session.get` for a known ID and `session.create` only for explicit creation. Match the canonical directory. |
| Follow up | [session.prompt](https://github.com/pingdotgg/t3code/blob/111110658a40ece0694121e4a67208e11aba13d5/packages/provider-opencode/src/server/v2/adapter.ts#L6592) | Retain the prompt ID. Match an execution start and its terminal event to the intended conversation. |
| Answer or decide | [pending lists](https://github.com/pingdotgg/t3code/blob/111110658a40ece0694121e4a67208e11aba13d5/packages/provider-opencode/src/server/v2/adapter.ts#L5156) and [native replies](https://github.com/pingdotgg/t3code/blob/111110658a40ece0694121e4a67208e11aba13d5/packages/provider-opencode/src/server/v2/adapter.ts#L7436) | Use `session.form.reply` for a form and `permission.reply` with `once` or `reject` for a permission. Recheck the live request before answering. |
| Interrupt | [session.interrupt](https://github.com/pingdotgg/t3code/blob/111110658a40ece0694121e4a67208e11aba13d5/packages/provider-opencode/src/server/v2/adapter.ts#L7148) | Wait for the target execution to start. A timeout leaves the outcome uncertain. Verify settlement before showing stopped. |

The names above identify client methods. Resolve actual HTTP paths and payloads from the installed version. The [older adapter](https://github.com/pingdotgg/t3code/blob/111110658a40ece0694121e4a67208e11aba13d5/packages/provider-opencode/src/server/adapter.ts#L4165) uses `session.promptAsync`, `session.abort` and `question.reply`. Do not mix generations or retry a mutation under an alternate protocol.

**Ownership difference.** T3's [resume path](https://github.com/pingdotgg/t3code/blob/111110658a40ece0694121e4a67208e11aba13d5/packages/provider-opencode/src/server/v2/adapter.ts#L6732) can clear leftover requests, update rules and move a session. Its [close test](https://github.com/pingdotgg/t3code/blob/111110658a40ece0694121e4a67208e11aba13d5/apps/server/src/orchestration-v2/Adapters/OpenCode2Adapter.test.ts#L1120) expects interruption on an external server. OpenConnect must leave existing sessions untouched on observation and detach. Refuse a directory mismatch, preserve local rules and never issue Stop on a phone disconnect. Release only resources the bridge owns.

## Codex

**T3 evidence.** [codexLaunchArgs.ts](https://github.com/pingdotgg/t3code/blob/111110658a40ece0694121e4a67208e11aba13d5/apps/server/src/provider/codexLaunchArgs.ts#L19) builds the app-server invocation. [openCodexAppServerClient](https://github.com/pingdotgg/t3code/blob/111110658a40ece0694121e4a67208e11aba13d5/apps/server/src/orchestration-v2/Adapters/CodexAdapter.ts#L2444) starts the binary. [client.ts](https://github.com/pingdotgg/t3code/blob/111110658a40ece0694121e4a67208e11aba13d5/packages/effect-codex-app-server/src/client.ts#L306) and [protocol.ts](https://github.com/pingdotgg/t3code/blob/111110658a40ece0694121e4a67208e11aba13d5/packages/effect-codex-app-server/src/protocol.ts#L422) implement the child transport.

**V2.04 and V2.05.** Use Go child process pipes with a bounded newline-delimited JSON-RPC reader, serialized writes and separate redacted stderr. Scope the child to one provider instance. Keep request IDs distinct from thread, turn and approval IDs.

1. Send [`initialize` and `initialized`](https://github.com/pingdotgg/t3code/blob/111110658a40ece0694121e4a67208e11aba13d5/apps/server/src/orchestration-v2/Adapters/CodexAdapter.ts#L2772) once per child. Install handlers for responses, notifications and requests initiated by Codex before sending work. Bound handshake time and retire a failed child without resubmitting outstanding commands.
2. Use `thread/list` and `thread/read` to inspect accessible history. Use [`thread/start` or `thread/resume`](https://github.com/pingdotgg/t3code/blob/111110658a40ece0694121e4a67208e11aba13d5/apps/server/src/orchestration-v2/Adapters/CodexAdapter.ts#L10334) for the selected project and exact thread. On an [active writer conflict](https://github.com/pingdotgg/t3code/blob/111110658a40ece0694121e4a67208e11aba13d5/apps/server/src/orchestration-v2/Adapters/CodexAdapter.test.ts#L4174), show in use and leave the other client alone.
3. Register the pending command before [`turn/start`](https://github.com/pingdotgg/t3code/blob/111110658a40ece0694121e4a67208e11aba13d5/apps/server/src/orchestration-v2/Adapters/CodexAdapter.ts#L9779). A `turn/started` notification may arrive before the RPC result. Merge both once and wait for `turn/completed`. Send `turn/interrupt` only for the matching live thread and turn.
4. Return a response to the original server RPC for [command or file approvals](https://github.com/pingdotgg/t3code/blob/111110658a40ece0694121e4a67208e11aba13d5/apps/server/src/orchestration-v2/Adapters/CodexAdapter.ts#L7570) and [`item/tool/requestUserInput`](https://github.com/pingdotgg/t3code/blob/111110658a40ece0694121e4a67208e11aba13d5/apps/server/src/orchestration-v2/Adapters/CodexAdapter.ts#L8092). Preserve each method's response schema. Refuse persistent grants and invalidate outstanding request handles when the child exits.

## Claude Code

**T3 evidence.** [ClaudeAdapter](https://github.com/pingdotgg/t3code/blob/111110658a40ece0694121e4a67208e11aba13d5/apps/server/src/orchestration-v2/Adapters/ClaudeAdapter.ts#L2288) calls `query` from `@anthropic-ai/claude-agent-sdk` with a [queued prompt stream](https://github.com/pingdotgg/t3code/blob/111110658a40ece0694121e4a67208e11aba13d5/apps/server/src/orchestration-v2/Adapters/ClaudeAdapter.ts#L2028) and a local executable. It distinguishes [new and resumed identities](https://github.com/pingdotgg/t3code/blob/111110658a40ece0694121e4a67208e11aba13d5/apps/server/src/orchestration-v2/Adapters/ClaudeAdapter.ts#L3194), uses [`canUseTool`](https://github.com/pingdotgg/t3code/blob/111110658a40ece0694121e4a67208e11aba13d5/apps/server/src/orchestration-v2/Adapters/ClaudeAdapter.ts#L16498) for decisions and invokes [query interruption](https://github.com/pingdotgg/t3code/blob/111110658a40ece0694121e4a67208e11aba13d5/apps/server/src/orchestration-v2/Adapters/ClaudeAdapter.ts#L2733).

**V2.06 and V2.07.** Prototype a small local TypeScript helper in `packages/claude-helper/` under the Go adapter's supervision. Verify SDK and runtime compatibility before choosing its runtime. Keep the SDK and Claude CLI on the developer machine. The remote Bun service has no dependency on the user's CLI.

- Use private stdin and stdout with versioned messages. Go sends open, prompt, reply, interrupt and close operations with a correlation ID. The helper emits ready, request, progress, result and error frames. Keep diagnostic output separate. Treat helper exit as loss of live handles.
- Bind the approved directory, executable and instance-specific Claude configuration. Supply `sessionId` for a fresh identity or `resume` for an existing one. Verify the SDK's reported identity. Reject a missing transcript or mismatched home. Never guess the most recent session.
- Map `AskUserQuestion` to a structured question and an eligible tool callback to a single-use decision. Hold the callback locally and resolve it once. On cancellation or expired authority, decline or cancel through the SDK. Never enable a bypass mode to make remote approval work.
- Stream assistant and tool updates as filtered progress. Inspect the final result for success or failure. Test interruption before and after initialization, including a late result after disconnect.

## Evidence required before enabling controls

Use [T3's adapter contract](https://github.com/pingdotgg/t3code/blob/111110658a40ece0694121e4a67208e11aba13d5/packages/provider-testing/src/adapterContract.ts#L168) as a test design reference. Record independent sanitized examples from disposable projects for the installed versions. Keep provider fixtures local to the adapter tests and shared OpenConnect events in `packages/event-schema/fixtures/`. Exercise the translation in both directions through the Go journal and fake API.

| Task | Failure case | Required result |
| --- | --- | --- |
| V1.04 to V1.06 | Same title, two sessions, third unapproved project. Reconnect with a pending form. | Two distinct identities, no unauthorized content and one live request. |
| V1.14 to V1.17 | Answer locally during phone submission, disconnect during a managed launch, then detach. | Reject a stale reply. Reconcile creation before retry. External work continues. |
| V2.03 | Repeat native IDs across two instances. End a child run and drop the parent stream. | Isolate accounts, keep parent state uncertain and reject expired callbacks. |
| V2.04 to V2.05 | Codex returns start after completion, or another client holds the writer. | One run and one terminal transition, or a clear conflict without takeover. |
| V2.06 to V2.07 | [Imported Claude session](https://github.com/pingdotgg/t3code/blob/111110658a40ece0694121e4a67208e11aba13d5/apps/server/src/orchestration-v2/Adapters/ClaudeAdapter.test.ts#L1452), [wrong account home](https://github.com/pingdotgg/t3code/blob/111110658a40ece0694121e4a67208e11aba13d5/apps/server/src/orchestration-v2/Adapters/ClaudeAdapter.test.ts#L1613) and helper death during approval. | Resume only the selected identity. No fallback creation or automatic approval. |

Record exact versions, session origin, connection ownership, supported action, expected and observed evidence, and sanitized fixture path in `documentation/provider-matrix.md` during implementation. A passing replay test alone cannot establish live attachment or control.
