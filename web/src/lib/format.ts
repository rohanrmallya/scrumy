/** "2026-06-16" → "16 Jun 2026", read as a calendar day so no timezone can shift it. */
export function formatDay(iso: string) {
  const [y, m, d] = (iso || '').slice(0, 10).split('-').map(Number);
  if (!y || !m || !d) return iso || '—';
  return new Date(y, m - 1, d).toLocaleDateString('en-GB', { day: 'numeric', month: 'short', year: 'numeric' });
}

/** Signed change: 2 → "+2.0", -1.5 → "-1.5", 0 → "0.0". */
export function signed(n: number, digits = 1) {
  return `${n > 0 ? '+' : ''}${n.toFixed(digits)}`;
}

export function deltaClass(n: number) {
  return n > 0 ? 'text-success' : n < 0 ? 'text-danger' : 'text-faint';
}
