import type { FriendEntry, FriendStats } from '#lib/types/generated/models.js';
import { winRate } from '#lib/utils/stats.js';

/** One leaderboard line; friend is null for the viewer's own row. */
export interface LeaderboardRow {
	username: string;
	stats: FriendStats;
	friend: FriendEntry | null;
}

export interface RankedRow extends LeaderboardRow {
	rank: number;
}

/** Sorts by wins, then win rate, then username, and numbers the result from 1. */
export function rankLeaderboard(rows: LeaderboardRow[]): RankedRow[] {
	return rows
		.toSorted(
			(a, b) =>
				b.stats.wins - a.stats.wins ||
				winRate(b.stats) - winRate(a.stats) ||
				a.username.localeCompare(b.username)
		)
		.map((row, i) => ({ ...row, rank: i + 1 }));
}

/** Keeps rows whose username contains the query, ignoring case; ranks stay global. */
export function filterByName(rows: RankedRow[], query: string): RankedRow[] {
	const needle = query.trim().toLowerCase();
	return needle ? rows.filter((r) => r.username.toLowerCase().includes(needle)) : rows;
}
