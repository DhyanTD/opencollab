import { expect, test } from "bun:test";
import event from "@repo/event-schema/fixtures/v1/started.json";
import { StartProjection } from "../src/projection";
import { receiver } from "../src/receiver";

test("replay after a lost acknowledgement changes the run once", () => {
  const projection = new StartProjection(event);
  const ack = { version: 1, type: "Ack", eventId: "evt_1", streamId: "A_1", through: 1 } as const;
  expect(projection.receive(event)).toEqual(ack);
  expect(projection.receive({ ...event })).toEqual(ack);
  expect(projection.snapshot()).toEqual({
    deliveries: 2,
    events: 1,
    updates: 1,
    run: { id: "run_7", state: "running" },
  });
});

test("event identity and sequence cannot be reused", () => {
  const projection = new StartProjection(event);
  projection.receive(event);
  const before = projection.snapshot();
  for (const patch of [{ runId: "new" }, { eventId: "new" }, { sequence: 2 }, { extra: true }]) {
    expect(projection.receive({ ...event, ...patch }).type).toBe("Conflict");
  }
  expect(projection.snapshot()).toEqual(before);
});

test("reject invalid frames, other bindings and gaps before applying", () => {
  const projection = new StartProjection(event);
  const before = projection.snapshot();
  for (const frame of [
    null,
    "{",
    { ...event, version: 2 },
    { ...event, sessionId: undefined },
    { ...event, machineId: "other" },
    { ...event, projectId: "other" },
    { ...event, sessionId: "B" },
    { ...event, streamId: "B_1" },
    { ...event, sequence: 2 },
  ]) {
    expect(projection.receive(frame).type).toBe("Rejected");
  }
  expect(projection.snapshot()).toEqual(before);
});

test("missing or incorrect credentials cannot upgrade", async () => {
  const projection = new StartProjection(event);
  const before = projection.snapshot();
  const app = receiver(projection, crypto.randomUUID());
  for (const authorization of ["", "Bearer wrong"]) {
    const headers = new Headers({ upgrade: "websocket" });
    if (authorization) headers.set("authorization", authorization);
    const response = await app.handle(new Request("http://localhost/v1/ws/bridge", { headers }));
    expect(response.status).toBe(401);
  }
  expect(projection.snapshot()).toEqual(before);
});
