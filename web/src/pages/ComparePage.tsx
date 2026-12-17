import { Link, Navigate, useParams } from "react-router-dom";
import { NotFoundError, UnauthorizedError } from "../api/client";
import { useComparison } from "../api/queries";

type Side = { unlocked: boolean; unlockedAt?: string | null };

function SideCell({ label, s }: { label: string; s: Side }) {
  return (
    <span className={`side-cell${s.unlocked ? "" : " locked"}`}>
      {label}: {s.unlocked ? `✓ desbloqueada${s.unlockedAt ? ` em ${new Date(s.unlockedAt).toLocaleDateString("pt-BR")}` : ""}` : "✗ bloqueada"}
    </span>
  );
}

export function ComparePage() {
  const { userId = "", gameId = "" } = useParams();
  const cmp = useComparison(userId, gameId);
  if (cmp.error instanceof UnauthorizedError) return <Navigate to="/login" replace />;
  const back = <Link to={`/friends/${encodeURIComponent(userId)}`} className="btn back">← Amigo</Link>;

  if (cmp.error instanceof NotFoundError) {
    return <main className="main detail">{back}<p className="state">Comparação não encontrada.</p></main>;
  }
  if (cmp.isError) {
    return (
      <main className="main detail">{back}
        <div className="state" role="alert">
          <p>Não foi possível carregar a comparação.</p>
          <button className="btn primary" onClick={() => cmp.refetch()}>Tentar de novo</button>
        </div>
      </main>
    );
  }
  if (!cmp.data) return <main className="main detail">{back}<p className="state" role="status">Carregando comparação…</p></main>;

  const mine = cmp.data.filter((a) => a.mine.unlocked).length;
  const theirs = cmp.data.filter((a) => a.theirs.unlocked).length;
  return (
    <main className="main detail">
      {back}
      <header className="head"><h1>Comparação de conquistas</h1></header>
      <p className="mono" aria-label="Contagem">Você: {mine} · Amigo: {theirs} · Total: {cmp.data.length}</p>
      {cmp.data.length === 0 ? (
        <p className="state">Este jogo não tem conquistas.</p>
      ) : (
        <ul className="achievements">
          {cmp.data.map((a) => (
            <li key={a.id} className="ach">
              <div className="cover" aria-hidden="true">{a.iconUrl ? <img src={a.iconUrl} alt="" loading="lazy" decoding="async" /> : a.name.charAt(0).toUpperCase()}</div>
              <div className="txt">
                <span className="name">{a.name}</span>
                {(a.description || a.hidden) && <span className="desc">{a.description || "Conquista oculta"}</span>}
              </div>
              <div className="meta mono">
                <SideCell label="Você" s={a.mine} />
                <SideCell label="Amigo" s={a.theirs} />
              </div>
            </li>
          ))}
        </ul>
      )}
    </main>
  );
}
