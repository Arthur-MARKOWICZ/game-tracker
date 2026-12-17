import { QueryClient, QueryClientProvider } from "@tanstack/react-query";
import { render, screen } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { MemoryRouter, Route, Routes } from "react-router-dom";
import { beforeEach, describe, expect, it, vi } from "vitest";
import type { PlaytimeStats } from "../lib/stats";
import { DashboardPage } from "./DashboardPage";
import { LoginPage } from "./LoginPage";

const GET = vi.hoisted(() => vi.fn());
vi.mock("../api/client", async (orig) => ({ ...(await orig<typeof import("../api/client")>()), api: { GET } }));

const reply = (status: number, data?: unknown) => ({ data, response: { status, ok: status >= 200 && status < 300 } });
const weeks = (hours: (i: number) => number) =>
  Array.from({ length: 12 }, (_, i) => ({ weekStart: `2026-${i < 3 ? "10" : "11"}-${String(i + 1).padStart(2, "0")}`, hours: hours(i) }));
const stats: PlaytimeStats = { weeks: weeks((i) => i), topGames: [{ id: "7", name: "Hades", hours: 12 }, { id: "8", name: "Celeste", hours: 3 }] };

function setup(res: ReturnType<typeof reply>) {
  GET.mockResolvedValue(res);
  const client = new QueryClient({ defaultOptions: { queries: { retryDelay: 0 } } });
  return render(
    <QueryClientProvider client={client}>
      <MemoryRouter initialEntries={["/dashboard"]}>
        <Routes>
          <Route path="/dashboard" element={<DashboardPage />} />
          <Route path="/login" element={<LoginPage />} />
        </Routes>
      </MemoryRouter>
    </QueryClientProvider>,
  );
}

beforeEach(() => GET.mockReset());

describe("DashboardPage", () => {
  it("mostra 12 barras e o ranking com links", async () => {
    const { container } = setup(reply(200, stats));
    expect(await screen.findByRole("img", { name: "Horas jogadas por semana" })).toBeInTheDocument();
    expect(container.querySelectorAll("rect.barfill")).toHaveLength(12);
    expect(screen.getByText("Semana de 12/11: 11 h")).toBeInTheDocument();
    const links = screen.getAllByRole("link", { name: /Hades|Celeste/ });
    expect(links.map((l) => l.getAttribute("href"))).toEqual(["/games/7", "/games/8"]);
  });

  it("avisa quando não há horas", async () => {
    setup(reply(200, { weeks: weeks(() => 0), topGames: [] }));
    expect(await screen.findByText("Ainda não há histórico de horas.")).toBeInTheDocument();
    expect(screen.getByText("Nenhum jogo com horas ainda.")).toBeInTheDocument();
  });

  it("erro com tentar de novo", async () => {
    setup(reply(500));
    const retry = await screen.findByRole("button", { name: "Tentar de novo" });
    const before = GET.mock.calls.length;
    await userEvent.click(retry);
    await vi.waitFor(() => expect(GET.mock.calls.length).toBeGreaterThan(before));
  });

  it("401 leva ao login", async () => {
    setup(reply(401));
    expect(await screen.findByText("Entrar com a Steam")).toBeInTheDocument();
    expect(screen.queryByText("Dashboard")).not.toBeInTheDocument();
  });
});
