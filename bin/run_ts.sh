#!/usr/bin/env bash

set -euo pipefail

. ./bin/env.sh

cd "$(dirname "$0")"/..

AOC_YEAR=${AOC_YEAR:-2022}
AOC_DATA_PATH=${AOC_DATA_PATH:?AOC_DATA_PATH must be set in the environment or .env}
cd "./aoc-${AOC_YEAR}"

DAY_NUMBER=$1
DAY_NUMBER_PADDED=$(printf "%02d" "$DAY_NUMBER")
SOLUTION_NAME=$(ls -1 ./ts/ | grep "^${DAY_NUMBER_PADDED}_")

shift 1

echo "Typechecking $SOLUTION_NAME..."
time deno check "./ts/${SOLUTION_NAME}/${SOLUTION_NAME}.ts"

echo "Running $SOLUTION_NAME..."
time deno run \
  --allow-read="$AOC_DATA_PATH" \
  --allow-env=AOC_DATA_PATH \
  "./ts/${SOLUTION_NAME}/${SOLUTION_NAME}.ts" "$@"
