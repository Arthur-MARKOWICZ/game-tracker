import { QueryClient, QueryClientProvider } from "@tanstack/react-query";
import { render, screen, waitFor, within } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { MemoryRouter, Route, Routes } from "react-router-dom";
import { beforeEach, describe, expect, it, vi } from "vitest";
import type { Game } from "../lib/games";
import { LibraryPage } from "./LibraryPage";
import { LoginPage } from "./LoginPage";

const GET = vi.hoisted(() => vi.fn());
vi.mock("../api/client", async (orig) => ({ ...(await orig<typeof import("../api/client")>()), api: { GET } }));

const g = (id: string, o: Partial<Game> = {}): Game => ({
  id, provider: "steam", name: id, hoursPlayed: 10, playingNow: false, completionPercent: 50, ...o,
});
const me = (gameDetailsPublic = true) => ({ id: "u", steamId: "1", displayName: "Ana", gameDetailsPublic });
const reply = (status: number, data?: unknown) => ({ data, response: { status, ok: status >= 200 && status < 300 } });

function setup(opts: { games?: Game[]; me?: unknown; gamesStatus?: number; meStatus?: number } = {}) {
  GET.mockImplementation(async (path: string) =>
    path === "/me"
      ? reply(opts.meStatus ?? 200, opts.me ?? me())
      : reply(opts.gamesStatus ?? 200, opts.games ?? []),
  );
  const client = new QueryClient({ defaultOptions: { queries: { retryDelay: 0 } } });
  return render(
    <QueryClientProvider client={client}>
      <MemoryRouter initialEntries={["/"]}>
        <Routes>
          <Route path="/" element={<LibraryPage />} />
          <Route path="/login" element={<LoginPage />} />
        </Routes>
      </MemoryRouter>
    </QueryClientProvider>,
  );
}

beforeEach(() => { GET.mockReset(); localStorage.clear(); });

describe("login", () => {
  it("a ação de entrar aponta para o início do login Steam", () => {
    render(<MemoryRouter><LoginPage /></MemoryRouter>);
    expect(screen.getByRole("link", { name: "Entrar com a Steam" })).toHaveAttribute("href", "/auth/steam/login");
  });
  it("401 leva para a tela de login", async () => {
    setup({ gamesStatus: 401, meStatus: 401 });
    expect(await screen.findByRole("link", { name: "Entrar com a Steam" })).toBeInTheDocument();
  });
});

it("tem link para o dashboard", async () => {
  setup({ games: [g("a")] });
  expect(await screen.findByRole("link", { name: "Dashboard" })).toHaveAttribute("href", "/dashboard");
});

describe("aviso de perfil privado", () => {
  it("aparece quando gameDetailsPublic é falso", async () => {
    setup({ me: me(false), games: [g("a")] });
    expect(await screen.findByRole("alert")).toHaveTextContent("Detalhes do jogo");
  });
  it("não aparece quando é verdadeiro", async () => {
    setup({ games: [g("a")] });
    await screen.findByText("a");
    expect(screen.queryByRole("alert")).not.toBeInTheDocument();
  });
});

describe("linha da lista", () => {
  it("jogo com conquistas: horas, barra e percentual em texto", async () => {
    setup({ games: [g("Hades", { hoursPlayed: 142.3, completionPercent: 64 })] });
    await screen.findByText("Hades");
    const bar = screen.getByRole("progressbar", { name: /Hades/ });
    expect(bar).toHaveAttribute("aria-valuenow", "64");
    expect(screen.getByText("64%")).toBeVisible();
    expect(screen.getByText("142 h")).toBeVisible();
  });
  it("jogo sem conquistas mostra — e nenhuma barra", async () => {
    setup({ games: [g("Zen", { completionPercent: null })] });
    await screen.findByText("Zen");
    expect(screen.getByText("—")).toBeVisible();
    expect(screen.queryByRole("progressbar")).not.toBeInTheDocument();
  });
  it("jogo sem capa mostra a inicial", async () => {
    setup({ games: [g("Celeste")] });
    await screen.findByText("Celeste");
    expect(screen.getByText("C")).toBeInTheDocument();
  });
  it("jogo 100% é destacado como concluído", async () => {
    setup({ games: [g("Done", { completionPercent: 100 })] });
    const row = (await screen.findByText("Done")).closest("li")!;
    expect(row).toHaveClass("done");
  });
});

describe("prateleira", () => {
  it("mostra até 3 jogos em andamento", async () => {
    setup({ games: Array.from({ length: 5 }, (_, i) => g(`P${i}`, { playingNow: true })) });
    const shelf = (await screen.findByRole("heading", { name: "Jogando agora" })).closest("section")!;
    expect(within(shelf).getAllByRole("article")).toHaveLength(3);
  });
  it("não aparece sem jogos em andamento", async () => {
    setup({ games: [g("a")] });
    await screen.findByText("a");
    expect(screen.queryByRole("heading", { name: "Jogando agora" })).not.toBeInTheDocument();
  });
});

describe("filtros, ordenação e estados", () => {
  const games = [g("Alfa", { hoursPlayed: 1, completionPercent: 100 }), g("Beta", { hoursPlayed: 9, completionPercent: 30 })];
  const names = () => screen.getAllByRole("listitem").map((li) => li.querySelector(".name")?.textContent);

  it("filtro 100% e contagens", async () => {
    setup({ games });
    await screen.findByText("Alfa");
    const btn = screen.getByRole("button", { name: /100% concluídos/ });
    expect(btn).toHaveTextContent("1");
    await userEvent.click(btn);
    expect(names()).toEqual(["Alfa"]);
    expect(screen.getByRole("button", { name: /Todos os jogos/ })).toHaveTextContent("2");
  });
  it("ordena por horas decrescente por padrão e muda para nome", async () => {
    setup({ games });
    await screen.findByText("Alfa");
    expect(names()).toEqual(["Beta", "Alfa"]);
    await userEvent.selectOptions(screen.getByLabelText("Ordenar"), "name:asc");
    expect(names()).toEqual(["Alfa", "Beta"]);
  });
  it("filtro sem resultados mostra mensagem de vazio", async () => {
    setup({ games });
    await screen.findByText("Alfa");
    await userEvent.click(screen.getByRole("button", { name: /Nunca jogados/ }));
    expect(screen.getByText("Nenhum jogo nesta coleção.")).toBeVisible();
  });
  it("mostra carregamento enquanto a lista não chega", () => {
    GET.mockImplementation(() => new Promise(() => {}));
    setup();
    expect(screen.getByRole("status")).toHaveTextContent("Carregando");
  });
  it("erro da API oferece tentar de novo", async () => {
    setup({ gamesStatus: 500 });
    const retry = await screen.findByRole("button", { name: "Tentar de novo" });
    GET.mockImplementation(async (p: string) => (p === "/me" ? reply(200, me()) : reply(200, games)));
    await userEvent.click(retry);
    await waitFor(() => expect(screen.getByText("Alfa")).toBeVisible());
  });
});

describe("tema", () => {
  it("trocar para Meia-noite muda o tema e persiste", async () => {
    setup({ games: [g("a")] });
    await screen.findByText("a");
    await userEvent.selectOptions(screen.getByLabelText("Tema"), "midnight");
    expect(document.documentElement.dataset.theme).toBe("midnight");
    expect(localStorage.getItem("gt-theme")).toBe("midnight");
  });
});
