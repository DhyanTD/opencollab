# V3 · Workflow orchestration and observability

[Implementation guide](IMPLEMENTATION_PLAN.md) · [V2 collaboration](V2_COLLABORATION.md) · [V4 distribution](V4_DISTRIBUTION.md)

**Release test.** Design the same change in the visual editor, as a YAML or JSON file and through a reviewed natural-language draft. After review and correction, each method must produce the same validated dependencies and permissions. Fail a test, restart the coordinator and retry the failed branch. Verify that the independent successful branch stays complete and review waits for fresh evidence.

## One definition, three editors

```mermaid
flowchart TD
    Visual["Visual editor and templates"] --> Draft["Workflow draft"]
    File["YAML or JSON import"] --> Draft
    Natural["Reviewed natural-language proposal"] --> Draft
    Draft --> Validate["Validate graph and permissions"]
    Validate --> Version["Immutable published version"]
    Version --> Run["Explicit execution request"]
    Run --> Scheduler["Coordinator"]
    Scheduler --> Commands["Authorized session commands"]
    Scheduler --> Review["Human decision"]
```

| Proposed path | Responsibility |
| --- | --- |
| `packages/workflow-schema/` | Versioned definition, strict parser, canonical JSON, compatibility fixtures and validation errors. |
| `apps/web/app/workflows/` | Template catalogue, graph and accessible list editors, text import, proposal review, dry run and publication. |
| `apps/api/src/workflows/` | Scoped drafts, version history, validation, routing, approval authorization and execution queries. |
| `apps/api/src/workers/coordinator/` | Durable ready queue, step claims, attempt reconciliation, bounded retries and cancellation. |
| `apps/web/app/executions/[id]/` | Live graph, step detail, receipts, artifacts, costs and recovery actions. |
| `packages/event-schema/fixtures/v3/` | Duplicate completion, changed dependency, lease timeout, machine loss and expired approval fixtures. |

A draft can be incomplete. A valid graph must be acyclic and every step must be reachable from an entry step. A published definition is immutable and identifies project aliases and required capabilities. Execution binds those aliases to authorized projects and pins the template version, relevant input revisions, actor and spending limits. Editing a template never changes ongoing work.

### Worked example

The owner wants an API change and a matching web change. The two projects have isolated working directories. If they share writable files, serialize the writers or require separate worktrees.

```json
{
  "schemaVersion": 1,
  "name": "Order filter change",
  "projects": ["api", "web"],
  "steps": [
    {"id":"contract","kind":"approval","needs":[],"subject":"input.contract"},
    {"id":"backend","kind":"agent","needs":["contract"],"project":"api","task":"Implement the agreed filter","requires":["prompt"],"maxAttempts":2},
    {"id":"frontend","kind":"agent","needs":["contract"],"project":"web","task":"Update the filter controls","requires":["prompt"],"maxAttempts":2},
    {"id":"test","kind":"agent","needs":["backend","frontend"],"project":"api","task":"Check the combined change","requires":["prompt","testEvidence"],"maxAttempts":2},
    {"id":"review","kind":"approval","needs":["test"],"subject":"test.artifact"}
  ]
}
```

The test step must receive the pinned outputs of both branches and a compatible test environment. If the check cannot read both artifacts within the authorized scope, show a blocked dependency. Never mark a check successful from a chat summary alone. Require an observed result, revision and exit status or explicit authorized manual evidence under policy.

1. **Structured import.** Parse a single bounded document. Reject duplicate keys, unsupported tags, unsafe references, excessive nesting, unknown steps, cycles and missing dependencies. Resolve only declared inputs. Export stable JSON or YAML with no secrets, absolute paths or credentials.
2. **Visual editing.** Render the same step IDs, dependencies, retry budgets, required capabilities and approval subjects. Store layout separately. Support keyboard editing and an ordered list. On conflicting draft revisions, show a diff before merging. Round-trip the example through both file formats and the graph editor.
3. **Natural-language authoring.** Send the selected instruction and approved context to a configured model only after disclosing what it receives. Treat output as untrusted draft data. Show changes to steps, projects, tool access, dependencies, spend limits and approvals. Require human acceptance, validation and separate publish and start actions. A model failure must leave the existing draft unchanged.
4. **Validation and preview.** Highlight exact field and step errors. Check reachability, finite attempt budgets, allowed operations, safe artifact references and availability of capable machines. Explain proposed routing, parallelism and reasons for waiting. A dry run creates no provider commands.

## Durable execution model

| Record | Relationship and invariant |
| --- | --- |
| Templates, drafts, versions | Workspace, template ID, draft revision and immutable published version. Keep editor layout outside execution semantics. |
| Executions, bindings | Unique start intent, pinned version, actor, approved projects and inputs, budget and current state. Recheck live restrictions before each dispatch. |
| Steps and edges | One row per execution and step ID. Edges identify prerequisite results. Record input revision, output references and state. |
| Attempts and claims | Unique execution, step and attempt number. Store worker lease, generation, command ID, session, run, start, end and failure class. One active attempt for a step revision. |
| Approval requests | Bind execution, step, exact subject revision, permitted decision, approver scope, expiry and winning decision. Preserve rejected and invalidated decisions. |
| Artifacts | Scoped, immutable references to filtered outputs, evidence and source revisions. Losing required evidence blocks dependent work. |
| Usage and transitions | Provider usage source, units, pricing version, estimated or reported cost, currency and timestamps. Deduplicate by source event and attempt. |

### Scheduling rules

```mermaid
sequenceDiagram
    participant C as Coordinator
    participant D as PostgreSQL
    participant A as Command service
    participant B as Bridge
    C->>D: Claim ready step and reserve attempt
    C->>A: Submit using durable command ID
    A->>B: Dispatch under current authority
    B-->>A: Receipt and provider events
    A->>D: Save evidence
    C->>D: Reconcile attempt and prerequisites
    alt Success with matching evidence
        C->>D: Complete step and wake dependents
    else Uncertain effect
        C->>D: Suspend for reconciliation
    end
```

- **Eligibility.** All prerequisite revisions must be successful. Check current grants, project binding, machine health, verified capabilities, checkout isolation, concurrency and remaining budget. Explain the first unsatisfied condition. Use stable ordering to break equivalent choices.
- **Authority.** Require an explicit execution grant with permitted projects, actions and expiry. Allocate dedicated managed sessions where possible. An existing shared session requires an explicit control handoff. A human takeover suspends future automation there. No workflow instruction can grant a tool permission.
- **Concurrency.** Claim ready work transactionally with a generation and lease. Save a deterministic command identity before leaving the transaction. Two workers competing for a step must return one attempt. A replacement worker first reads existing receipts. Lease expiry alone cannot authorize replay.
- **Completion.** Match evidence to the exact attempt and input revisions. An accepted prompt is still in progress. Commit completion and dependent eligibility together. Record delayed results from superseded attempts for audit without advancing the current execution.
- **Repair.** A retry is a new attempt on the same step. Count the initial try against the cap. If inputs changed, invalidate affected descendants and their approvals. Preserve independent results. Re-running a completed workflow creates a separate execution.

| Condition | Coordinator action | User-visible result |
| --- | --- | --- |
| Machine goes offline before dispatch | Wait and re-evaluate authorization on reconnect. | Waiting for machine, no attempt submitted. |
| Confirmed transient failure before effect | Apply bounded backoff within attempt and time budgets. | Retry time and remaining attempts. |
| Test fails | Block review. Accept an authorized repair or retry with new evidence. | Failed assertion and affected steps. |
| Receipt lost after submission | Reconcile command journal and provider state. Suspend if uncertain. | Outcome unknown, no automatic retry. |
| Approval declined, expired or invalidated | Stop dependent work. Only a new authorized decision can unblock it. | Show subject revision and reason. |
| Cancellation requested | Fence new dispatch, request supported interrupts and reconcile active actions. | Show any still-running sessions separately. |
| Budget exhausted or required usage unavailable | Pause before the next commitment under strict budget policy. | Explain the missing price or required limit change. |

## API, events and operations

Use `/v1` as the compatible HTTP prefix. Require a revision on draft writes and decisions, an intent ID for start, retry and cancellation, and a scoped identity for reads.

| Routes | Contract |
| --- | --- |
| `POST /workflows`, `GET /workflows/{id}`, `PUT /workflows/{id}/draft` | Create, retrieve and edit. Reject an outdated draft save with the current revision. |
| `POST /workflows/import`, `POST /workflows/proposals`, `POST /workflows/validate` | Return a draft, reviewable suggestion or diagnostics. Never start an execution. |
| `POST /workflows/{id}/versions`, `GET /workflows/{id}/versions/{version}/export` | Publish a validated revision and export its portable representation. |
| `POST /executions/preview`, `POST /executions`, `GET /executions/{id}` | Resolve a dry run, start explicitly and return the current graph. Recheck permissions after preview. |
| `POST /executions/{id}/steps/{step}/retry`, `POST /executions/{id}/cancel` | Check attempt limits, evidence, current role and execution state. Return the original result for repeated intent. |
| `POST /approvals/{id}/decisions`, `GET /artifacts/{id}` | Decide on an exact revision and read separately authorized evidence. Reject reuse after a changed diff. |
| `GET /executions/{id}/events`, `GET /executions/{id}/usage` | Cursor-based transitions, provider attribution, wait categories and cost provenance. |

Emit `ExecutionStarted`, `StepReady`, `AttemptClaimed`, `AttemptBlocked`, `ApprovalRequired`, `StepCompleted`, `EvidenceInvalidated` and `ExecutionFinished`. Link execution, step, attempt, command, run and artifact IDs where present. Show a chronological event list alongside the graph. Separate queue, execution, machine, dependency and human wait time. Never sum overlapping step durations as elapsed workflow time.

Preserve raw usage units and label cost estimates. Treat missing usage as unavailable. Redact timeline events and honor project retention for intermediate content, exports and model drafts. Metrics must remain interpretable after text deletion.

## Pull request backlog

| ID | Depends on | Change and proof |
| --- | --- | --- |
| V3.01 | V2.15 | Define portable schema and example fixtures. Reject cycles, duplicate IDs, undeclared inputs and unbounded retries. |
| V3.02 | V3.01 | Add bounded YAML and JSON import and export. Compare canonical structure after round-trip. |
| V3.03 | V3.01 | Define Drizzle drafts and versions, optimistic revision checks and immutable publication. Race two saves. |
| V3.04 | V3.02, V3.03 | Build template library, visual and keyboard editors and text diff. Round-trip the example without losing semantics. |
| V3.05 | V3.04 | Add natural-language proposal and human review. Test invented projects, malformed output and denied context disclosure. |
| V3.06 | V3.03 | Resolve bindings and preview routing. Demonstrate a blocked requirement and serialized work on a shared checkout. |
| V3.07 | V3.06 | Persist execution graph, step attempts and claims. Race workers and expire a lease before dispatch. |
| V3.08 | V3.07 | Add grant-bound dispatch and receipt reconciliation. Restart after provider submission and confirm a single effect. |
| V3.09 | V3.08 | Add parallel branches, revision-bound artifacts and test results. Reject delayed completions from an old attempt. |
| V3.10 | V3.09 | Add workflow approvals, notifications and invalidation. Change the approved artifact and refuse the old decision. |
| V3.11 | V3.10 | Implement bounded retries, cancellation and takeover. Exhaust one branch's budget while preserving successful work. |
| V3.12 | V3.08 | Add usage accounting and budget checks. Test duplicate usage, unpriced models, parallel reservations and missing data. |
| V3.13 | V3.11, V3.12, V3.05 | Build the live execution timeline, intervention controls, artifact links and usage report. Reconnect mid-execution. |
| V3.14 | V3.13 | Run the complete example through all editors and publish a failure recovery guide with redacted evidence. |

## Release checklist

- [ ] **V3-01.** Fail the combined test, kill the coordinator and consume the retry budget. Preserve both successful implementations and keep review blocked.
- [ ] **V3-02.** Compare the published semantics of visual, YAML, JSON and reviewed generated versions. Reject invalid input before dispatch.
- [ ] **V3-03.** Exercise simultaneous workers, an expired lease and takeover during a delayed receipt. Verify one provider effect.
- [ ] **V3-04.** Invalidate an approval after evidence changes. Confirm that granting tool permission cannot clear a workflow review.
- [ ] **V3-05.** Demonstrate cancellation with an uninterruptible session, incomplete usage and an exhausted budget. Confirm the timeline states exactly what remains active.
