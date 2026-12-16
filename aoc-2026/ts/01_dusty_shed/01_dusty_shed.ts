import { join } from "jsr:@std/path";

type Answer = number | bigint | string;

export function solve1(input: string): Answer {
  const counts = getCounts(input);

  return counts
    .entries()
    .toArray()
    .toSorted(([, a], [, b]) => a - b)
    .slice(-3)
    .reduce((acc, [cur]) => acc * cur, 1);
}

export function solve2(input: string): Answer {
  const counts = getCounts(input);

  return counts
    .entries()
    .toArray()
    .toSorted(([, a], [, b]) => a - b)
    .slice(0, 3)
    .reduce((acc, [cur]) => acc * cur, 1);
}

function getCounts(input: string): Map<number, number> {
  const counts = new Map<number, number>();

  for (const line of input.split("\n")) {
    const n = Number(line);
    const current = counts.get(n);

    counts.set(n, current != null ? current + 1 : 1);
  }

  return counts;
}

if (import.meta.main) {
  const dataPath = Deno.env.get("AOC_DATA_PATH");
  if (!dataPath) {
    throw new Error(
      "AOC_DATA_PATH must be set to the directory containing puzzle inputs.",
    );
  }

  const inputPath = join(dataPath, "01_dusty_shed.txt");
  const input = (await Deno.readTextFile(inputPath)).trim();

  console.log(solve1(input));
  console.log(solve2(input));
}
