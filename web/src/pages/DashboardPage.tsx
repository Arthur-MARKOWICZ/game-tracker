import { Link, Navigate } from "react-router-dom";
import { UnauthorizedError } from "../api/client";
import { usePlaytimeStats } from "../api/queries";
import { Cover, formatHours } from "../components/GameParts";
import { weekLabel, type PlaytimeStats } from "../lib/stats";

export function DashboardPage() {
  const stats = usePlaytimeStats();
  if (stats.error instanceof UnauthorizedError) return <Navigate to="/login" replace />;

  return (
    <main className="main detail">
      <Link to="/" className="btn back">← Biblioteca</Link>
      <header className="head"><h1>Dashboard</h1></header>
      {stats.isPending ? (
        <p className="state" role="status">Carregando horas…</p>
      ) : stats.isError ? (
        <div className="state" role="alert">
          <p>Não foi possível carregar o dashboard.</p>
          <button className="btn primary" onClick={() => stats.refetch()}>Tentar de novo</button>
        </div>
      ) : (
        <>
          <section aria-labelledby="weeks-title">
            <h2 id="weeks-title" className="eyebrow">Horas por semana</h2>
            <WeeksChart weeks={stats.data.weeks} />
          </section>
          <section aria-labelledby="top-title">
            <h2 id="top-title" className="eyebrow">Mais jogados</h2>
            {stats.data.topGames.length === 0 ? (
              <p className="state">Nenhum jogo com horas ainda.</p>
            ) : (
              <ul className="list">
                {stats.data.topGames.map((g) => (
                  <li key={g.id} className="game">
                    <Link to={`/games/${encodeURIComponent(g.id)}`} className="gamelink">
                      <Cover game={g} />
                      <span className="name">{g.name}</span>
                      <span className="hours mono">{formatHours(g.hours)}</span>
                    </Link>
                  </li>
                ))}
              </ul>
            )}
          </section>
        </>
      )}
    </main>
  );
}

const W = 40, H = 140;

function WeeksChart({ weeks }: { weeks: PlaytimeStats["weeks"] }) {
  const max = Math.max(...weeks.map((w) => w.hours));
  if (!(max > 0)) return <p className="state">Ainda não há histórico de horas.</p>;
  const fmt = (h: number) => `${h.toLocaleString("pt-BR", { maximumFractionDigits: 1 })} h`;
  return (
    <>
      <svg className="chart" viewBox={`0 0 ${weeks.length * W} ${H + 20}`} role="img" aria-label="Horas jogadas por semana">
        {weeks.map((w, i) => {
          const h = (w.hours / max) * H;
          return (
            <g key={w.weekStart}>
              <title>{`${weekLabel(w.weekStart)}: ${fmt(w.hours)}`}</title>
              <rect className="barfill" x={i * W + 6} y={H - h} width={W - 12} height={h} rx={2} />
              <text x={i * W + W / 2} y={H + 14} textAnchor="middle">{weekLabel(w.weekStart)}</text>
            </g>
          );
        })}
      </svg>
      <ul className="sr">
        {weeks.map((w) => <li key={w.weekStart}>{`Semana de ${weekLabel(w.weekStart)}: ${fmt(w.hours)}`}</li>)}
      </ul>
    </>
  );
}
