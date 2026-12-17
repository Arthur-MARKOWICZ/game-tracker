import { useQuery } from "@tanstack/react-query";
import { api, NotFoundError, UnauthorizedError } from "./client";

async function unwrap<T>(p: Promise<{ data?: T; response: Response; error?: unknown }>): Promise<T> {
  const { data, response } = await p;
  if (response.status === 401) throw new UnauthorizedError();
  if (response.status === 404) throw new NotFoundError();
  if (!response.ok || data === undefined) throw new Error(`HTTP ${response.status}`);
  return data;
}

const retry = (n: number, e: Error) => !(e instanceof UnauthorizedError) && !(e instanceof NotFoundError) && n < 2;

export const useMe = () => useQuery({ queryKey: ["me"], queryFn: () => unwrap(api.GET("/me")), retry });
export const useGames = () => useQuery({ queryKey: ["games"], queryFn: () => unwrap(api.GET("/games")), retry });
export const useAchievements = (gameId: string, enabled = true) =>
  useQuery({
    queryKey: ["achievements", gameId],
    queryFn: () => unwrap(api.GET("/games/{gameId}/achievements", { params: { path: { gameId } } })),
    retry,
    enabled,
  });
export const usePlaytimeStats = () =>
  useQuery({ queryKey: ["playtime-stats"], queryFn: () => unwrap(api.GET("/stats/playtime")), retry });
