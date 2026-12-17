import createClient from "openapi-fetch";
import type { paths } from "./schema";

// Vazio = mesma origem (web/proxy do Vite). O app desktop embute a URL HTTPS da API no build.
const base: string = import.meta.env.VITE_API_URL ?? "";

// Cookie de sessão HttpOnly: o navegador só o envia com credentials "include".
export const api = createClient<paths>({ baseUrl: base, credentials: "include" });

// Com API em outra origem, o login precisa saber para onde voltar (origem do app).
export function loginHref(apiBase = base, origin = window.location.origin) {
  return apiBase ? `${apiBase}/auth/steam/login?return=${encodeURIComponent(origin)}` : "/auth/steam/login";
}

export class UnauthorizedError extends Error {}

export class NotFoundError extends Error {}
