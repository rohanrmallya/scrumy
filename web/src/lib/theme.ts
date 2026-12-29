import { writable } from 'svelte/store';

export type Theme = 'light' | 'dark';

const KEY = 'scrumy-theme';

// app.html has already resolved the initial theme onto <html data-theme>.
export const theme = writable<Theme>(
  typeof document !== 'undefined' && document.documentElement.dataset.theme === 'dark' ? 'dark' : 'light'
);

function apply(next: Theme) {
  document.documentElement.dataset.theme = next;
  theme.set(next);
}

export function setTheme(next: Theme) {
  try {
    localStorage.setItem(KEY, next);
  } catch {
    // Storage can be blocked; the choice then lasts for this visit only.
  }
  apply(next);
}

/** Follow the OS setting until the user picks a theme themselves. */
export function watchSystemTheme() {
  const media = matchMedia('(prefers-color-scheme: dark)');
  const onChange = () => {
    let saved: string | null = null;
    try {
      saved = localStorage.getItem(KEY);
    } catch {
      // Treated as no saved choice.
    }
    if (!saved) apply(media.matches ? 'dark' : 'light');
  };
  media.addEventListener('change', onChange);
  return () => media.removeEventListener('change', onChange);
}
