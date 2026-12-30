import { delivery, heartbeat, hello } from "@repo/event-schema";
import type { StartProjection } from "./projection";

type Socket = {
  close(code: number, reason: string): void;
  sendText(frame: string): void;
};

type Connection = {
  socket: Socket;
  generation?: string;
  lastBeat: number;
  deadline: number;
  timer?: ReturnType<typeof setTimeout>;
};

const interval = 15_000;

export class BridgeConnections {
  private readonly connections = new WeakMap<Socket, Connection>();
  private current?: Connection;

  constructor(
    private readonly projection: StartProjection,
    private dropFirstAck = false,
    private readonly now = () => performance.now(),
  ) {}

  open(socket: Socket) {
    const connection = { socket, lastBeat: 0, deadline: 0 };
    this.connections.set(socket, connection);
    this.arm(connection, 3000);
  }

  close(socket: Socket) {
    const connection = this.connections.get(socket);
    if (!connection) return;
    clearTimeout(connection.timer);
    this.connections.delete(socket);
    if (connection === this.current) this.current = undefined;
  }

  private end(connection: Connection, code: number, reason: string) {
    this.close(connection.socket);
    connection.socket.close(code, reason);
  }

  private arm(connection: Connection, delay: number) {
    clearTimeout(connection.timer);
    connection.deadline = this.now() + delay;
    connection.timer = setTimeout(() => this.expire(connection), delay);
  }

  private expire(connection: Connection) {
    if (this.connections.get(connection.socket) !== connection) return;
    const remaining = connection.deadline - this.now();
    if (remaining > 0) {
      connection.timer = setTimeout(() => this.expire(connection), Math.ceil(remaining));
      return;
    }
    this.end(connection, 4005, "Connection expired");
  }

  private negotiate<T>(connection: Connection, frame: T) {
    if (!hello.Check(frame) || frame.machineId !== this.projection.machineId)
      return this.end(connection, 4004, "Expected machine Hello");
    if (!frame.versions.includes(1))
      return this.end(connection, 4002, "Unsupported protocol version");

    if (this.current) this.end(this.current, 4003, "Superseded");
    this.current = connection;
    connection.generation = crypto.randomUUID();
    this.arm(connection, 3 * interval);
    connection.socket.sendText(
      JSON.stringify({
        type: "Ready",
        version: 1,
        generation: connection.generation,
        heartbeatMs: interval,
      }),
    );
  }

  message<T>(socket: Socket, frame: T) {
    const connection = this.connections.get(socket);
    if (!connection) return;
    if (this.now() >= connection.deadline) return this.expire(connection);
    const { generation } = connection;
    if (!generation) return this.negotiate(connection, frame);
    if (connection !== this.current) return this.end(connection, 4003, "Superseded");

    if (heartbeat.Check(frame)) {
      if (frame.generation !== generation || frame.sequence <= connection.lastBeat)
        return this.end(connection, 4003, "Stale heartbeat");
      connection.lastBeat = frame.sequence;
      this.arm(connection, 3 * interval);
      socket.sendText(
        JSON.stringify({ version: 1, type: "Heartbeat", generation, sequence: frame.sequence }),
      );
      return;
    }
    if (!delivery.Check(frame)) return this.end(connection, 4004, "Invalid frame");
    if (frame.generation !== generation) return this.end(connection, 4003, "Stale event");
    const result = this.projection.receive(frame.event);
    if (result.type === "Ack" && this.dropFirstAck) {
      this.dropFirstAck = false;
      return this.end(connection, 4001, "Retry");
    }
    socket.sendText(JSON.stringify({ version: 1, ...result, generation }));
  }
}
