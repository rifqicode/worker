export type ThemeMode = "dark";

const THEME_KEY = "worker_dashboard_theme";

function getPreferredTheme(): ThemeMode {
  return "dark";
}

export function getSavedTheme(): ThemeMode {
  if (typeof window === "undefined") {
    return "dark";
  }

  const saved = window.localStorage.getItem(THEME_KEY);
  if (saved === "dark") {
    return saved;
  }

  return getPreferredTheme();
}

export function applyTheme(theme: ThemeMode): void {
  if (typeof document === "undefined") {
    return;
  }

  document.documentElement.setAttribute("data-theme", theme);
  document.documentElement.style.colorScheme = theme;
}

export function initializeTheme(): ThemeMode {
  const theme = getSavedTheme();
  applyTheme(theme);
  return theme;
}

export function setTheme(theme: ThemeMode): void {
  if (typeof window !== "undefined") {
    window.localStorage.setItem(THEME_KEY, theme);
  }
  applyTheme(theme);
}
