import { expect, test } from "bun:test";
import { isAgentStarted } from "./index";
import started from "./fixtures/v1/started.json";
import cases from "./fixtures/v1/cases.json";

for (const sample of cases) {
  test(sample.name, () => {
    const event = { ...started, ...sample.patch };
    if (sample.omit) Reflect.deleteProperty(event, sample.omit);
    expect(isAgentStarted(event)).toBe(sample.valid);
  });
}

test("truncated JSON", async () => {
  const text = await Bun.file(import.meta.dir + "/fixtures/v1/malformed.txt").text();
  expect(isAgentStarted(text)).toBe(false);
});
