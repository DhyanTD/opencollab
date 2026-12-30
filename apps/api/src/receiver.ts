import { Elysia } from "elysia";
import type { StartProjection } from "./projection";

export function receiver(projection: StartProjection, credential: string, dropFirstAck = false) {
  if (!credential) throw new Error("Missing test credential");
  return new Elysia({ websocket: { maxPayloadLength: 8192 } })
    .onRequest(({ request, status }) => {
      if (request.headers.get("authorization") !== `Bearer ${credential}`)
        return status(401, "Unauthorized");
    })
    .ws("/v1/ws/bridge", {
      message(socket, frame) {
        const result = projection.receive(frame);
        if (result.type === "Ack" && dropFirstAck) {
          dropFirstAck = false;
          socket.close(4001, "Retry");
          return;
        }
        socket.send(result);
      },
    });
}
