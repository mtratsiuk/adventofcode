#!/usr/bin/env bash

set -euo pipefail

. ./bin/env.sh

cd "$(dirname "$0")"/..

AOC_YEAR=${AOC_YEAR:-2022}
AOC_TOKEN=${AOC_TOKEN}

DAY_NUMBER=$1
DAY_NUMBER_PADDED=$(printf "%02d" "$DAY_NUMBER")
DAY_NAME=$(echo "$2" | tr '[:upper:]' '[:lower:]' | tr ' ' '_')

FILE_NAME="${DAY_NUMBER_PADDED}_${DAY_NAME}"
INPUT_URL="https://adventofcode.com/${AOC_YEAR}/day/${DAY_NUMBER}/input"
INPUT_PATH="./aoc-${AOC_YEAR}/data/${FILE_NAME}.txt"
SOLUTION_DIR_PATH="./aoc-${AOC_YEAR}/ts/${FILE_NAME}"
SOLUTION_PATH="${SOLUTION_DIR_PATH}/${FILE_NAME}.ts"
TEST_PATH="${SOLUTION_DIR_PATH}/${FILE_NAME}_test.ts"

mkdir -p "$(dirname "$INPUT_PATH")" "$SOLUTION_DIR_PATH"
curl --fail --silent --show-error --cookie "session=${AOC_TOKEN}" "$INPUT_URL" > "$INPUT_PATH"

cat > "$SOLUTION_PATH" <<EOF
import { join } from "jsr:@std/path";

type Answer = number | bigint | string;

export function solve1(input: string): Answer {
  return 0;
}

export function solve2(input: string): Answer {
  return 0;
}

if (import.meta.main) {
  const dataPath = Deno.env.get("AOC_DATA_PATH");
  if (!dataPath) {
    throw new Error(
      "AOC_DATA_PATH must be set to the directory containing puzzle inputs."
    );
  }

  const inputPath = join(dataPath, "${FILE_NAME}.txt");
  const input = (await Deno.readTextFile(inputPath)).trim();

  console.log(solve1(input));
  console.log(solve2(input));
}
EOF

cat > "$TEST_PATH" <<EOF
import { solve1, solve2 } from "./${FILE_NAME}.ts";

function assertEquals(actual: unknown, expected: unknown): void {
  if (actual !== expected) {
    throw new Error("Expected " + String(expected) + ", got " + String(actual));
  }
}

Deno.test("solve1", () => {
  const input = \`
data
\`.trim();

  const expected = 0;

  assertEquals(solve1(input), expected);
});

Deno.test("solve2", () => {
  const input = \`
data
\`.trim();

  const expected = 0;

  assertEquals(solve2(input), expected);
});
EOF
