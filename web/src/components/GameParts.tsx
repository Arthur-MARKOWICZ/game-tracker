import { Link } from "react-router-dom";
import type { Achievement } from "../lib/achievements";
import type { Game } from "../lib/games";

// Abaixo de 1 h não arredonda para "0 h": 0 hora exata é o que define "Nunca jogados".
export const formatHours = (h: number) => (h > 0 && h < 1 ? "<1 h" : `${Math.round(h).toLocaleString("pt-BR")} h`);
export const formatPercent = (p: number | null | undefined) => (p == null ? "—" : `${Math.floor(p)}%`);

export function Cover({ game }: { game: Pick<Game, "name" | "imageUrl"> }) {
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

// readOnly: jogo de amigo, sem link (o detalhe só existe para jogos próprios).
export function GameRow({ game, readOnly = false }: { game: Game; readOnly?: boolean }) {
  const cells = (
    <>
      <Cover game={game} />
      <span className="name">{game.name}</span>
      <span className="hours mono">{formatHours(game.hoursPlayed)}</span>
      <Progress game={game} />
      <span className="pct mono">{formatPercent(game.completionPercent)}</span>
    </>
  );
  return (
    <li className={`game${game.completionPercent === 100 ? " done" : ""}`}>
      {readOnly ? <div className="gamelink">{cells}</div> : <Link to={`/games/${encodeURIComponent(game.id)}`} className="gamelink">{cells}</Link>}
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
            <Link to={`/games/${encodeURIComponent(g.id)}`} className="cardlink">
              <Cover game={g} />
              <div className="row">
                <span className="name title">{g.name}</span>
                <span className="mono">{formatHours(g.hoursPlayed)} · {formatPercent(g.completionPercent)}</span>
              </div>
            </Link>
            <Progress game={g} />
          </article>
        ))}
      </div>
    </section>
  );
}

export function AchievementItem({ a }: { a: Achievement }) {
  const description = a.description || (a.hidden && !a.unlocked ? "Conquista oculta" : "");
  return (
    <li className={`ach${a.unlocked ? "" : " locked"}`}>
      <div className="cover" aria-hidden="true">{a.iconUrl ? <img src={a.iconUrl} alt="" loading="lazy" decoding="async" /> : a.name.charAt(0).toUpperCase()}</div>
      <div className="txt">
        <span className="name">{a.name}</span>
        {description && <span className="desc">{description}</span>}
      </div>
      <div className="meta mono">
        {a.unlocked && a.unlockedAt && <span>{new Date(a.unlockedAt).toLocaleDateString("pt-BR")}</span>}
        {a.rarityPercent != null && <span>{a.rarityPercent.toFixed(1).replace(".", ",")}% dos jogadores</span>}
      </div>
    </li>
  );
}
