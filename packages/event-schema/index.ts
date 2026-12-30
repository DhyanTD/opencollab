import { Type, type Static } from "@sinclair/typebox";
import { TypeCompiler } from "@sinclair/typebox/compiler";

const id = Type.String({ pattern: "^[A-Za-z0-9_-]{1,128}$" });
const schema = Type.Object({
  version: Type.Literal(1),
  type: Type.Literal("AgentStarted"),
  eventId: id,
  machineId: id,
  projectId: id,
  sessionId: id,
  runId: id,
  streamId: id,
  sequence: Type.Integer({ minimum: 1, maximum: Number.MAX_SAFE_INTEGER }),
  occurredAt: Type.String({ pattern: "^\\d{4}-\\d{2}-\\d{2}T\\d{2}:\\d{2}:\\d{2}Z$" }),
  payload: Type.Object({ state: Type.Literal("running") }),
});

export type AgentStarted = Static<typeof schema>;

const validator = TypeCompiler.Compile(schema);

export function isAgentStarted<T>(value: T): value is T & AgentStarted {
  if (!validator.Check(value)) return false;
  const date = new Date(value.occurredAt);
  return (
    Number.isFinite(date.getTime()) && date.toISOString() === value.occurredAt.replace("Z", ".000Z")
  );
}

export { hello, ready, heartbeat, delivery } from "./connection";
