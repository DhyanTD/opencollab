# V4 · Distribution and integrations

[Implementation guide](IMPLEMENTATION_PLAN.md) · [V3 workflows](V3_WORKFLOWS.md)

**Release test.** A second operator starts a clean self-hosted installation, connects a machine, upgrades and restores a backup. A developer uses a scoped integration, answers a session on both native platforms and verifies revocation across clients. An organization can enforce sign-in and extension policy. The same build must pass the managed configuration checks.

V1 already established two hosting modes, Google login and responsive web access. V4 adds repeatable operations and new clients. A standalone desktop application is outside this release.

## Integration boundaries

```mermaid
flowchart TD
    Mobile["Android and iOS"] --> Public["Versioned public API"]
    CLI["CLI and VS Code"] --> SDK["TypeScript SDK"]
    SDK --> Public
    MCP["MCP server"] --> Public
    Plugin["Approved plugin"] --> Public
    Public --> Policy["Identity, scope and organization policy"]
    Policy --> Services["Existing session and workflow services"]
    Services --> Outbox["Delivery outbox"]
    Outbox --> Hook["Authorized webhook destination"]
```

All integrations call the same access checks as the dashboard. Each request has an installation, workspace, credential, acting identity, scope and target. A machine credential remains separate. Expose no general shell, arbitrary file access or direct database interface.

| Proposed path | Responsibility |
| --- | --- |
| `docker/`, `ops/` and `documentation/operations/` | Local example configuration, prerequisites, compatibility matrix, backup manifests, restore and upgrade procedures. |
| `apps/api/src/public/`, `packages/sdk/` and `apps/mcp/` | Public schema, compatibility fixtures, client library and scoped tool provider. |
| `apps/api/src/integrations/` and `workers/delivery/` | Credentials, subscriptions, retries, delivery records and revocation. |
| `apps/android/` and `apps/ios/` | Native clients. Propose Kotlin with Compose and Swift with SwiftUI. Share wire fixtures and acceptance cases. |
| `apps/api/src/organizations/` and `apps/web/app/organization/` | Identity configuration, policy editor, access audit and support diagnostics. |
| `apps/api/src/marketplace/` and `apps/web/app/marketplace/` | Plugin catalogue, version review, installation consent, removal and incident handling. |
| `services/bridge/cmd/` and `apps/vscode/` | Operator CLI and editor client. Share Go runtime packages with the bridge and API types with the SDK. |

## Operations and recovery

Treat an installation as a separate trust boundary. Keep application builds common across hosting modes and supply configuration at runtime. Run operator procedures first against synthetic data. Deployment, migration generation and publishing require the designated human operators.

1. **Preflight.** Validate public origin, Google callback, TLS termination, WebSocket forwarding, database connectivity, signing key references, push delivery, storage capacity and optional TURN settings. Fail with field names and sanitized reasons. Have an operator perform a real login and pair a disposable machine.
2. **Readiness.** Expose minimal liveness and readiness endpoints. Readiness checks expected schema compatibility and required dependencies. Start workers only after compatibility checks. Keep optional feature outages visible without disclosing secrets.
3. **Backup.** Capture a consistent PostgreSQL snapshot, retained artifact objects, access policies, deletion markers and a manifest with build, schema, time and object checksums. Keep keys in separately protected recovery storage. Set backup expiry and record the latest deletion checkpoint independently of the snapshot.
4. **Upgrade.** Inventory clients and bridges, review the compatibility window, test a restored copy and confirm Dhyan's migration prerequisites. Drain new dispatch and reconcile outstanding effects before the operator changes versions. Reject incompatible clients with the required version and preserve a read-only diagnostic path.
5. **Restore.** Disable outbound side effects in an isolated environment. Verify the manifest and replay subsequent deletions and revocations before allowing reads. If the current deletion ledger cannot be established, keep affected content unavailable. Invalidate browser and device sessions as required. Reconcile provider journals and previously delivered webhooks before re-enabling workers.
6. **Rollback.** Use the prior application build only if it supports the current schema. Otherwise keep dispatch paused and follow the tested recovery procedure. Never replay a restored pending command as proof that it was unsent. Record observed data loss window, restore time and unresolved operations.

For managed installations, repeat tenant isolation checks across processes. Route commands to the API process holding the current machine connection using an expiring registry. Simulate an API node crash. A new generation fences the previous route. Durable work and acknowledgements stay in PostgreSQL.

## Public API, SDK, webhooks and MCP

### Contracts and storage

Keep public routes under `/public/v1`. Map them to the existing services. Version the published schema independently of the product release. Add a compatibility test against the previous supported SDK before deprecating a field.

| Surface | Minimal contract and test |
| --- | --- |
| `GET /sessions`, `GET /sessions/{id}`, `GET /sessions/{id}/events` | Cursor paging and field-level scopes. A summary token cannot fetch transcript text. Reject stale cursors with instructions to resync. |
| `POST /sessions/{id}/commands`, `GET /commands/{id}` | Forward typed, authorized intents with the same stable ID. No automatic retry after ambiguous submission. Poll status using a read scope. |
| `GET /executions/{id}`, `GET /executions/{id}/usage` | Scope execution, artifacts and usage independently. Omit unauthorized project details from aggregates. |
| `POST /subscriptions`, `GET /subscriptions/{id}/deliveries`, `DELETE /subscriptions/{id}` | Validate owner, event types, endpoint and content scope. Revoke queued work when the destination is disabled. |
| `POST /credentials`, `POST /credentials/{id}/rotate`, `DELETE /credentials/{id}` | Use authenticated management routes under `/v1`. Show secret material only at issuance. Revoke or expire the previous credential and audit the actor. |

Define integration clients, credential verifiers, grants and subscription records by workspace and owner. Persist key references separately from subscription metadata. Give every delivery a unique subscription and event pair, attempt count, next attempt time, last response class and terminal state. Keep payload construction permission-aware at send time.

Publish read-only scopes first, such as `sessions:read`, `history:read` and `workflows:read`. Require separate command scope and current control. Token permissions can only reduce the actor's effective rights. Return structured error codes, correlation IDs, pagination and rate-limit guidance. Log no credentials.

### Example delivery

```json
{
  "version": 1,
  "eventId": "evt_104",
  "deliveryId": "delivery_22",
  "type": "QuestionOpened",
  "sessionId": "A",
  "requestId": "req_17",
  "occurredAt": "2026-12-30T10:00:00Z"
}
```

```mermaid
sequenceDiagram
    participant A as API
    participant D as Outbox
    participant W as Worker
    participant R as Receiver
    A->>D: Commit event and intent
    W->>D: Claim delivery
    W->>W: Recheck scope and destination
    W->>R: Signed delivery with stable ID
    alt Receiver confirms
        R-->>W: Successful response
        W->>D: Mark delivered
    else Timeout or rate limit
        W->>D: Schedule bounded retry
    end
```

- **Webhook receiver.** Document signature verification with a maintained library, key rotation, timestamp freshness and delivery ID deduplication. An acknowledgement can be lost after the receiver acts. Repeat the same logical delivery ID on retry.
- **Delivery worker.** Require validated HTTPS destinations, block private, loopback, link-local and metadata destinations by default, check resolved addresses at connection time and refuse redirects. Bound body size and timeout. Retry transient errors and rate limits with backoff. Disable permanent failures after a documented threshold. Require explicit redelivery after exhaustion.
- **SDK.** Generate or validate typed models against the public schema. Provide cursor iteration, cancellation, typed errors, idempotent submission and receipt lookup. Ship a small example that lists waiting sessions and reads one authorized summary. Test against a fixture server and a local real API.
- **MCP.** Start with `list_waiting_sessions` and `get_session_summary`. Return the same permitted fields as the read API. Keep the client bound to an installation and workspace. Treat tool results as untrusted text. Prove that a read credential cannot invoke a mutation or retrieve a raw transcript.

## Native clients, editor and CLI

Both phone apps implement the same inbox, project and machine picker, recent filtered history, question replies, follow-ups, one-time permission decisions, interrupt, resume, managed creation and workflow reviews. Keep control status, request identity and scope visible. The platform-specific apps share acceptance fixtures with the responsive web client.

| Journey | Android and iOS behavior | Failure test |
| --- | --- | --- |
| Sign in | Choose managed or self-hosted origin. Use system-browser authorization with PKCE and verified return links. Store credentials in platform-protected storage. | Wrong origin, stale callback or expired grant cannot complete login. |
| Open push | Bind FCM or APNs registration to installation, account and device. Deep-link with opaque IDs. Fetch current authority and request state. | An old notification after logout or transfer reveals no content and cannot approve. |
| Reconnect | Resume from a cursor. On invalid cursor fetch a snapshot. Keep drafts isolated by account, session and request. | Airplane mode after submission leads to receipt lookup. No automatic repeat. |
| Approve | Show exact operation, project, provider and live policy. Require explicit confirmation. | A local resolution or changed scope invalidates the screen. |
| Lose access | Revoke tokens, push association and private cache. On return from background recheck grants before showing retained content. | Switch accounts on one device and verify no prior inbox, notification or draft remains. |

The CLI should expose `pair`, `start`, `status`, `doctor`, `sessions list`, `sessions show` and explicit typed actions. Require explicit targets for mutations. Provide redacted machine-readable output and stable exit codes for unavailable, unsupported, denied and uncertain outcomes. Keep credentials out of shell arguments and shell history. Status and diagnostics must never launch an agent.

The VS Code extension uses the SDK for account selection, explicit workspace binding, a session tree, read-only review and typed actions. Require workspace trust for controls. A repository setting cannot silently change the endpoint or bind a machine. In a multi-root editor window, display the chosen project next to Send. Recheck control after extension host restart.

## Enterprise identity and plugin marketplace

### Organization policy

Add organizations, verified identity connections, membership mappings, policy versions and audit entries. Map an external identity by issuer and subject. Do not merge accounts on email alone. Start with OIDC-based enterprise sign-in and evaluate SAML with a real customer identity provider before choosing a second protocol. Keep V1 Google login for installations that permit it.

Under `/v1/organizations/{id}`, expose `/identity-connections`, `/policy` and `/audit`. Test identity settings with a separate administrator before enforcement. Keep an operator recovery procedure for a broken configuration. A stricter organization rule can reduce retention, disable sharing, require an approved provider or block plugins. A local bridge denial always wins.

Record `PolicyChanged` and `MembershipRevoked`. Invalidate active sessions, grants, pending commands and integration access as appropriate. A delayed worker must use the current policy. Test role removal while a workflow waits and a delivery is queued.

### Marketplace lifecycle

1. A publisher submits a manifest with immutable version, origin, compatibility range, named scopes, data destinations, support contact and artifact identity. Keep publisher, plugin, version, review, installation, grant and revocation records separate.
2. Review a sample integration that receives a scoped event and links to a summary. Start with externally hosted integrations using public contracts. Do not execute arbitrary publisher code inside the API or bridge.
3. An administrator inspects the requested data, target workspaces and destinations. Require explicit approval and issue a restricted installation credential. An update that broadens access needs new consent. A removed version cannot silently reinstall.
4. List approved versions at `GET /v1/plugins`, submit a version at `POST /v1/plugins/{id}/versions` and manage installations at `/v1/workspaces/{id}/plugins`. Record `PluginInstalled`, `PluginSuspended` and `PluginRemoved`.
5. On uninstall or emergency suspension revoke access, disable delivery, clear pending jobs and show remaining external data obligations. Verify that an old credential and outstanding webhook retry both fail. Document what an external recipient may already have stored.

## Pull request backlog

| ID | Depends on | Change and proof |
| --- | --- | --- |
| V4.01 | V3.14 | Define configuration schema, local packaging and readiness checks. Validate both hosting profiles with the same build. |
| V4.02 | V4.01 | Add backup manifest and restore verification. Prove a corrupt object or missing deletion ledger stops recovery safely. |
| V4.03 | V4.02 | Write upgrade and rollback runbooks. Have a second operator rehearse a compatible upgrade and blocked rollback. |
| V4.04 | V4.01 | Exercise managed multi-process routing and isolation. Fail the API node holding a bridge connection and fence its stale route. |
| V4.05 | V3.14 | Define integration identities, scopes, rotation, audit and rate limits. Reject a revoked token on a live connection. |
| V4.06 | V4.05 | Publish read schema, pagination and scoped session and workflow routes. Compare authorized and hidden responses. |
| V4.07 | V4.06 | Expose eligible typed mutations and status lookup. Repeat an intent across a timeout and verify one effect. |
| V4.08 | V4.07 | Release-candidate SDK, example client and compatibility suite. Exercise the previous schema fixture against the new server. |
| V4.09 | V4.05 | Implement destination checks, subscriptions and outbox fan-out. Test forbidden destinations, private fields and revoked grants. |
| V4.10 | V4.09 | Add signed delivery, bounded retry, rotation and manual redelivery. Lose an acknowledgement after the receiver accepts. |
| V4.11 | V4.06 | Implement read-only MCP tools. Demonstrate filtered summary access and denied writes from an independent client. |
| V4.12 | V4.07 | Expand the Go CLI with explicit target selection and diagnostics. Test noninteractive errors and secret-free output. |
| V4.13 | V4.08 | Add the VS Code client, multi-root binding and review controls. Reject workspace-driven endpoint changes. |
| V4.14 | V4.07 | Define native auth, push and deep-link contracts. Add shared lifecycle fixtures for both platforms. |
| V4.15 | V4.14 | Build Android login, inbox, history and FCM integration. Test process death and notification access loss. |
| V4.16 | V4.15 | Add Android controls, workflow review, accessibility and reconnect tests on a real device. |
| V4.17 | V4.14 | Build iOS login, inbox, history and APNs integration. Test cold starts, account switch and revoked links. |
| V4.18 | V4.17 | Add iOS controls, workflow review, accessibility and network-switch tests on a real device. |
| V4.19 | V4.05 | Add organization identity configuration, test login and recovery. Verify account collision handling. |
| V4.20 | V4.19 | Enforce organization policy across API, bridge, workers and existing grants. Test a policy change during a live session. |
| V4.21 | V4.08, V4.20 | Add plugin manifest validation, publisher review and catalogue. Reject incompatible versions and undeclared destinations. |
| V4.22 | V4.21, V4.10 | Add installation, consent, version upgrade, uninstall and suspension. Prove queued deliveries stop after revocation. |
| V4.23 | V4.03, V4.04, V4.11, V4.12, V4.13, V4.16, V4.18, V4.22 | Run full operator and client compatibility drills. Publish documentation and redacted release evidence for operator review. |

## Release checklist

- [ ] **V4-01.** A second operator can install, pair, upgrade and restore from documentation. Old credentials, deleted content and pending effects stay reconciled.
- [ ] **V4-02.** An external developer can use the API, SDK, webhook and MCP examples without database access. A revoked integration loses access everywhere.
- [ ] **V4-03.** Android and iOS each pass the original three-session demonstration, notification, accessibility, ownership and network loss cases.
- [ ] **V4-04.** CLI and VS Code show the same session identity and outcome as the web client. Neither sends to an ambiguous target.
- [ ] **V4-05.** Enterprise sign-in and policy enforcement pass a lockout recovery test, identity collision test and live removal of an active user.
- [ ] **V4-06.** A sample plugin passes review, installation and upgrade. Added permissions require consent. Emergency suspension prevents further reads and deliveries.

Reference checks for implementation include [native OAuth](https://datatracker.ietf.org/doc/html/rfc8252), [MCP architecture](https://modelcontextprotocol.io/docs/learn/architecture) and [OWASP guidance on outbound requests](https://cheatsheetseries.owasp.org/cheatsheets/Server_Side_Request_Forgery_Prevention_Cheat_Sheet.html).
