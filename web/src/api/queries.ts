import { useMutation, useQuery, useQueryClient } from "@tanstack/react-query";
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

// Amigos: todas as chaves começam em ["friends"], então uma invalidação atualiza tudo.
export class HttpError extends Error {
  constructor(readonly status: number) {
    super(`HTTP ${status}`);
  }
}

export const useFriends = () => useQuery({ queryKey: ["friends", "list"], queryFn: () => unwrap(api.GET("/friends")), retry });
export const useFriendRequests = () =>
  useQuery({ queryKey: ["friends", "requests"], queryFn: () => unwrap(api.GET("/friends/requests")), retry });
export const useFriendGames = (userId: string) =>
  useQuery({
    queryKey: ["friends", userId, "games"],
    queryFn: () => unwrap(api.GET("/friends/{userId}/games", { params: { path: { userId } } })),
    retry,
  });
export const useSharedGames = (userId: string) =>
  useQuery({
    queryKey: ["friends", userId, "shared"],
    queryFn: () => unwrap(api.GET("/friends/{userId}/shared-games", { params: { path: { userId } } })),
    retry,
  });
export const useComparison = (userId: string, gameId: string) =>
  useQuery({
    queryKey: ["friends", userId, "compare", gameId],
    queryFn: () =>
      unwrap(api.GET("/friends/{userId}/shared-games/{gameId}/achievements", { params: { path: { userId, gameId } } })),
    retry,
  });

async function check(p: Promise<{ response: Response }>) {
  const { response } = await p;
  if (response.status === 401) throw new UnauthorizedError();
  if (!response.ok) throw new HttpError(response.status);
}

export function useFriendActions() {
  const qc = useQueryClient();
  const done = { onSettled: () => qc.invalidateQueries({ queryKey: ["friends"] }) };
  return {
    send: useMutation({ mutationFn: (steamId: string) => check(api.POST("/friends/requests", { body: { steamId } })), ...done }),
    accept: useMutation({
      mutationFn: (userId: string) => check(api.POST("/friends/requests/{userId}/accept", { params: { path: { userId } } })),
      ...done,
    }),
    remove: useMutation({
      mutationFn: (userId: string) => check(api.DELETE("/friends/{userId}", { params: { path: { userId } } })),
      ...done,
    }),
  };
}
