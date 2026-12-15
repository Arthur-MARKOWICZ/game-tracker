import { describe, expect, it } from "vitest";
import { applyFilter, countByFilter, playingShelf, sortGames, type Game } from "./games";

const g = (id: string, o: Partial<Game> = {}): Game => ({
  id, provider: "steam", name: id, hoursPlayed: 10, playingNow: false, completionPercent: 50, ...o,
});
const ids = (gs: Game[]) => gs.map((x) => x.id);

describe("filtros", () => {
  const games = [
    g("zero", { completionPercent: 0, hoursPlayed: 0 }),
    g("done", { completionPercent: 100 }),
    g("mid", { completionPercent: 40, playingNow: true }),
    g("semConquista", { completionPercent: null }),
  ];
  it("100% só pega exatamente 100", () => expect(ids(applyFilter(games, "completed"))).toEqual(["done"]));
  it("em andamento exclui 0%, 100% e sem conquistas", () => expect(ids(applyFilter(games, "inProgress"))).toEqual(["mid"]));
  it("nunca jogados usa 0 hora", () => expect(ids(applyFilter(games, "unplayed"))).toEqual(["zero"]));
  it("jogando agora usa playingNow", () => expect(ids(applyFilter(games, "playing"))).toEqual(["mid"]));
  it("contagens independem do filtro ativo", () =>
    expect(countByFilter(games)).toEqual({ all: 4, playing: 1, completed: 1, inProgress: 1, unplayed: 1 }));
});

describe("ordenação", () => {
  const games = [g("b", { hoursPlayed: 5, completionPercent: 20 }), g("a", { hoursPlayed: 50, completionPercent: null }), g("c", { hoursPlayed: 1, completionPercent: 90 })];
  it("horas decrescente", () => expect(ids(sortGames(games, "hours", "desc"))).toEqual(["a", "b", "c"]));
  it("nome crescente", () => expect(ids(sortGames(games, "name", "asc"))).toEqual(["a", "b", "c"]));
  it("conclusão: sem percentual no fim nos dois sentidos", () => {
    expect(ids(sortGames(games, "completion", "desc"))).toEqual(["c", "b", "a"]);
    expect(ids(sortGames(games, "completion", "asc"))).toEqual(["b", "c", "a"]);
  });
  it("não altera o array original", () => {
    const before = ids(games);
    sortGames(games, "hours", "asc");
    expect(ids(games)).toEqual(before);
  });
});

describe("prateleira", () => {
  const mk = (n: number) => Array.from({ length: n }, (_, i) => g(`p${i}`, { playingNow: true }));
  it("0 jogos", () => expect(playingShelf([g("x")])).toEqual([]));
  it("2 jogos", () => expect(playingShelf(mk(2))).toHaveLength(2));
  it("5 jogos viram 3", () => expect(playingShelf(mk(5))).toHaveLength(3));
});
