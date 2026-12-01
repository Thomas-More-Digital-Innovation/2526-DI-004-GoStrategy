import type { FriendStats } from '#lib/types/generated/models.js';
import { winRate } from '#lib/utils/stats.js';

export interface LeaderboardRow {
	username: string;
	stats: FriendStats;
	isMe: boolean;
}

/** Sorts by wins, then win rate, then username. */
export function rankLeaderboard(rows: LeaderboardRow[]): LeaderboardRow[] {
	return rows.toSorted(
		(a, b) =>
			b.stats.wins - a.stats.wins ||
			winRate(b.stats) - winRate(a.stats) ||
			a.username.localeCompare(b.username)
	);
}
