/// <reference types="vitest/config" />
import { defineConfig } from "vite";
import react from "@vitejs/plugin-react";

// Em dev o proxy mantém o cookie de sessão no mesmo domínio da API.
const proxied = ["/auth", "/me", "/games", "/friends", "/stats", "/integrations", "/health"];
// /auth é navegação do navegador de verdade (login Steam e callback): nunca cai no SPA.
const spaFallback = (p: string) => p !== "/auth";

export default defineConfig({
  plugins: [react()],
  server: {
    // Navegação do navegador (Accept: text/html) fica com o SPA, para rotas como /games/123 sobreviverem a um reload.
    proxy: Object.fromEntries(
      proxied.map((p) => [
        p,
        {
          target: "http://localhost:8080",
          bypass: (req: { headers: { accept?: string } }) =>
            spaFallback(p) && req.headers.accept?.includes("text/html") ? "/index.html" : undefined,
        },
      ]),
    ),
  },
  test: {
    environment: "jsdom",
    globals: true,
    setupFiles: ["src/test/setup.ts"],
  },
});
