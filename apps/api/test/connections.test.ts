import { expect, test } from "bun:test";
import { ready } from "@repo/event-schema";
import { hello, heartbeat, ack } from "@repo/event-schema/fixtures/v1/connection.json";
import event from "@repo/event-schema/fixtures/v1/started.json";
import { BridgeConnections } from "../src/connections";
import { StartProjection } from "../src/projection";

class Peer {
  code = 0;
  response = "";

  close(code: number) {
    this.code = code;
  }

  sendText(frame: string) {
    this.response = frame;
  }

  connect(server: BridgeConnections) {
    server.open(this);
    server.message(this, { ...hello, versions: [2, 1], optional: true });
    const response: object = JSON.parse(this.response);
    if (!ready.Check(response)) throw new Error("Missing Ready");
    return response.generation;
  }
}

function packet(generation: string) {
  return { version: 1, type: "Event", generation, event };
}

test("reject early events, wrong machines and incompatible versions without replacing the bridge", () => {
  const projection = new StartProjection(event);
  const server = new BridgeConnections(projection);
  const active = new Peer();
  const generation = active.connect(server);
  for (const [frame, code] of [
    [event, 4004],
    [{ ...hello, machineId: "another" }, 4004],
    [{ ...hello, versions: [2] }, 4002],
  ] as const) {
    const peer = new Peer();
    server.open(peer);
    server.message(peer, frame);
    expect(peer.code).toBe(code);
  }
  expect(projection.snapshot().events).toBe(0);
  server.message(active, packet(generation));
  expect(JSON.parse(active.response)).toEqual({ ...ack, generation });
  server.close(active);
});

test("a delayed close or frame cannot displace a newer connection", () => {
  const projection = new StartProjection(event);
  const server = new BridgeConnections(projection);
  const old = new Peer();
  const current = new Peer();
  const oldGeneration = old.connect(server);
  const generation = current.connect(server);
  expect(old.code).toBe(4003);
  expect(generation).not.toBe(oldGeneration);
  server.message(old, packet(oldGeneration));
  server.message(old, hello);
  server.close(old);
  expect(projection.snapshot().events).toBe(0);
  server.message(current, packet(generation));
  expect(projection.snapshot().deliveries).toBe(1);
  server.message(current, packet(oldGeneration));
  expect(current.code).toBe(4003);
  expect(projection.snapshot().deliveries).toBe(1);
});

test("replay under a new generation preserves the original event", () => {
  const projection = new StartProjection(event);
  const server = new BridgeConnections(projection, true);
  const first = new Peer();
  server.message(first, packet(first.connect(server)));
  expect(first.code).toBe(4001);
  const second = new Peer();
  const generation = second.connect(server);
  server.message(second, packet(generation));
  expect(JSON.parse(second.response)).toEqual({ ...ack, generation });
  expect(projection.snapshot()).toMatchObject({ deliveries: 2, events: 1, updates: 1 });
  server.close(second);
});

test("only fresh heartbeats extend the deadline, and expiry leaves the run alone", () => {
  let now = 0;
  const projection = new StartProjection(event);
  const server = new BridgeConnections(projection, false, () => now);
  const peer = new Peer();
  const generation = peer.connect(server);
  now = 15_000;
  server.message(peer, { ...heartbeat, generation });
  expect(JSON.parse(peer.response)).toEqual({ ...heartbeat, generation });
  now = 59_999;
  server.message(peer, packet(generation));
  const before = projection.snapshot();
  expect(before.run?.state).toBe("running");
  now++;
  server.message(peer, { ...heartbeat, generation, sequence: 2 });
  expect(peer.code).toBe(4005);
  server.message(peer, packet(generation));
  expect(projection.snapshot()).toEqual(before);
});

test("reject duplicate heartbeats and second handshakes on the same socket", () => {
  const server = new BridgeConnections(new StartProjection(event));
  const peer = new Peer();
  const generation = peer.connect(server);
  server.message(peer, { ...heartbeat, generation });
  server.message(peer, { ...heartbeat, generation });
  expect(peer.code).toBe(4003);
  const second = new Peer();
  second.connect(server);
  server.message(second, hello);
  expect(second.code).toBe(4004);
});
