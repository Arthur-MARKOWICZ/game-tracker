import { QueryClient, QueryClientProvider } from "@tanstack/react-query";
import { render, screen, waitFor } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { MemoryRouter, Route, Routes } from "react-router-dom";
import { beforeEach, describe, expect, it, vi } from "vitest";
import { Sidebar } from "../components/Sidebar";
import { ComparePage } from "./ComparePage";
import { FriendPage } from "./FriendPage";
import { FriendsPage } from "./FriendsPage";
import { LoginPage } from "./LoginPage";

const m = vi.hoisted(() => ({ GET: vi.fn(), POST: vi.fn(), DELETE: vi.fn() }));
vi.mock("../api/client", async (orig) => ({ ...(await orig<typeof import("../api/client")>()), api: m }));

const reply = (status: number, data?: unknown) => ({ data, response: { status, ok: status >= 200 && status < 300 } });

function render_(path: string) {
  const client = new QueryClient({ defaultOptions: { queries: { retryDelay: 0 } } });
  return render(
    <QueryClientProvider client={client}>
      <MemoryRouter initialEntries={[path]}>
        <Routes>
          <Route path="/friends" element={<FriendsPage />} />
          <Route path="/friends/:userId" element={<FriendPage />} />
          <Route path="/friends/:userId/games/:gameId" element={<ComparePage />} />
          <Route path="/login" element={<LoginPage />} />
        </Routes>
      </MemoryRouter>
    </QueryClientProvider>,
  );
}

let friends: { id: string; displayName: string }[];
let requests: { incoming: typeof friends; outgoing: typeof friends };

beforeEach(() => {
  Object.values(m).forEach((f) => f.mockReset());
  friends = [];
  requests = { incoming: [], outgoing: [] };
  m.GET.mockImplementation(async (path: string) => {
    if (path === "/friends") return reply(200, friends);
    if (path === "/friends/requests") return reply(200, requests);
    return reply(404);
  });
});

describe("tela de amigos", () => {
  it("mostra estado vazio e o aviso de privacidade", async () => {
    render_("/friends");
    expect(await screen.findByText(/ainda não tem amigos/)).toBeInTheDocument();
    expect(screen.getByText(/passa a ver seus jogos, horas e conquistas/)).toBeInTheDocument();
  });

  it("envia pedido, limpa o campo e atualiza os enviados", async () => {
    m.POST.mockImplementation(async () => {
      requests = { incoming: [], outgoing: [{ id: "u2", displayName: "Bia" }] };
      return reply(201);
    });
    render_("/friends");
    const input = await screen.findByLabelText("SteamID do amigo");
    await userEvent.type(input, "7656");
    await userEvent.click(screen.getByRole("button", { name: "Enviar pedido" }));
    expect(await screen.findByText("Bia")).toBeInTheDocument();
    expect(m.POST).toHaveBeenCalledWith("/friends/requests", { body: { steamId: "7656" } });
    expect(input).toHaveValue("");
  });

  it("mostra mensagem legível para 404 e 409 sem alterar listas", async () => {
    render_("/friends");
    const input = await screen.findByLabelText("SteamID do amigo");
    m.POST.mockResolvedValueOnce(reply(404));
    await userEvent.type(input, "1");
    await userEvent.click(screen.getByRole("button", { name: "Enviar pedido" }));
    expect(await screen.findByRole("alert")).toHaveTextContent(/não encontrado/);
    m.POST.mockResolvedValueOnce(reply(409));
    await userEvent.click(screen.getByRole("button", { name: "Enviar pedido" }));
    await waitFor(() => expect(screen.getByRole("alert")).toHaveTextContent(/Já existe/));
    expect(input).toHaveValue("1");
  });

  it("aceita pedido recebido e o amigo aparece na lista", async () => {
    requests = { incoming: [{ id: "u3", displayName: "Caio" }], outgoing: [] };
    m.POST.mockImplementation(async () => {
      requests = { incoming: [], outgoing: [] };
      friends = [{ id: "u3", displayName: "Caio" }];
      return reply(204);
    });
    render_("/friends");
    await userEvent.click(await screen.findByRole("button", { name: "Aceitar" }));
    expect(await screen.findByRole("link", { name: "Caio" })).toBeInTheDocument();
    expect(screen.queryByRole("button", { name: "Aceitar" })).not.toBeInTheDocument();
    expect(m.POST).toHaveBeenCalledWith("/friends/requests/{userId}/accept", { params: { path: { userId: "u3" } } });
  });

  it("vai ao login sem sessão", async () => {
    m.GET.mockResolvedValue(reply(401));
    render_("/friends");
    expect(await screen.findByRole("link", { name: /Steam/ })).toBeInTheDocument();
  });
});

describe("perfil do amigo", () => {
  it("lista jogos em comum com os dois lados", async () => {
    m.GET.mockImplementation(async (path: string) =>
      path.endsWith("/shared-games")
        ? reply(200, [{ gameId: "g1", provider: "steam", name: "Hades", mine: { hoursPlayed: 10, completionPercent: 50 }, theirs: { hoursPlayed: 20, completionPercent: null } }])
        : reply(200, [{ id: "x", provider: "steam", name: "Outro", hoursPlayed: 1, playingNow: false }]),
    );
    render_("/friends/u2");
    const link = await screen.findByRole("link", { name: /Hades/ });
    expect(link).toHaveTextContent("Você: 10 h · 50%");
    expect(link).toHaveTextContent("Amigo: 20 h · —");
    expect(link).toHaveAttribute("href", "/friends/u2/games/g1");
    expect(screen.getByText("Outro")).toBeInTheDocument();
  });

  it("mostra não encontrado com link para /friends no 404", async () => {
    m.GET.mockResolvedValue(reply(404));
    render_("/friends/u9");
    expect(await screen.findByText(/Amigo não encontrado/)).toBeInTheDocument();
    expect(screen.getByRole("link", { name: "Voltar para amigos" })).toHaveAttribute("href", "/friends");
  });
});

describe("comparação de conquistas", () => {
  it("mostra estado de cada lado e as contagens", async () => {
    m.GET.mockResolvedValue(reply(200, [
      { id: "A", name: "Rara", hidden: false, rarityPercent: 1, mine: { unlocked: true, unlockedAt: "2026-01-02T12:00:00Z" }, theirs: { unlocked: false, unlockedAt: null } },
      { id: "B", name: "Comum", hidden: false, rarityPercent: 50, mine: { unlocked: true, unlockedAt: null }, theirs: { unlocked: true, unlockedAt: null } },
    ]));
    render_("/friends/u2/games/g1");
    expect(await screen.findByLabelText("Contagem")).toHaveTextContent("Você: 2 · Amigo: 1");
    const rara = screen.getByText("Rara").closest("li")!;
    expect(rara).toHaveTextContent("Você: ✓ desbloqueada em");
    expect(rara).toHaveTextContent("Amigo: ✗ bloqueada");
  });

  it("trata erro com nova tentativa", async () => {
    m.GET.mockResolvedValue(reply(500));
    render_("/friends/u2/games/g1");
    expect(await screen.findByRole("alert")).toHaveTextContent(/Não foi possível/);
    expect(screen.getByRole("button", { name: "Tentar de novo" })).toBeInTheDocument();
  });
});

describe("barra lateral", () => {
  it("tem link para /friends", () => {
    const counts = { all: 0, playing: 0, completed: 0, unplayed: 0 } as never;
    render(<MemoryRouter><Sidebar counts={counts} filter="all" onFilter={() => {}} theme="steam" onTheme={() => {}} /></MemoryRouter>);
    expect(screen.getByRole("link", { name: "Amigos" })).toHaveAttribute("href", "/friends");
  });
});
