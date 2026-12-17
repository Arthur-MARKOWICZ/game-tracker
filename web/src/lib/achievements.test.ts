import { expect, it } from "vitest";
import { splitAchievements, type Achievement } from "./achievements";

const a = (id: string, o: Partial<Achievement> = {}): Achievement => ({ id, name: id, unlocked: false, ...o });

it("separa e ordena desbloqueadas por data e bloqueadas por raridade", () => {
  const { unlocked, locked } = splitAchievements([
    a("u1", { unlocked: true, unlockedAt: "2026-01-01T00:00:00Z" }),
    a("u2", { unlocked: true, unlockedAt: "2026-03-01T00:00:00Z" }),
    a("u3", { unlocked: true }),
    a("l1", { rarityPercent: 5 }),
    a("l2", { rarityPercent: 40 }),
    a("l3"),
  ]);
  expect(unlocked.map((x) => x.id)).toEqual(["u2", "u1", "u3"]);
  expect(locked.map((x) => x.id)).toEqual(["l2", "l1", "l3"]);
});

it("lista vazia", () => {
  expect(splitAchievements([])).toEqual({ unlocked: [], locked: [] });
});
