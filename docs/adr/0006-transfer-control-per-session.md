# Allow one active controller per shared session

On 30 December 2026 Dhyan chose to let several people view and review a session together while one person directs the agent. Transferring control makes the handoff explicit and prevents two participants from issuing conflicting instructions.

## Consequences

Test a handoff while the outgoing controller has a draft and an instruction in transit. Reject the old draft on submission and reject any instruction still awaiting authorization after the transfer. If the provider already accepted an instruction, keep the original actor and outcome in the timeline.

Verify that reviewers can still comment and that control of a second session stays with its original controller.
