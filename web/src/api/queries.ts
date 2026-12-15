import { useQuery } from "@tanstack/react-query";
import { api, UnauthorizedError } from "./client";

async function unwrap<T>(p: Promise<{ data?: T; response: Response; error?: unknown }>): Promise<T> {
  const { data, response } = await p;
  if (response.status === 401) throw new UnauthorizedError();
  if (!response.ok || data === undefined) throw new Error(`HTTP ${response.status}`);
  return data;
}

const retry = (n: number, e: Error) => !(e instanceof UnauthorizedError) && n < 2;

export const useMe = () => useQuery({ queryKey: ["me"], queryFn: () => unwrap(api.GET("/me")), retry });
export const useGames = () => useQuery({ queryKey: ["games"], queryFn: () => unwrap(api.GET("/games")), retry });
