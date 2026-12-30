# OpenConnect

OpenConnect lets developers supervise coding agents and act on specific sessions while away from their machines.

## Language

### Machines and sessions

**Bridge**:
The local part of OpenConnect that connects a developer's machine to their coding agents.

**Machine**:
A paired installation of the bridge. A developer can have several projects on one machine.

**Connection generation**:
One period in which a particular bridge connection can report activity for a machine. When a newer connection takes over, the earlier one loses that authority even if it recovers.
_Avoid_: Session, run

**Stale connection**:
A bridge connection that has stopped confirming it is reachable. The agent on the machine may still be running.

**Approved root**:
A parent directory the developer has selected on a machine for project discovery.
_Avoid_: Project

**Project**:
A working directory within an approved root where a developer can start or attach to coding sessions.
_Avoid_: Approved root

**Project binding**:
The link between a project on one machine and the directory the developer selected. Aliases for the same directory share a binding. Renaming or replacing the directory requires a new selection.

**Project label**:
The name a developer allows OpenConnect to display for a project. Labels may repeat and cannot identify a project.

**Provider instance**:
One configured connection to a coding agent on a machine. Two accounts using the same agent can be separate instances.
_Avoid_: Provider name

**Server ownership**:
Who started a provider server and can shut it down. The bridge may stop a server it started. Creating a conversation on someone else's server leaves ownership unchanged.

**Session discovery**:
Finding existing conversations in a project and distinguishing them even when they share a title. Discovery alone gives no evidence that a conversation can receive a reply.

**Session**:
A continuing conversation with a coding agent in a project. Two sessions in the same project can have the same title and different histories.
_Avoid_: Run, task

**Attached session**:
A session the developer started independently and later connected to OpenConnect.

**Managed session**:
A session the bridge started at the developer's request.

**Imported history**:
A record of past activity in a conversation started elsewhere. It gives no indication that the agent is still running or can receive instructions.
_Avoid_: Live attachment

**Conversation resume**:
Reopening a saved conversation with its existing identity and context. A new run can follow even if the previous run ended.
_Avoid_: Run resume

**Run**:
One unit of work in a session. A follow-up can start a new run in the same conversation.
_Avoid_: Session

**Session event**:
A record of a change in a session, such as the start of a run. Repeating delivery of the record does not represent another change.

**Session snapshot**:
The agent's current account of a session, including its active run and any unanswered questions or permission requests.

**Observation gap**:
A period when the bridge may have missed changes in a session. The last observed state is stale until the bridge checks a fresh snapshot. A gap alone says nothing about how a run ended.

**Event acknowledgement**:
Confirmation that OpenConnect has recorded a sequence of session events without gaps. It says nothing about whether a run has finished.
_Avoid_: Command receipt

**Question**:
A request for information the agent needs to continue a run.

**Tool permission request**:
A request for a decision about a specific operation the agent wants to perform.
_Avoid_: Question, workflow approval

**One-time approval**:
The owner's consent to one pending tool operation under the agent's local rules. A repeat of the same operation requires a separate decision if the agent asks again.

**Follow-up**:
A new instruction in an existing session, separate from an answer to an open question.

**Filtered history**:
The parts of a session's conversation that the project allows OpenConnect to keep after sensitive content has been removed.
_Avoid_: Full transcript

**Retention policy**:
The rule that determines whether OpenConnect keeps filtered history until manual deletion or removes it after a set period. The original conversation on the developer's machine has its own lifetime.

### Shared sessions

**Viewer**:
A participant who can read the parts of a session the owner has shared.

**Reviewer**:
A participant who can inspect shared changes, comment and request revisions.

**Active controller**:
The one participant currently authorized to direct a shared session. Control of one session gives no authority over another.
_Avoid_: Owner, reviewer

**Control transfer**:
A handoff of the right to direct a session from one participant to another.

### Workflows

**Workflow template**:
A reusable definition of the work, dependencies and decisions needed to complete a task.

**Workflow execution**:
One instance of a workflow using a specific template version. It can involve several agents and sessions.
_Avoid_: Session run

**Step**:
A unit of work or a decision within a workflow.

**Attempt**:
One try at completing a step. Retrying a failed step creates another attempt in the same workflow execution.

**Workflow approval**:
A person's decision to let a workflow proceed past a review point for a specific result.
_Avoid_: Tool permission
