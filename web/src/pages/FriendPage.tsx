import { Link, Navigate, useParams } from "react-router-dom";
import { NotFoundError, UnauthorizedError } from "../api/client";
import { useFriendGames, useFriends, useSharedGames } from "../api/queries";
import { Cover, GameRow, formatHours, formatPercent } from "../components/GameParts";

export function FriendPage() {
  const { userId = "" } = useParams();
  const games = useFriendGames(userId);
  const shared = useSharedGames(userId);
  const name = useFriends().data?.find((f) => f.id === userId)?.displayName;

  if (games.error instanceof UnauthorizedError || shared.error instanceof UnauthorizedError) return <Navigate to="/login" replace />;
  const notFound = games.error instanceof NotFoundError || shared.error instanceof NotFoundError;

  return (
    <main className="main detail">
      <Link to="/friends" className="btn back">← Amigos</Link>
      {notFound ? (
        <p className="state">Amigo não encontrado. <Link to="/friends">Voltar para amigos</Link></p>
      ) : games.isError || shared.isError ? (
        <div className="state" role="alert">
          <p>Não foi possível carregar os jogos do amigo.</p>
          <button className="btn primary" onClick={() => { games.refetch(); shared.refetch(); }}>Tentar de novo</button>
        </div>
      ) : !games.data || !shared.data ? (
        <p className="state" role="status">Carregando jogos…</p>
      ) : (
        <>
          <header className="head"><h1>{name ? `Jogos de ${name}` : "Jogos do amigo"}</h1></header>
          <section aria-label="Jogos em comum">
            <h2 className="eyebrow">Jogos em comum ({shared.data.length})</h2>
            {shared.data.length === 0 ? (
              <p className="state">Vocês não têm jogos em comum.</p>
            ) : (
              <ul className="list" style={{ listStyle: "none", margin: 0, padding: 0 }}>
                {shared.data.map((g) => (
                  <li key={g.gameId} className="game">
                    <Link to={`/friends/${encodeURIComponent(userId)}/games/${encodeURIComponent(g.gameId)}`} className="gamelink">
                      <Cover game={g} />
                      <span className="name">{g.name}</span>
                      <span className="hours wide mono">Você: {formatHours(g.mine.hoursPlayed)} · {formatPercent(g.mine.completionPercent)}</span>
                      <span className="hours wide mono">Amigo: {formatHours(g.theirs.hoursPlayed)} · {formatPercent(g.theirs.completionPercent)}</span>
                    </Link>
                  </li>
                ))}
              </ul>
            )}
          </section>
          <section aria-label="Todos os jogos">
            <h2 className="eyebrow">Todos os jogos ({games.data.length})</h2>
            {games.data.length === 0 ? (
              <p className="state">Seu amigo ainda não tem jogos sincronizados.</p>
            ) : (
              <ul className="list" style={{ listStyle: "none", margin: 0, padding: 0 }}>
                {games.data.map((g) => <GameRow key={g.id} game={g} readOnly />)}
              </ul>
            )}
          </section>
        </>
      )}
    </main>
  );
}
