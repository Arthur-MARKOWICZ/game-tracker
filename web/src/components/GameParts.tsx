import type { Game } from "../lib/games";

// Abaixo de 1 h não arredonda para "0 h": 0 hora exata é o que define "Nunca jogados".
export const formatHours = (h: number) => (h > 0 && h < 1 ? "<1 h" : `${Math.round(h).toLocaleString("pt-BR")} h`);
export const formatPercent = (p: number | null | undefined) => (p == null ? "—" : `${Math.floor(p)}%`);

export function Cover({ game }: { game: Game }) {
  return (
    <div className="cover" aria-hidden="true">
      {game.imageUrl ? <img src={game.imageUrl} alt="" loading="lazy" decoding="async" /> : game.name.charAt(0).toUpperCase()}
    </div>
  );
}

export function Progress({ game }: { game: Game }) {
  const p = game.completionPercent;
  if (p == null) return <div className="bar" aria-hidden="true" />;
  return (
    <div className="bar" role="progressbar" aria-label={`Conquistas de ${game.name}`} aria-valuemin={0} aria-valuemax={100} aria-valuenow={Math.floor(p)}>
      <i style={{ width: `${p}%` }} />
    </div>
  );
}

export function GameRow({ game }: { game: Game }) {
  return (
    <li className={`game${game.completionPercent === 100 ? " done" : ""}`}>
      <Cover game={game} />
      <span className="name">{game.name}</span>
      <span className="hours mono">{formatHours(game.hoursPlayed)}</span>
      <Progress game={game} />
      <span className="pct mono">{formatPercent(game.completionPercent)}</span>
    </li>
  );
}

export function Shelf({ games }: { games: Game[] }) {
  if (games.length === 0) return null;
  return (
    <section aria-labelledby="shelf-title">
      <h2 id="shelf-title" className="eyebrow">Jogando agora</h2>
      <div className="shelf">
        {games.map((g) => (
          <article key={g.id} className={`card${g.completionPercent === 100 ? " done" : ""}`}>
            <Cover game={g} />
            <div className="row">
              <span className="name title">{g.name}</span>
              <span className="mono">{formatHours(g.hoursPlayed)} · {formatPercent(g.completionPercent)}</span>
            </div>
            <Progress game={g} />
          </article>
        ))}
      </div>
    </section>
  );
}
