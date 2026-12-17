import type { components } from "../api/schema";

export type Achievement = components["schemas"]["Achievement"];

const time = (a: Achievement) => (a.unlockedAt ? Date.parse(a.unlockedAt) : 0);

// Desbloqueadas: mais recentes primeiro. Bloqueadas: mais fáceis (mais comuns) primeiro.
export function splitAchievements(list: Achievement[]) {
  const unlocked = list.filter((a) => a.unlocked).sort((a, b) => time(b) - time(a));
  const locked = list.filter((a) => !a.unlocked).sort((a, b) => (b.rarityPercent ?? -1) - (a.rarityPercent ?? -1));
  return { unlocked, locked };
}
