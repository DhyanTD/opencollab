# T3 Code Architecture: Deep Dive

> Historical notes. The [provider bridge implementation guide](../plan/PROVIDER_BRIDGE.md) traces T3 Code at `111110658a40` and supersedes the driver list, source paths and provider transport assumptions below. Use the [OpenConnect plan](../plan/IMPLEMENTATION_PLAN.md) for the actual stack and release order.

## What T3 Code Actually Is

T3 Code is **not** an API proxy. It's a **local orchestrator** that spawns CLI/SDK processes for each AI coding agent (Codex, Claude Code, Cursor Agent, Grok, OpenCode) as child processes, communicates with them via **JSON-RPC over stdio** (or SDK async iterators), and exposes a unified WebSocket-based UI on top.

## The Three-Layer Architecture

```
┌──────────────────────────────────┐
│  Browser/Mobile (React/Vite)     │  ← UI layer
│  WebSocket client (NDJSON-RPC)   │
└──────────┬───────────────────────┘
           │ ws://localhost:3773
┌──────────▼───────────────────────┐
│  apps/server (Node.js)           │  ← Orchestration layer
│  OrchestrationEngine (event-src) │
│  ProviderService + Adapters      │
│  Queue-backed workers            │
└──────────┬───────────────────────┘
           │ JSON-RPC over stdio / SDK iterators
┌──────────▼───────────────────────┐
│  Provider CLIs/SDKs              │  ← Provider layer
│  codex app-server / claude SDK   │
│  cursor agent / grok / opencode  │
└──────────────────────────────────┘
```

## How Provider Connections Work

### 5 Provider Drivers

Each provider uses a different protocol:

| Provider | Protocol | How it connects |
|----------|----------|----------------|
| **Codex (OpenAI)** | JSON-RPC over stdio | Spawns `codex app-server` binary, communicates via stdin/stdout NDJSON |
| **Claude (Anthropic)** | Claude Agent SDK | Calls `query()` from `@anthropic-ai/claude-agent-sdk`, gets `AsyncIterable<SDKMessage>` |
| **Cursor** | ACP over stdio | Spawns `agent` CLI, communicates via Agent Client Protocol over stdin/stdout |
| **Grok (xAI)** | ACP over stdio | Same ACP protocol as Cursor |
| **OpenCode** | SDK event stream | Uses `@opencode-ai/sdk` event streaming |

### Driver/Instance Pattern

- `ProviderDriver<Config, R>` is a factory that creates `ProviderInstance` objects
- Each `ProviderInstance` captures: `adapter` (session/turn ops), `snapshot` (status/auth/models), `textGeneration` (title generation)
- `ProviderService` is the cross-provider facade that routes `startSession`, `sendTurn`, `interruptTurn`, `respondToRequest`, `stopSession` to the correct adapter

### Authentication

T3 Code does NOT manage API keys directly. Each provider CLI/SDK handles its own auth. T3 Code probes auth status (e.g., Codex `account/read`, Claude SDK init) and forwards environment variables like `OPENAI_API_KEY` or `ANTHROPIC_API_KEY` to provider instances.

### Key Files

| Area | File |
|------|------|
| Driver SPI | `apps/server/src/provider/ProviderDriver.ts` |
| Built-in drivers | `apps/server/src/provider/builtInDrivers.ts` |
| Codex driver | `apps/server/src/provider/Drivers/CodexDriver.ts` |
| Claude driver | `apps/server/src/provider/Drivers/ClaudeDriver.ts` |
| Cursor driver | `apps/server/src/provider/Drivers/CursorDriver.ts` |
| Grok driver | `apps/server/src/provider/Drivers/GrokDriver.ts` |
| OpenCode driver | `apps/server/src/provider/Drivers/OpenCodeDriver.ts` |
| Codex session runtime | `apps/server/src/provider/Layers/CodexSessionRuntime.ts` |
| Codex adapter | `apps/server/src/provider/Layers/CodexAdapter.ts` |
| Claude adapter | `apps/server/src/provider/Layers/ClaudeAdapter.ts` |
| Cursor adapter | `apps/server/src/provider/Layers/CursorAdapter.ts` |
| ACP session runtime | `apps/server/src/provider/acp/AcpSessionRuntime.ts` |
| OpenCode runtime | `apps/server/src/provider/opencodeRuntime.ts` |
| Provider service | `apps/server/src/provider/Services/ProviderService.ts` |
| Provider registry | `apps/server/src/provider/Services/ProviderRegistry.ts` |
| Session directory | `apps/server/src/provider/Services/ProviderSessionDirectory.ts` |
| Codex RPC client | `packages/effect-codex-app-server/src/client.ts` |
| Codex protocol | `packages/effect-codex-app-server/src/protocol.ts` |
| ACP client | `packages/effect-acp/src/client.ts` |

## How the UI Triggers Requests

### Complete Message Flow

```
1. User types message in ChatComposer
2. startThreadTurn command is invoked with { threadId, message, modelSelection }
3. dispatch({ type: "thread.turn.start", ... }) sends NDJSON-RPC over WebSocket
4. Server ws.ts handler receives, authorizes (scope-based), normalizes
5. OrchestrationEngine.dispatch() persists command as event (event sourcing)
6. ProviderCommandReactor reacts to the event
7. ProviderService.sendTurn() routes to correct adapter
8. e.g., CodexAdapter → CodexSessionRuntime → CodexAppServerClient.request("turn/start")
9. JSON-RPC written to codex process stdin
10. Codex processes, emits notifications on stdout
11. ProviderRuntimeIngestion converts provider events → orchestration events
12. OrchestrationEngine projects events, emits domain events
13. Server pushes via ServerPushBus on "orchestration.domainEvent" channel
14. Client receives via subscribeThread stream
15. threadReducer applies events to thread state
16. React components re-render via useAtomValue()
```

### Visual Sequence

```
┌─────────┐     ┌──────────┐     ┌──────────────┐     ┌───────────────┐     ┌────────────┐
│ Browser  │────▶│ WebSocket│────▶│ ws.ts RPC    │────▶│ Orchestration │────▶│ Provider   │
│ UI       │     │ (NDJSON) │     │ Handlers     │     │ Engine        │     │ Service    │
└─────────┘     └──────────┘     └──────────────┘     └───────────────┘     └─────┬──────┘
     ▲                                                                            │
     │                                                                            ▼
     │                                                                     ┌──────────────┐
     │                                                                     │ Provider     │
     │                                                                     │ Adapter      │
     │                                                                     │ (Codex/etc)  │
     │                                                                     └──────┬───────┘
     │                                                                            │
     │                                                                            ▼
     │                                                                     ┌──────────────┐
     │                                                                     │ CLI/SDK      │
     │                                                                     │ Process      │
     │                                                                     │ (stdio)      │
     │                                                                     └──────────────┘
     │
     │  ◀── Push events flow back up the chain ──
```

### Key Files

| Area | File |
|------|------|
| WebSocket server | `apps/server/src/ws.ts` |
| Orchestration engine | `apps/server/src/orchestration/Services/OrchestrationEngine.ts` |
| Provider command reactor | `apps/server/src/orchestration/Layers/ProviderCommandReactor.ts` |
| Runtime ingestion | `apps/server/src/orchestration/Layers/ProviderRuntimeIngestion.ts` |
| Checkpoint reactor | `apps/server/src/orchestration/Layers/CheckpointReactor.ts` |
| RPC contracts | `packages/contracts/src/rpc.ts` |
| Orchestration contracts | `packages/contracts/src/orchestration.ts` |
| Client commands | `packages/client-runtime/src/operations/commands.ts` |
| Thread commands | `packages/client-runtime/src/state/threadCommands.ts` |
| Thread reducer | `packages/client-runtime/src/state/threadReducer.ts` |

## WebSocket Protocol

### Wire Format

NDJSON-RPC 2.0 (newline-delimited JSON):

```json
// Request
{"jsonrpc":"2.0","method":"orchestration.dispatchCommand","params":{...},"id":"1"}

// Response
{"jsonrpc":"2.0","result":{...},"id":"1"}

// Push event
{"channel":"orchestration.domainEvent","sequence":42,"data":{...}}
```

### Push Channels

| Channel | Purpose |
|---------|---------|
| `server.welcome` | Initial state hydration on connect |
| `server.configUpdated` | Server config changes |
| `terminal.event` | Terminal I/O events |
| `orchestration.domainEvent` | Thread/conversation state updates |

### Authentication

- **WebSocket tickets** — short-lived tokens issued via `POST /api/auth/websocket-ticket`
- **Session cookies** — browser-based auth after pairing
- **Bearer tokens** — for API/CLI clients
- **DPoP-bound tokens** — for relay connections (proof-of-possession)

### RPC Method Namespaces (~60 methods)

| Namespace | Methods | Purpose |
|-----------|---------|---------|
| `orchestration.*` | `dispatchCommand`, `getTurnDiff`, `subscribeShell`, `subscribeThread` | Thread/conversation orchestration |
| `projects.*` | `listEntries`, `readFile`, `searchEntries`, `writeFile` | Workspace file operations |
| `terminal.*` | `open`, `attach`, `write`, `resize`, `close` | PTY terminal management |
| `preview.*` | `open`, `navigate`, `resize`, `close` | Browser preview management |
| `vcs.*` | `pull`, `refreshStatus`, `createWorktree`, `switchRef` | Git/VCS operations |
| `server.*` | `getConfig`, `refreshProviders`, `getSettings`, `updateSettings` | Server configuration |
| `cloud.*` | `getRelayClientStatus`, `installRelayClient` | T3 Connect relay |

### Authorization

Every RPC method has a required scope. Scopes include: `orchestration:read`, `orchestration:operate`, `terminal:operate`, `review:write`, `access:read`, `access:write`, `relay:read`, `relay:write`.

### Key Files

| Area | File |
|------|------|
| Protocol contracts | `packages/contracts/src/rpc.ts` |
| Auth service | `apps/server/src/auth/EnvironmentAuth.ts` |
| Session store | `apps/server/src/auth/SessionStore.ts` |
| WebSocket RPC client | `packages/client-runtime/src/rpc/session.ts` |
| RPC protocol | `packages/client-runtime/src/rpc/protocol.ts` |

## State Management

### Client-Side Hybrid Approach

- **Primary:** Effect Atom system (`@effect/atom-react`) — reactive atoms with TTL, SWR caching, auto-disposal
- **Secondary:** Zustand stores for UI-only state (composer drafts, panel layout, terminal UI)

### Subscription Pattern

```
Server WebSocket
  → Effect Stream (subscribeShell / subscribeThread)
    → SubscriptionRef (reactive mutable state)
      → Atom family (parameterized by environment/thread key)
        → useAtomValue() in React components
```

### Key Atom Families

| Atom | Purpose |
|------|---------|
| `environmentSession.initialConfigAtom(environmentId)` | Server config per environment |
| `environmentThreads.stateAtom(environmentId, threadId)` | Full thread state |
| `environmentShell.stateAtom(environmentId)` | Shell snapshot (all projects + thread summaries) |
| `environmentShellSummaryAtom` | Derived sidebar view |
| `environmentCatalog.catalogValueAtom` | Environment connection catalog |

### Key Files

| Area | File |
|------|------|
| Connection runtime | `apps/web/src/connection/runtime.ts` |
| Connection platform | `apps/web/src/connection/platform.ts` |
| Connection layer | `packages/client-runtime/src/connection/layer.ts` |
| Connection supervisor | `packages/client-runtime/src/connection/supervisor.ts` |
| Shell state | `packages/client-runtime/src/state/shell.ts` |
| Thread state | `packages/client-runtime/src/state/threads.ts` |
| Session state | `packages/client-runtime/src/state/session.ts` |
| Atom registry | `apps/web/src/rpc/atomRegistry.ts` |
| useAtomCommand hook | `apps/web/src/state/use-atom-command.ts` |

## Streaming Response Handling

### Server → Client Streaming

1. **Shell subscription** (`orchestration.subscribeShell`) — project/thread list updates
2. **Thread subscription** (`orchestration.subscribeThread`) — per-thread conversation events
3. **Content deltas** — `content.delta` provider runtime events with `streamKind` (assistant_text, reasoning_text, command_output, etc.)

### Resilience

- Durable subscriptions auto-reconnect on session change
- Transport failures logged, subscription waits for next session
- Sequence-based deduplication (skips events with `sequence <= lastSequence`)
- Local cache persistence (debounced at 500ms) for offline resilience

### Conversation Rendering

The UI renders a unified **timeline** mixing three entry types:

```typescript
type TimelineEntry =
  | { kind: "message"; message: ChatMessage }      // User/assistant/system messages
  | { kind: "proposed-plan"; proposedPlan }          // AI-generated plans
  | { kind: "work"; entry: WorkLogEntry }            // Tool calls, activities
```

Work log entries are derived from `OrchestrationThreadActivity` events with tool lifecycle collapsing (consecutive updates to the same tool call are merged).

### Key Files

| Area | File |
|------|------|
| Provider runtime events | `packages/contracts/src/providerRuntime.ts` |
| Session logic | `apps/web/src/session-logic.ts` |
| Messages timeline | `apps/web/src/components/chat/MessagesTimeline.tsx` |
| Chat view | `apps/web/src/components/ChatView.tsx` |

## Provider Runtime Events

48+ event types covering the full provider lifecycle:

| Category | Event Types |
|----------|-------------|
| **Session** | `session.started`, `session.configured`, `session.state.changed`, `session.exited` |
| **Thread** | `thread.started`, `thread.state.changed`, `thread.token-usage.updated` |
| **Turn** | `turn.started`, `turn.completed`, `turn.aborted`, `turn.plan.updated`, `turn.diff.updated` |
| **Item** | `item.started`, `item.updated`, `item.completed` (tool calls, file changes) |
| **Content** | `content.delta` with `streamKind` (assistant_text, reasoning_text, command_output) |
| **Approval** | `request.opened`, `request.resolved`, `user-input.requested`, `user-input.resolved` |

### Raw Event Sources

```typescript
type RuntimeEventRawSource =
  | "codex.app-server.notification"
  | "codex.app-server.request"
  | "codex.eventmsg"
  | "claude.sdk.message"
  | "claude.sdk.permission"
  | "codex.sdk.thread-event"
  | "opencode.sdk.event"
  | "acp.jsonrpc"
  | `acp.${string}.extension`
```

## Multi-Provider Session Management

### Provider Instance Model

Each `ServerProvider` includes:
- `instanceId` — user-defined slug (e.g., `codex_personal`)
- `driver` — driver kind (codex, claudeAgent, cursor, grok, opencode)
- `displayName`, `accentColor`, `badgeLabel`
- `status` — ready/warning/error/disabled
- `auth` — authenticated/unauthenticated
- `models`, `slashCommands`, `skills`
- `versionAdvisory`, `updateState`

### Thread-Provider Binding

Each `OrchestrationThread` carries a `modelSelection: ModelSelection` with `instanceId` + `model`. Once started, some providers lock the thread (cannot change provider mid-conversation).

### Environment Multi-Tenancy

Multiple environments can be connected simultaneously:
- Primary local
- Desktop-local secondaries
- Remote/SSH
- Cloud relay

Each environment has its own `EnvironmentSupervisor`, `RpcSession`, and independent state atoms keyed by `environmentId` + `threadId`.

---

## Implementation Plan: Building a Similar App

### Phase 1: Foundation (Weeks 1-2)

#### 1.1 Project Scaffolding

- Set up pnpm monorepo with workspace packages
- Create `packages/contracts` (shared schemas/types)
- Create `packages/shared` (runtime utilities)
- Create `apps/server` (Node.js backend)
- Create `apps/web` (React frontend)
- Set up TypeScript, ESLint, testing framework

#### 1.2 Core Contracts

- Define WebSocket protocol schemas (request/response/push event types)
- Define provider event types (session, turn, item, content delta, approval)
- Define orchestration command/event types
- Define model/session/thread types

### Phase 2: Server Core (Weeks 3-5)

#### 2.1 HTTP + WebSocket Server

- Set up Node.js HTTP server (Express or Effect platform)
- Implement WebSocket upgrade handler with authentication
- Implement JSON-RPC message parsing and routing
- Set up push event bus for streaming updates to clients

#### 2.2 Provider Abstraction Layer

- Define `ProviderDriver` interface and `ProviderInstance` shape
- Implement `ProviderService` cross-provider facade
- Implement `ProviderAdapterRegistry` for instance-to-adapter routing
- Implement `ProviderSessionDirectory` for session lifecycle management

#### 2.3 First Provider: Codex-style (JSON-RPC over stdio)

- Implement `ChildProcessSpawner` for spawning CLI binaries
- Implement JSON-RPC protocol layer over stdin/stdout
- Implement typed client with request/notify/handle methods
- Implement session lifecycle (spawn → initialize → thread/start → turn/start → close)
- Translate provider-native events to canonical `ProviderRuntimeEvent` types

### Phase 3: Orchestration Engine (Weeks 5-7)

#### 3.1 Event Sourcing Foundation

- Implement command dispatch with validation
- Implement event persistence (SQLite or in-memory)
- Implement event projection into read models
- Implement domain event streaming to connected clients

#### 3.2 Background Workers

- Implement `ProviderRuntimeIngestion` — consumes provider streams, emits orchestration events
- Implement `ProviderCommandReactor` — routes turn-start commands to provider sessions
- Implement `CheckpointReactor` — git checkpoint management (optional)

### Phase 4: Web Client (Weeks 7-10)

#### 4.1 WebSocket Client

- Implement connection manager with state machine (connecting → open → reconnecting → closed)
- Implement request/response correlation
- Implement push event subscription and caching
- Implement reconnection with exponential backoff

#### 4.2 State Management

- Set up reactive state system (Zustand, Jotai, or Effect atoms)
- Implement shell/project subscription (sidebar data)
- Implement thread detail subscription (conversation data)
- Implement thread reducer for applying events to state

#### 4.3 UI Components

- Implement chat composer (message input with attachments)
- Implement message timeline (virtualized list with streaming)
- Implement work log/activity rendering
- Implement approval request/response UI
- Implement provider/model picker
- Implement terminal panel (optional, via xterm.js)

### Phase 5: Additional Providers (Weeks 10-13)

#### 5.1 ACP-based Providers (Cursor, Grok)

- Implement ACP protocol client over stdio
- Implement ACP session lifecycle (initialize → session/new → session/prompt)
- Implement Cursor/Grok adapters with ACP extensions

#### 5.2 SDK-based Providers (Claude, OpenCode)

- Implement Claude Agent SDK integration (async iterable pattern)
- Implement OpenCode SDK event stream integration
- Implement adapters translating SDK-specific events to canonical types

### Phase 6: Polish and Production (Weeks 13-16)

#### 6.1 Authentication

- Implement session-based auth (pairing tokens, session cookies)
- Implement WebSocket ticket system
- Implement scope-based authorization per RPC method

#### 6.2 Persistence

- Implement SQLite persistence for events, sessions, settings
- Implement offline resilience (local caching, reconnection replay)

#### 6.3 Remote Access (Optional)

- Implement Cloudflare Tunnel integration for remote access
- Implement relay infrastructure for mobile/desktop → server connectivity

## Technology Choices

| Component | T3 Code Uses | Alternatives |
|-----------|-------------|--------------|
| Runtime framework | Effect (heavy) | Plain TypeScript, fp-ts |
| State management | Effect Atoms + Zustand | Zustand, Jotai, Redux, Valtio |
| Routing | TanStack Router | React Router, Next.js |
| Styling | Tailwind CSS | CSS Modules, styled-components |
| Testing | Vitest + MSW | Jest, Playwright |
| Build | Vite+ (vp CLI) | Vite, Turborepo, Nx |
| Schema validation | Effect Schema | Zod, ArkType, Valibot |
| WebSocket RPC | Effect RPC (built-in) | socket.io, ws + custom RPC |
| Database | SQLite (better-sqlite3) | PostgreSQL, Drizzle, Prisma |
| Process spawning | node-pty + child_process | Same |
| Terminal | xterm.js | Same |
| Editor | Lexical | ProseMirror, Slate, TipTap |

## Minimum Viable Product Scope

For an MVP, focus on:

1. **Single provider** (e.g., Claude via SDK or a simple CLI wrapper)
2. **Basic WebSocket RPC** (start session, send message, receive stream, stop session)
3. **Simple React UI** (chat interface with streaming text)
4. **No event sourcing** — direct request/response with streaming push events
5. **No persistence** — in-memory state only
6. **No auth** — localhost only

This gets you a working prototype in ~4-6 weeks with a small team.

## Project Structure Reference

```
t3code/
├── apps/
│   ├── server/          # Node.js WebSocket server
│   │   └── src/
│   │       ├── bin.ts                    # CLI entry point
│   │       ├── ws.ts                     # WebSocket RPC handlers
│   │       ├── server.ts                 # Layer composition
│   │       ├── orchestration/            # Event sourcing engine
│   │       │   ├── Services/             # OrchestrationEngine
│   │       │   └── Layers/               # Reactors (Provider, Checkpoint, etc.)
│   │       ├── provider/                 # Provider abstraction
│   │       │   ├── Drivers/              # Codex, Claude, Cursor, Grok, OpenCode
│   │       │   ├── Layers/               # Adapters, session runtimes
│   │       │   ├── Services/             # ProviderService, Registry, SessionDirectory
│   │       │   └── acp/                  # ACP protocol support
│   │       ├── auth/                     # Authentication
│   │       ├── terminal/                 # PTY management
│   │       └── mcp/                      # Model Context Protocol
│   ├── web/             # React/Vite UI
│   │   └── src/
│   │       ├── connection/               # WebSocket connection management
│   │       ├── rpc/                      # RPC client + atom registry
│   │       ├── state/                    # Client state (atoms + Zustand)
│   │       ├── components/               # UI components
│   │       └── session-logic.ts          # Session/event rendering logic
│   ├── desktop/         # Electron shell
│   ├── mobile/          # React Native (Expo)
│   └── marketing/       # Astro landing page
├── packages/
│   ├── contracts/       # Shared Effect schemas (no runtime logic)
│   ├── shared/          # Shared runtime utilities
│   ├── client-runtime/  # Shared web/mobile runtime
│   ├── effect-acp/      # ACP protocol client/agent
│   ├── effect-codex-app-server/  # Codex JSON-RPC client
│   ├── ssh/             # SSH utilities
│   └── tailscale/       # Tailscale endpoint discovery
└── infra/
    └── relay/           # Cloudflare Worker relay infrastructure
```
