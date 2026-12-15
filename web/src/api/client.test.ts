import { afterEach, expect, it, vi } from "vitest";

afterEach(() => vi.unstubAllGlobals());

it("envia o cookie de sessão (credentials include) nas chamadas", async () => {
  const fetchMock = vi.fn(async (_req: Request) => new Response("[]", { status: 200, headers: { "content-type": "application/json" } }));
  vi.stubGlobal("fetch", fetchMock);
  vi.resetModules();
  const { api } = await import("./client");
  // O Request do Node não aceita URL relativa; em produção o baseUrl vazio usa a origem da página.
  await api.GET("/games", { baseUrl: "http://localhost" });
  const req = fetchMock.mock.calls[0]![0];
  expect(req.credentials).toBe("include");
});
