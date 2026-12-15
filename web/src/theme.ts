import { useEffect, useState } from "react";

export const THEMES = [
  { id: "steam", label: "Steam" },
  { id: "midnight", label: "Meia-noite" },
] as const;
export type ThemeId = (typeof THEMES)[number]["id"];

const KEY = "gt-theme";

export function loadTheme(): ThemeId {
  const saved = localStorage.getItem(KEY);
  return THEMES.some((t) => t.id === saved) ? (saved as ThemeId) : "steam";
}

export function useTheme() {
  const [theme, setTheme] = useState<ThemeId>(loadTheme);
  useEffect(() => {
    document.documentElement.dataset.theme = theme;
    localStorage.setItem(KEY, theme);
  }, [theme]);
  return [theme, setTheme] as const;
}
