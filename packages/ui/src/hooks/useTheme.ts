import { useCallback, useEffect, useState } from "react"

export type Theme = "light" | "dark"

function preferredTheme(): Theme {
  if (typeof window !== "undefined" && typeof window.matchMedia === "function") {
    return window.matchMedia("(prefers-color-scheme: dark)").matches ? "dark" : "light"
  }
  return "light"
}

export function applyTheme(theme: Theme) {
  if (typeof document === "undefined") return
  document.documentElement.dataset.theme = theme
  document.documentElement.style.colorScheme = theme
}

export interface ThemeController {
  theme: Theme
  setTheme: (theme: Theme) => void
  toggleTheme: () => void
}

/** Mirrors the chosen theme to <html data-theme>; the host owns persistence. */
export function useTheme(initial?: Theme): ThemeController {
  const [theme, setThemeState] = useState<Theme>(() => initial ?? preferredTheme())

  useEffect(() => {
    applyTheme(theme)
  }, [theme])

  const setTheme = useCallback((next: Theme) => setThemeState(next), [])
  const toggleTheme = useCallback(() => setThemeState((current) => (current === "dark" ? "light" : "dark")), [])

  return { theme, setTheme, toggleTheme }
}
