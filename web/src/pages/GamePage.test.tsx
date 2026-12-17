import { QueryClient, QueryClientProvider } from "@tanstack/react-query";
import { render, screen } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { MemoryRouter, Route, Routes } from "react-router-dom";
import { beforeEach, describe, expect, it, vi } from "vitest";
import type { Achievement } from "../lib/achievements";
import type { Game } from "../lib/games";
import { GamePage } from "./GamePage";
import { LibraryPage } from "./LibraryPage";
import { LoginPage } from "./LoginPage";

const GET = vi.hoisted(() => vi.fn());
vi.mock("../api/client", async (orig) => ({ ...(await orig<typeof import("../api/client")>()), api: { GET } }));

const game: Game = { id: "7", provider: "steam", name: "Hades", hoursPlayed: 12, playingNow: true, completionPercent: 50, achievementsUnlocked: 1, achievementsTotal: 2 };
const ach = (id: string, o: Partial<Achievement> = {}): Achievement => ({ id, name: id, unlocked: false, ...o });
const reply = (status: number, data?: unknown) => ({ data, response: { status, ok: status >= 200 && status < 300 } });

function setup(opts: { games?: Game[]; ach?: Achievement[]; achStatus?: number; gamesStatus?: number } = {}) {
  GET.mockImplementation(async (path: string) => {
    if (path === "/me") return reply(200, { id: "u", steamId: "1", displayName: "Ana", gameDetailsPublic: true });
    if (path === "/games") return reply(opts.gamesStatus ?? 200, opts.games ?? [game]);
    return reply(opts.achStatus ?? 200, opts.ach ?? []);
  });
  const client = new QueryClient({ defaultOptions: { queries: { retryDelay: 0 } } });
  return render(
    <QueryClientProvider client={client}>
      <MemoryRouter initialEntries={["/games/7"]}>
        <Routes>
          <Route path="/games/:gameId" element={<GamePage />} />
          <Route path="/login" element={<LoginPage />} />
          <Route path="/" element={<LibraryPage />} />
        </Routes>
      </MemoryRouter>
    </QueryClientProvider>,
  );
}

beforeEach(() => { GET.mockReset(); localStorage.clear(); });

describe("detalhe do jogo", () => {
  it("mostra cabeçalho e separa desbloqueadas de bloqueadas", async () => {
    setup({ ach: [
      ach("A1", { unlocked: true, unlockedAt: "2026-01-02T12:00:00Z", description: "feito", rarityPercent: 12.5 }),
      ach("B1", { hidden: true }),
      ach("B2", { description: "d" }),
    ] });
    expect(await screen.findByRole("heading", { name: "Hades" })).toBeInTheDocument();
    expect(screen.getByText(/1 de 2 conquistas/)).toBeInTheDocument();
    expect(screen.getByRole("progressbar")).toHaveAttribute("aria-valuenow", "50");
    expect(await screen.findByRole("region", { name: "Desbloqueadas" })).toHaveTextContent("12,5% dos jogadores");
    expect(screen.getByRole("region", { name: "Bloqueadas" })).toHaveTextContent("Conquista oculta");
  });
  it("sem raridade, o item não mostra percentual", async () => {
    setup({ ach: [ach("B2")] });
    await screen.findByRole("region", { name: "Bloqueadas" });
    expect(screen.queryByText(/dos jogadores/)).toBeNull();
  });
  it("omite seção vazia", async () => {
    setup({ ach: [ach("B2")] });
    await screen.findByRole("region", { name: "Bloqueadas" });
    expect(screen.queryByRole("region", { name: "Desbloqueadas" })).toBeNull();
  });
  it("jogo sem conquistas", async () => {
    setup({ games: [{ ...game, completionPercent: null, achievementsTotal: 0, achievementsUnlocked: 0 }] });
    expect(await screen.findByText("Este jogo não tem conquistas.")).toBeInTheDocument();
    expect(screen.getByText(/· —/)).toBeInTheDocument();
  });
  it("jogo inexistente", async () => {
    setup({ games: [] });
    expect(await screen.findByText("Jogo não encontrado.")).toBeInTheDocument();
  });
  it("404 nas conquistas", async () => {
    setup({ achStatus: 404 });
    expect(await screen.findByText("Jogo não encontrado.")).toBeInTheDocument();
  });
  it("401 leva ao login", async () => {
    setup({ gamesStatus: 401, achStatus: 401 });
    expect(await screen.findByRole("link", { name: "Entrar com a Steam" })).toBeInTheDocument();
  });
  it("erro nas conquistas permite tentar de novo", async () => {
    setup({ achStatus: 500 });
    const btn = await screen.findByRole("button", { name: "Tentar de novo" });
    GET.mockImplementation(async (path: string) => path === "/games" ? reply(200, [game]) : reply(200, [ach("X")]));
    await userEvent.click(btn);
    expect(await screen.findByRole("region", { name: "Bloqueadas" })).toBeInTheDocument();
  });
  it("navega da biblioteca ao detalhe e volta", async () => {
    setup();
    await userEvent.click(await screen.findByRole("link", { name: "← Biblioteca" }));
    await userEvent.click((await screen.findAllByRole("link", { name: /Hades/ }))[0]!);
    expect(await screen.findByRole("heading", { name: "Hades" })).toBeInTheDocument();
    await userEvent.click(screen.getByRole("link", { name: "← Biblioteca" }));
    expect(await screen.findByRole("heading", { name: "Biblioteca" })).toBeInTheDocument();
  });
});
