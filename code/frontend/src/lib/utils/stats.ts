import type { UserStats } from '#lib/types/game.js';

/** Share of games won, 0 when no games were played. */
export function winRate(stats: Pick<UserStats, 'wins' | 'total_games'>): number {
	return stats.total_games === 0 ? 0 : stats.wins / stats.total_games;
}
