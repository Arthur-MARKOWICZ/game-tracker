import createClient from "openapi-fetch";
import type { paths } from "./schema";

// Cookie de sessão HttpOnly: o navegador só o envia com credentials "include".
export const api = createClient<paths>({ baseUrl: "", credentials: "include" });

export class UnauthorizedError extends Error {}

export class NotFoundError extends Error {}
