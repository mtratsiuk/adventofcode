import { solve1, solve2 } from "./08_word_pass.ts";

function assertEquals(actual: unknown, expected: unknown): void {
  if (actual !== expected) {
    throw new Error("Expected " + String(expected) + ", got " + String(actual));
  }
}

Deno.test("solve1", () => {
  const input = `
Seed: abcde
Password start: 60
Password length: 8
`.trim();

  const expected = "dceacbed";

  assertEquals(solve1(input), expected);
});

Deno.test("solve2", () => {
  const input = `
data
`.trim();

  const expected = 0;

  assertEquals(solve2(input), expected);
});
