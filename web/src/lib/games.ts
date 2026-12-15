import type { components } from "../api/schema";

export type Game = components["schemas"]["Game"];
export type FilterId = "all" | "playing" | "completed" | "inProgress" | "unplayed";
export type SortKey = "name" | "hours" | "completion";
export type SortOrder = "asc" | "desc";

export const FILTERS: { id: FilterId; label: string }[] = [
  { id: "all", label: "Todos os jogos" },
  { id: "playing", label: "Jogando agora" },
  { id: "completed", label: "100% concluídos" },
  { id: "inProgress", label: "Em andamento" },
  { id: "unplayed", label: "Nunca jogados" },
];

const matches: Record<FilterId, (g: Game) => boolean> = {
  all: () => true,
  playing: (g) => g.playingNow,
  completed: (g) => g.completionPercent === 100,
  inProgress: (g) => g.completionPercent != null && g.completionPercent > 0 && g.completionPercent < 100,
  unplayed: (g) => g.hoursPlayed === 0,
};

export const applyFilter = (games: Game[], filter: FilterId) => games.filter(matches[filter]);

export function countByFilter(games: Game[]): Record<FilterId, number> {
  const counts = {} as Record<FilterId, number>;
  for (const { id } of FILTERS) counts[id] = applyFilter(games, id).length;
  return counts;
}

export function sortGames(games: Game[], key: SortKey, order: SortOrder): Game[] {
  const dir = order === "asc" ? 1 : -1;
  return [...games].sort((a, b) => {
    if (key === "name") return dir * a.name.localeCompare(b.name, "pt-BR");
    if (key === "hours") return dir * (a.hoursPlayed - b.hoursPlayed);
    // Sem percentual sempre no fim, em qualquer sentido.
    const pa = a.completionPercent;
    const pb = b.completionPercent;
    if (pa == null || pb == null) return pa == null ? (pb == null ? 0 : 1) : -1;
    return dir * (pa - pb);
  });
}

export const SHELF_SIZE = 3;
export const playingShelf = (games: Game[]) => games.filter((g) => g.playingNow).slice(0, SHELF_SIZE);
