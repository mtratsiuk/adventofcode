import { join } from "jsr:@std/path";

type Answer = number | bigint | string;

export function solve1(input: string): Answer {
  const data = parseInput(input);
  const expanded = expandSeed(data);
  const password = expanded.slice(data.start - 1, data.start - 1 + data.length);

  return password;
}

export function solve2(input: string): Answer {
  return 0;
}

type Input = {
  seed: string;
  start: number;
  length: number;
};

function expandSeed(input: Input): string {
  let cur = input.seed;
  let n = 0;

  while (cur.length < input.start + input.length) {
    const s = cur.slice(n, n + n + 1).split("").reverse().join("");

    cur += s;
    n += 1;
  }

  return cur;
}

const reSeed = /Seed: (\w+)/;
const reStart = /Password start: (\d+)/;
const reLength = /Password length: (\d+)/;

function parseInput(input: string): Input {
  const seed = input.match(reSeed)?.[1]!;
  const start = Number(input.match(reStart)?.[1]!);
  const length = Number(input.match(reLength)?.[1]!);

  return {
    seed,
    start,
    length,
  };
}

if (import.meta.main) {
  const dataPath = Deno.env.get("AOC_DATA_PATH");
  if (!dataPath) {
    throw new Error(
      "AOC_DATA_PATH must be set to the directory containing puzzle inputs.",
    );
  }

  const inputPath = join(dataPath, "08_word_pass.txt");
  const input = (await Deno.readTextFile(inputPath)).trim();

  console.log(solve1(input));
  console.log(solve2(input));
}
