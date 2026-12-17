import { Link, Navigate, useParams } from "react-router-dom";
import { NotFoundError, UnauthorizedError } from "../api/client";
import { useAchievements, useGames } from "../api/queries";
import { AchievementItem, Cover, Progress, formatHours, formatPercent } from "../components/GameParts";
import { splitAchievements, type Achievement } from "../lib/achievements";

export function GamePage() {
  const { gameId = "" } = useParams();
  const games = useGames();
  const game = games.data?.find((g) => g.id === gameId);
  const ach = useAchievements(gameId, !!game);

  if (games.error instanceof UnauthorizedError || ach.error instanceof UnauthorizedError) {
    return <Navigate to="/login" replace />;
  }
  const notFound = (games.data && !game) || ach.error instanceof NotFoundError;

  return (
    <main className="main detail">
      <Link to="/" className="btn back">← Biblioteca</Link>
      {notFound ? (
        <p className="state">Jogo não encontrado.</p>
      ) : games.isError ? (
        <div className="state" role="alert">
          <p>Não foi possível carregar o jogo.</p>
          <button className="btn primary" onClick={() => games.refetch()}>Tentar de novo</button>
        </div>
      ) : !game ? (
        <p className="state" role="status">Carregando jogo…</p>
      ) : (
        <>
          <header className={`head hero${game.completionPercent === 100 ? " done" : ""}`}>
            <Cover game={game} />
            <div className="info">
              <h1>{game.name}</h1>
              <p className="mono">
                {formatHours(game.hoursPlayed)} · {formatPercent(game.completionPercent)}
                {game.achievementsTotal ? ` · ${game.achievementsUnlocked ?? 0} de ${game.achievementsTotal} conquistas` : ""}
              </p>
              <Progress game={game} />
            </div>
          </header>
          <Achievements ach={ach} />
        </>
      )}
    </main>
  );
}

function Achievements({ ach }: { ach: ReturnType<typeof useAchievements> }) {
  if (ach.isPending) return <p className="state" role="status">Carregando conquistas…</p>;
  if (ach.isError) {
    return (
      <div className="state" role="alert">
        <p>Não foi possível carregar as conquistas.</p>
        <button className="btn primary" onClick={() => ach.refetch()}>Tentar de novo</button>
      </div>
    );
  }
  if (ach.data.length === 0) return <p className="state">Este jogo não tem conquistas.</p>;
  const { unlocked, locked } = splitAchievements(ach.data);
  return (
    <>
      <Section title="Desbloqueadas" list={unlocked} />
      <Section title="Bloqueadas" list={locked} />
    </>
  );
}

function Section({ title, list }: { title: string; list: Achievement[] }) {
  if (list.length === 0) return null;
  return (
    <section aria-label={title}>
      <h2 className="eyebrow">{title} ({list.length})</h2>
      <ul className="achievements">{list.map((a) => <AchievementItem key={a.id} a={a} />)}</ul>
    </section>
  );
}
