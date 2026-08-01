import type { Story } from "./types";

export const RISING_LIMIT = 8;
export const RISING_MIN_COUNT = 3;

export function selectRising(
  rows: Story[],
  opts?: { limit?: number; minHeat?: number },
): Story[] {
  const limit = opts?.limit ?? RISING_LIMIT;
  const minHeat = opts?.minHeat ?? 0;
  const ranked = rows
    .map((story, index) => ({ story, index }))
    .filter(({ story }) => story.heat > minHeat)
    .sort((a, b) => {
      if (b.story.heat !== a.story.heat) return b.story.heat - a.story.heat;
      if (b.story.score !== a.story.score) return b.story.score - a.story.score;
      return a.index - b.index;
    })
    .slice(0, limit)
    .map(({ story }) => story);
  return ranked;
}
