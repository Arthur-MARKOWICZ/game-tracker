import { useMemo, useState } from "react";
import { Link, Navigate } from "react-router-dom";
import { UnauthorizedError } from "../api/client";
import { useGames, useMe } from "../api/queries";
import { GameRow, Shelf } from "../components/GameParts";
import { Sidebar } from "../components/Sidebar";
import { applyFilter, countByFilter, playingShelf, sortGames, type FilterId, type SortKey, type SortOrder } from "../lib/games";
import { useTheme } from "../theme";

const SORTS: { value: string; label: string }[] = [
  { value: "name:asc", label: "Nome ↑" },
  { value: "name:desc", label: "Nome ↓" },
  { value: "hours:desc", label: "Horas ↓" },
  { value: "hours:asc", label: "Horas ↑" },
  { value: "completion:desc", label: "Conclusão ↓" },
  { value: "completion:asc", label: "Conclusão ↑" },
];

export function LibraryPage() {
  const me = useMe();
  const games = useGames();
  const [theme, setTheme] = useTheme();
  const [filter, setFilter] = useState<FilterId>("all");
  const [sort, setSort] = useState("hours:desc");

  const all = games.data ?? [];
  const counts = useMemo(() => countByFilter(all), [all]);
  const shelf = useMemo(() => playingShelf(all), [all]);
  const visible = useMemo(() => {
    const [key, order] = sort.split(":") as [SortKey, SortOrder];
    return sortGames(applyFilter(all, filter), key, order);
  }, [all, filter, sort]);

  if (me.error instanceof UnauthorizedError || games.error instanceof UnauthorizedError) {
    return <Navigate to="/login" replace />;
  }

  const hours = all.reduce((s, g) => s + g.hoursPlayed, 0);
  const achievements = all.reduce((s, g) => s + (g.achievementsUnlocked ?? 0), 0);

  return (
    <div className="layout">
      <Sidebar counts={counts} filter={filter} onFilter={setFilter} theme={theme} onTheme={setTheme} />
      <main className="main">
        <header className="head">
          <div>
            <h1>Biblioteca</h1>
            {games.data && (
              <p>{all.length} jogos · {Math.round(hours).toLocaleString("pt-BR")} h jogadas · {achievements.toLocaleString("pt-BR")} conquistas</p>
            )}
          </div>
          <Link to="/dashboard" className="btn link">Dashboard</Link>
          <select className="btn" aria-label="Ordenar" value={sort} onChange={(e) => setSort(e.target.value)}>
            {SORTS.map((s) => <option key={s.value} value={s.value}>Ordenar: {s.label}</option>)}
          </select>
        </header>

        {me.data && !me.data.gameDetailsPublic && (
          <div className="banner" role="alert">
            Seu perfil Steam não tem "Detalhes do jogo" público, então não conseguimos ler seus jogos. No perfil da Steam, abra Editar perfil → Privacidade e deixe "Detalhes do jogo" como Público.
          </div>
        )}

        {games.isPending && <p className="state" role="status">Carregando jogos…</p>}
        {games.isError && (
          <div className="state" role="alert">
            <p>Não foi possível carregar os jogos.</p>
            <button className="btn primary" onClick={() => games.refetch()}>Tentar de novo</button>
          </div>
        )}
        {games.data && (
          <>
            <Shelf games={shelf} />
            {visible.length === 0 ? (
              <p className="state">Nenhum jogo nesta coleção.</p>
            ) : (
              <ul className="list" style={{ listStyle: "none", margin: 0, padding: 0 }}>
                {visible.map((g) => <GameRow key={g.id} game={g} />)}
              </ul>
            )}
          </>
        )}
      </main>
    </div>
  );
}
