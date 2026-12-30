// Regenerates the README screenshots in docs/images.
//
// Starts the built ./scrumy binary on a throwaway database, seeds it with
// bootstrap-test-data.sh, and drives it with Playwright. Your own scrumy.db is not used.
//
// Run it with `make screenshots`.
import { spawn, execFileSync } from 'node:child_process';
import { mkdtempSync, mkdirSync, rmSync } from 'node:fs';
import { tmpdir } from 'node:os';
import { join, resolve } from 'node:path';
import { chromium } from 'playwright';

const ROOT = resolve(import.meta.dirname, '../..');
const OUT = join(ROOT, 'docs/images');
const PORT = process.env.SCREENSHOT_PORT ?? '8097';
const BASE = `http://localhost:${PORT}`;
const TEAM = '/teams/plan-phoenix-001';
const SNAPSHOT = `${TEAM}/snapshots/snap-s25-002`;

// The seed's sprints run in June 2026 but its timestamps are relative to today.
// Pin both to the middle of Sprint 25 so the pictures agree with themselves
// and come out the same on every run.
const NOW = '2026-06-24T15:00:00Z';
const PIN_TIMES = `
  UPDATE users SET created_at = '2026-05-04 09:00:00';
  UPDATE teams SET created_at = '2026-05-04 09:00:00', updated_at = '2026-06-23 09:00:00';
  UPDATE capacity_plans SET updated_at = '2026-06-22 09:00:00';
  UPDATE presentations SET updated_at = '2026-06-23 09:00:00';
  UPDATE user_journeys SET created_at = '2026-06-24 09:00:00', refreshed_at = '2026-06-24 09:00:00';
  UPDATE jira_snapshot_refresh_logs SET refreshed_at = '2026-06-18 09:00:00' WHERE id = 'ref-s25-001';
  UPDATE jira_snapshot_refresh_logs SET refreshed_at = '2026-06-22 09:00:00' WHERE id = 'ref-s25-002';
  UPDATE jira_snapshot_refresh_logs SET refreshed_at = '2026-06-24 09:00:00' WHERE id = 'ref-s25-003';
  -- The server judges by the real date, so both demo sprints are over: mark their data as final.
  UPDATE jira_snapshots SET data_fetched_at = end_date || ' 23:00:00';
`;

const work = mkdtempSync(join(tmpdir(), 'scrumy-screenshots-'));
const db = join(work, 'demo.db');

// Leave out the caller's SCRUMY_* settings: the seed script needs the default root user.
const env = Object.fromEntries(Object.entries(process.env).filter(([k]) => !/^(SCRUMY_|SUPER_ADMIN_)/.test(k)));
const server = spawn(join(ROOT, 'scrumy'), { cwd: ROOT, env: { ...env, PORT, SCRUMY_DB: db }, stdio: 'ignore' });
let serverError = '';
server.on('error', (e) => (serverError = `could not start ./scrumy (${e.message}); run "make build" first`));
server.on('exit', (code) => (serverError ||= `./scrumy exited early (code ${code}); is port ${PORT} in use?`));

async function waitForServer() {
	for (let i = 0; i < 50; i++) {
		if (serverError) throw new Error(serverError);
		if (await fetch(`${BASE}/api/teams`).then((r) => r.ok, () => false)) return;
		await new Promise((r) => setTimeout(r, 200));
	}
	throw new Error('server did not start');
}

let browser;
try {
	mkdirSync(OUT, { recursive: true });
	await waitForServer();
	if (serverError) throw new Error(serverError);
	execFileSync(join(ROOT, 'bootstrap-test-data.sh'), ['--db', db, '--no-backup'], { stdio: 'ignore' });
	execFileSync('sqlite3', [db, PIN_TIMES]);

	browser = await chromium.launch();
	const context = await browser.newContext({
		viewport: { width: 1280, height: 800 },
		deviceScaleFactor: 2,
		colorScheme: 'light',
		locale: 'en-US',
		timezoneId: 'UTC',
		reducedMotion: 'reduce'
	});
	context.setDefaultTimeout(10_000);
	const page = await context.newPage();
	await page.clock.setFixedTime(new Date(NOW));

	const open = async (path) => {
		await page.goto(BASE + path);
		await page.waitForLoadState('networkidle');
	};
	const tab = (name) => page.locator('.tab-btn', { hasText: name }).click();
	const save = async (name, target = page, options = {}) => {
		await page.mouse.move(0, 0); // no stray hover styles
		await page.waitForTimeout(500); // let fades finish
		await target.screenshot({ path: join(OUT, `${name}.png`), ...options });
		console.log(`docs/images/${name}.png`);
	};

	// The page from the top, cut just below its content or at maxHeight.
	const shot = async (name, maxHeight = 800) => {
		const bottom = await page.evaluate(() => {
			const content = document.querySelector('.page-content, .editor-page');
			return Math.max(...[...content.children].map((el) => el.getBoundingClientRect().bottom)) + scrollY;
		});
		const height = Math.min(Math.ceil(bottom) + 32, maxHeight);
		await save(name, page, { fullPage: true, clip: { x: 0, y: 0, width: 1280, height } });
	};

	const login = await context.request.post(`${BASE}/api/auth/login`, { data: { username: 'root', password: 'root' } });
	if (!login.ok()) throw new Error(`login failed: ${login.status()}`);

	await open(TEAM);
	await shot('team-overview');
	await tab('Team Mates');
	await shot('team-mates');
	await tab('Settings');
	await shot('jira-settings', 1000);

	await open(`${TEAM}/capacity/cap-phoenix-q2-001`);
	await shot('capacity-plan', Infinity);

	await open(`${TEAM}/forecast`);
	await shot('forecast', Infinity);

	await open(SNAPSHOT);
	await page.getByRole('button', { name: /Bob Marley/ }).first().click();
	await shot('snapshot-overview', Infinity);
	await tab('Issues');
	await shot('snapshot-issues');
	await tab('Demos');
	await shot('snapshot-demos', Infinity);
	await tab('History');
	await shot('snapshot-history', Infinity);
	await page.getByRole('button', { name: 'Auto-refresh off' }).click();
	await page.getByLabel('Refresh from Jira every day').check(); // not saved
	await save('daily-refresh', page.getByRole('dialog'));

	await open(`${TEAM}/journeys/journey-alice-001`);
	await shot('user-journey', Infinity);
	await tab('Work items');
	await shot('user-journey-items', Infinity);

	await open(`${TEAM}/presentations/pres-retro-25-003/edit`);
	await shot('presentation-editor');

	await open('/admin/users');
	await shot('admin-console');

	await page.setViewportSize({ width: 1600, height: 1000 });
	const slides = async (id, picks) => {
		await open(`${TEAM}/presentations/${id}/view`);
		for (const [index, name] of picks) {
			await page.getByRole('button', { name: `Go to slide ${index}`, exact: true }).click();
			await page.waitForTimeout(1200); // slide entrance animations
			await save(name);
		}
	};
	await slides('pres-intro-26-001', [[3, 'slide-default']]);
	await slides('pres-retro-24-002', [[3, 'slide-minimalist']]);
	execFileSync('sqlite3', [db, "UPDATE presentations SET template_id = 'fire' WHERE id = 'pres-intro-26-001'"]);
	await slides('pres-intro-26-001', [[3, 'slide-fire']]);
} finally {
	await browser?.close();
	server.kill();
	rmSync(work, { recursive: true, force: true });
}
