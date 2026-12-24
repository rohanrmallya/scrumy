// Auto-refresh times are entered and shown in the browser's timezone. The server
// keeps the HH:MM together with the IANA zone it was entered in.

export const browserTimezone = () => Intl.DateTimeFormat().resolvedOptions().timeZone;

export const timezoneLabel = () =>
	new Intl.DateTimeFormat(undefined, { timeZoneName: 'short' })
		.formatToParts(new Date())
		.find((p) => p.type === 'timeZoneName')?.value ?? browserTimezone();

interface Schedule {
	auto_refresh_time?: string;
	auto_refresh_timezone?: string;
	next_run_at?: string;
}

const hhmm = (d: Date) => `${String(d.getHours()).padStart(2, '0')}:${String(d.getMinutes()).padStart(2, '0')}`;

// Minutes that `zone` is ahead of UTC at the given instant.
function offsetMinutes(at: Date, zone: string): number {
	const parts = new Intl.DateTimeFormat('en-US', {
		timeZone: zone, hourCycle: 'h23',
		year: 'numeric', month: 'numeric', day: 'numeric', hour: 'numeric', minute: 'numeric'
	}).formatToParts(at);
	const get = (type: string) => Number(parts.find((p) => p.type === type)?.value);
	const wall = Date.UTC(get('year'), get('month') - 1, get('day'), get('hour'), get('minute'));
	return Math.round((wall - at.getTime()) / 60000);
}

// The schedule's daily time as a browser-local HH:MM.
export function localScheduleTime(s: Schedule): string {
	if (s.next_run_at) return hhmm(new Date(s.next_run_at));
	const time = s.auto_refresh_time || '09:00';
	if (!s.auto_refresh_timezone) return time;
	const [h, m] = time.split(':').map(Number);
	const guess = new Date();
	guess.setUTCHours(h, m, 0, 0);
	return hhmm(new Date(guess.getTime() - offsetMinutes(guess, s.auto_refresh_timezone) * 60000));
}

// Request fields for a time picked in the browser. An untouched time is left out,
// so saving other settings from another timezone does not move the schedule.
export function scheduleFields(time: string, current?: Schedule) {
	if (current?.auto_refresh_timezone && time === localScheduleTime(current)) return {};
	return { auto_refresh_time: time || '09:00', auto_refresh_timezone: browserTimezone() };
}
