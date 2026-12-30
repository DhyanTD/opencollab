import { isDeepStrictEqual } from "node:util";
import { isAgentStarted, type AgentStarted } from "@repo/event-schema";

type Binding = Pick<AgentStarted, "machineId" | "projectId" | "sessionId" | "streamId">;

export class StartProjection {
  private recorded?: AgentStarted;
  private deliveries = 0;
  private updates = 0;
  private run?: { id: string; state: "running" };

  constructor(private readonly binding: Binding) {}

  get machineId() {
    return this.binding.machineId;
  }

  private matches(event: AgentStarted) {
    return (
      event.machineId === this.binding.machineId &&
      event.projectId === this.binding.projectId &&
      event.sessionId === this.binding.sessionId &&
      event.streamId === this.binding.streamId
    );
  }

  receive<T>(event: T) {
    if (!isAgentStarted(event) || !this.matches(event)) return { type: "Rejected" } as const;
    if (this.recorded && !isDeepStrictEqual(this.recorded, event)) {
      if (this.recorded.eventId === event.eventId || this.recorded.sequence === event.sequence)
        return { type: "Conflict" } as const;
      return { type: "Rejected" } as const;
    }
    if (event.sequence !== 1) return { type: "Rejected" } as const;

    if (!this.recorded) {
      this.recorded = event;
      this.run = { id: event.runId, state: event.payload.state };
      this.updates++;
    }
    this.deliveries++;
    return {
      version: 1,
      type: "Ack",
      eventId: event.eventId,
      streamId: event.streamId,
      through: event.sequence,
    } as const;
  }

  snapshot() {
    return {
      deliveries: this.deliveries,
      events: this.recorded ? 1 : 0,
      updates: this.updates,
      run: this.run,
    };
  }
}
