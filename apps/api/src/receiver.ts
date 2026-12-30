import { Elysia } from "elysia";
import { BridgeConnections } from "./connections";
import type { StartProjection } from "./projection";

export function receiver(projection: StartProjection, credential: string, dropFirstAck = false) {
  if (!credential) throw new Error("Missing test credential");
  const connections = new BridgeConnections(projection, dropFirstAck);
  return new Elysia({ websocket: { maxPayloadLength: 8192, idleTimeout: 60 } })
    .onRequest(({ request, status }) => {
      if (request.headers.get("authorization") !== `Bearer ${credential}`)
        return status(401, "Unauthorized");
    })
    .ws("/v1/ws/bridge", {
      open(socket) {
        connections.open(socket.raw);
      },
      message(socket, frame) {
        connections.message(socket.raw, frame);
      },
      close(socket) {
        connections.close(socket.raw);
      },
    });
}
