import { solve1, solve2 } from "./01_dusty_shed.ts";

function assertEquals(actual: unknown, expected: unknown): void {
  if (actual !== expected) {
    throw new Error("Expected " + String(expected) + ", got " + String(actual));
  }
}

Deno.test("solve1", () => {
  const input = `
57
57
55
57
76
78
57
45
43
78
43
76
43
78
57
45
57
76
43
43
76
`.trim();

  const expected = 186276;

  assertEquals(solve1(input), expected);
});

Deno.test("solve2", () => {
  const input = `
57
57
55
57
76
78
57
45
43
78
43
76
43
78
57
45
57
76
43
43
76
`.trim();

  const expected = 193050;

  assertEquals(solve2(input), expected);
});
