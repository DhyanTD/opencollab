import assert from "node:assert/strict";
import { mkdtemp, rm } from "node:fs/promises";
import { tmpdir } from "node:os";
import { join } from "node:path";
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

async function probe(port: number, credential: string, frame: string) {
  const socket = new WebSocket(`ws://127.0.0.1:${port}/v1/ws/bridge`, {
    headers: { Authorization: `Bearer ${credential}` },
  });
  try {
    return await new Promise<string>((resolve, reject) => {
      const timer = setTimeout(() => reject(new Error("Probe timeout")), 3000);
      socket.onopen = () => socket.send(frame);
      socket.onmessage = ({ data }) => {
        clearTimeout(timer);
        resolve(String(data));
      };
      socket.onclose = socket.onerror = () => {
        clearTimeout(timer);
        reject(new Error("Probe failed"));
      };
    });
  } finally {
    socket.close();
  }
}

async function checkRejections(port: number, credential: string) {
  const response = await fetch(`http://127.0.0.1:${port}/v1/ws/bridge`, {
    headers: { Authorization: "Bearer invalid" },
    signal: AbortSignal.timeout(3000),
  });
  assert.equal(response.status, 401);
  for (const patch of [{ runId: "other" }, { eventId: "other" }]) {
    const reply = await probe(port, credential, JSON.stringify({ ...event, ...patch }));
    assert.deepEqual(JSON.parse(reply), { type: "Conflict" });
  }
  for (const patch of [{ version: 2 }, { sessionId: undefined }, { machineId: "other" }]) {
    const reply = await probe(port, credential, JSON.stringify({ ...event, ...patch }));
    assert.deepEqual(JSON.parse(reply), { type: "Rejected" });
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
