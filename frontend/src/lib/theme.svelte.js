const THEME_KEY = 'theme';

function resolveInitialTheme() {
  const saved = localStorage.getItem(THEME_KEY);
  if (saved === 'light' || saved === 'dark') return saved;
  return window.matchMedia('(prefers-color-scheme: dark)').matches ? 'dark' : 'light';
}

export const theme = $state({ current: resolveInitialTheme() });

function applyTheme(value) {
  document.documentElement.dataset.theme = value;
  localStorage.setItem(THEME_KEY, value);
}

applyTheme(theme.current);

export function toggleTheme() {
  theme.current = theme.current === 'dark' ? 'light' : 'dark';
  applyTheme(theme.current);
}
