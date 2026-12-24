import type { JiraSnapshot } from './api';

const round2 = (n: number) => Math.round(n * 100) / 100;

/** Combines delivery data from several snapshots. An issue present in more than one is counted once. */
export function aggregateSnapshots(snapshots: JiraSnapshot[]) {
	let storyPoints = 0;
	let hours = 0;
	const countedSP = new Set<string>();
	const countedAllTimeHours = new Set<string>();

	for (const snap of snapshots) {
		const allTime = snap.all_worklogs && !!snap.data.totals_all;
		const totals = allTime ? snap.data.totals_all! : snap.data.totals;
		storyPoints += totals.total_story_points;
		hours += totals.total_hours_logged;

		for (const issue of snap.data.issues ?? []) {
			if (issue.status_category_key === 'done' || issue.status?.toLowerCase() === 'done') {
				if (countedSP.has(issue.key)) storyPoints -= issue.story_points;
				countedSP.add(issue.key);
			}
			// All-time hours repeat in every snapshot that includes the issue.
			if (allTime) {
				if (countedAllTimeHours.has(issue.key)) hours -= issue.time_spent_hours_all ?? 0;
				countedAllTimeHours.add(issue.key);
			}
		}
	}

	return {
		story_points: round2(storyPoints),
		hours_logged: round2(hours),
		avg_hours_per_sp: storyPoints > 0 ? round2(hours / storyPoints) : 0
	};
}
