import assert from "node:assert/strict";
import { mkdtemp, rm } from "node:fs/promises";
import { tmpdir } from "node:os";
import { join } from "node:path";
import { ready } from "@repo/event-schema";
import { hello, heartbeat } from "@repo/event-schema/fixtures/v1/connection.json";
import event from "@repo/event-schema/fixtures/v1/started.json";
import { StartProjection } from "../src/projection";
import { receiver } from "../src/receiver";

async function run(command: string[], timeout: number, input = "") {
  const child = Bun.spawn(command, {
    cwd: join(import.meta.dir, "../../../services/bridge"),
    stdin: new TextEncoder().encode(input),
    stdout: "ignore",
    stderr: "ignore",
    timeout,
    killSignal: "SIGKILL",
  });
  if ((await child.exited) !== 0)
    throw new Error(input ? "Bridge exchange failed" : "Go build failed");
}

function request(socket: WebSocket, frame: object) {
  return new Promise<object>((resolve, reject) => {
    const timer = setTimeout(() => reject(new Error("Probe timeout")), 3000);
    const send = () => socket.send(JSON.stringify(frame));
    socket.onmessage = ({ data }) => {
      clearTimeout(timer);
      try {
        resolve(JSON.parse(String(data)));
      } catch {
        reject(new Error("Invalid probe response"));
      }
    };
    socket.onclose = socket.onerror = () => {
      clearTimeout(timer);
      reject(new Error("Probe failed"));
    };
    if (socket.readyState === WebSocket.OPEN) send();
    else socket.onopen = send;
  });
}

async function checkRejections(port: number, credential: string) {
  const response = await fetch(`http://127.0.0.1:${port}/v1/ws/bridge`, {
    headers: { Authorization: "Bearer invalid" },
    signal: AbortSignal.timeout(3000),
  });
  assert.equal(response.status, 401);
  const socket = new WebSocket(`ws://127.0.0.1:${port}/v1/ws/bridge`, {
    headers: { Authorization: `Bearer ${credential}` },
  });
  try {
    const reply = await request(socket, hello);
    assert(ready.Check(reply));
    const { generation } = reply;
    const beat = { ...heartbeat, generation };
    assert.deepEqual(await request(socket, beat), beat);
    await checkEvents(socket, generation);
  } finally {
    socket.close();
  }
}

async function checkEvents(socket: WebSocket, generation: string) {
  const header = { version: 1, generation };
  const send = (patch: object) =>
    request(socket, {
      ...header,
      type: "Event",
      event: { ...event, ...patch },
    });
  for (const patch of [{ runId: "other" }, { eventId: "other" }]) {
    assert.deepEqual(await send(patch), { ...header, type: "Conflict" });
  }
  for (const patch of [{ version: 2 }, { sessionId: undefined }, { machineId: "other" }]) {
    assert.deepEqual(await send(patch), { ...header, type: "Rejected" });
  }
}

async function verify(binary: string) {
  const projection = new StartProjection(event);
  const credential = crypto.randomUUID();
  const app = receiver(projection, credential, true);
  app.listen({ hostname: "127.0.0.1", port: 0, development: false });
  try {
    const port = app.server?.port;
    assert(port);
    await run([binary], 15000, JSON.stringify({ port, credential, event }));
    const result = projection.snapshot();
    assert.deepEqual(result, {
      deliveries: 2,
      events: 1,
      updates: 1,
      run: { id: event.runId, state: "running" },
    });
    await checkRejections(port, credential);
    assert.deepEqual(projection.snapshot(), result);
    const { deliveries, events, updates } = result;
    console.log(JSON.stringify({ eventId: event.eventId, deliveries, events, updates }));
  } finally {
    await app.stop(true);
  }
}

const dir = await mkdtemp(join(tmpdir(), "openconnect-"));
try {
  const binary = join(dir, process.platform === "win32" ? "bridge.exe" : "bridge");
  await run(["go", "build", "-o", binary, "."], 90000);
  await verify(binary);
} finally {
  await rm(dir, { recursive: true, force: true });
}
