import type { Forecast, ForecastSnapshot, ForecastSprint } from './api';
import { browserTimezone } from './schedule';

/** Late in the day, so the run on the last day of a sprint sees that day's work. */
export const dailyRefresh = () => ({
	auto_refresh_enabled: true,
	auto_refresh_time: '23:00',
	auto_refresh_timezone: browserTimezone()
});

const round1 = (n: number) => Math.round(n * 10) / 10;
const count = ['', '', 'two sprints', 'three sprints'];

export const snapshotsByID = (f: Forecast) => new Map(f.snapshots.map((s) => [s.id, s]));

/** "Your target is 31, but you averaged 26 over the last three sprints." */
export function targetAdvice(target: number, velocity: Forecast['velocity']) {
	const { average, sprints } = velocity;
	if (!sprints) return { tone: 'info' as const, text: `Your target is ${round1(target)}. There is no finished sprint to compare it with yet.` };
	const history = sprints === 1
		? `you delivered ${round1(average)} in the last sprint`
		: `you averaged ${round1(average)} over the last ${count[sprints]}`;
	if (target > average * 1.1) return { tone: 'warning' as const, text: `Your target is ${round1(target)}, but ${history}.` };
	if (target < average * 0.9) return { tone: 'info' as const, text: `Your target is ${round1(target)}, below the pace so far: ${history}.` };
	return { tone: 'success' as const, text: `Your target is ${round1(target)}, in line with recent delivery: ${history}.` };
}

/** The last finished sprint before `next` that left work behind, if it was the latest one. */
export function carriedInto(f: Forecast, next: ForecastSprint) {
	const previous = f.sprints
		.filter((s) => s.in_history && s.state === 'finished' && s.end_date <= next.start_date)
		.sort((a, b) => b.end_date.localeCompare(a.end_date))[0];
	const snapshot = previous && snapshotsByID(f).get(previous.snapshot_id);
	if (!snapshot || snapshot.data_state !== 'complete' || !snapshot.stats.spillover_count) return null;
	return { sprint: previous.sprint_name, ...snapshot.stats };
}

export interface TrendPoint {
	sprint: ForecastSprint;
	snapshot: ForecastSnapshot;
}

/** Sprints that have started and have data, oldest first. */
export function trend(f: Forecast): TrendPoint[] {
	const byID = snapshotsByID(f);
	return f.sprints
		.filter((s) => s.in_history && s.state !== 'upcoming')
		.map((sprint) => ({ sprint, snapshot: byID.get(sprint.snapshot_id)! }))
		.filter((p) => p.snapshot && p.snapshot.data_state !== 'none');
}

/**
 * Sprint figures for the slides, taken from the linked snapshots. Planned points need every
 * snapshot to have a sprint; spillovers are what was still open at the end of the latest one.
 */
export function sprintFigures(f: Forecast, snapshotIDs: string[]) {
	const picked = f.snapshots.filter((s) => snapshotIDs.includes(s.id));
	if (picked.length === 0) return null;
	const latest = picked.reduce((a, b) => (b.end_date > a.end_date ? b : a));
	const linked = picked.every((s) => s.planned_sp !== null);
	return {
		planned_sp: linked ? round1(picked.reduce((sum, s) => sum + s.planned_sp!, 0)) : null,
		spillovers: latest.stats.spillover_count,
		delivered_sp: linked ? round1(picked.reduce((sum, s) => sum + s.stats.delivered_sp, 0)) : null
	};
}
