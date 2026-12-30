import { Type } from "@sinclair/typebox";
import { TypeCompiler } from "@sinclair/typebox/compiler";

const identifier = Type.String({ pattern: "^[A-Za-z0-9_-]{1,128}$" });
const positive = Type.Integer({ minimum: 1, maximum: Number.MAX_SAFE_INTEGER });
const header = { version: Type.Literal(1), generation: identifier };

export const hello = TypeCompiler.Compile(
  Type.Object({
    type: Type.Literal("Hello"),
    machineId: identifier,
    versions: Type.Array(positive, { minItems: 1, maxItems: 16 }),
  }),
);

export const ready = TypeCompiler.Compile(
  Type.Object({
    ...header,
    type: Type.Literal("Ready"),
    heartbeatMs: Type.Literal(15000),
  }),
);

export const heartbeat = TypeCompiler.Compile(
  Type.Object({
    ...header,
    type: Type.Literal("Heartbeat"),
    sequence: positive,
  }),
);

export const delivery = TypeCompiler.Compile(
  Type.Object({
    ...header,
    type: Type.Literal("Event"),
    event: Type.Object({}),
  }),
);
