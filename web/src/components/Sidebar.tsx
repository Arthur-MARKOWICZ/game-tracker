import { Link } from "react-router-dom";
import { FILTERS, type FilterId } from "../lib/games";
import { THEMES, type ThemeId } from "../theme";

type Props = {
  counts: Record<FilterId, number>;
  filter: FilterId;
  onFilter: (f: FilterId) => void;
  theme: ThemeId;
  onTheme: (t: ThemeId) => void;
};

export function Sidebar({ counts, filter, onFilter, theme, onTheme }: Props) {
  return (
    <aside className="side">
      <div className="brand title"><i />game-tracker</div>
      <nav className="nav" aria-label="Coleções">
        <h2>Coleções</h2>
        {FILTERS.map((f) => (
          <button key={f.id} aria-current={filter === f.id ? "true" : undefined} onClick={() => onFilter(f.id)}>
            <span>{f.label}</span>
            <span className="count mono">{counts[f.id]}</span>
          </button>
        ))}
      </nav>
      <nav className="nav" aria-label="Social">
        <Link to="/friends">Amigos</Link>
      </nav>
      <div className="nav">
        <h2>Plataformas</h2>
        <span>Steam</span>
        <span className="off">RetroAchievements</span>
        <span className="off">Xbox</span>
      </div>
      <div className="nav">
        <h2 id="theme-label">Tema</h2>
        <select className="btn" aria-labelledby="theme-label" value={theme} onChange={(e) => onTheme(e.target.value as ThemeId)}>
          {THEMES.map((t) => <option key={t.id} value={t.id}>{t.label}</option>)}
        </select>
      </div>
    </aside>
  );
}
