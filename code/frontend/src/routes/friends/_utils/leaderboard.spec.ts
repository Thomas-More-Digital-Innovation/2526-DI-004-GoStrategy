import { describe, expect, it } from 'vitest';
import { filterByName, rankLeaderboard, type LeaderboardRow } from './leaderboard';

function row(username: string, wins: number, totalGames: number): LeaderboardRow {
	const stats = { total_games: totalGames, wins, losses: totalGames - wins, draws: 0 };
	return { username, stats, friend: null };
}

const names = (rows: LeaderboardRow[]) => rows.map((r) => r.username);

describe('rankLeaderboard', () => {
	it('orders by wins first', () => {
		expect(names(rankLeaderboard([row('a', 1, 1), row('b', 5, 20)]))).toEqual(['b', 'a']);
	});

	it('breaks equal wins by win rate', () => {
		expect(names(rankLeaderboard([row('a', 3, 10), row('b', 3, 4)]))).toEqual(['b', 'a']);
	});

	it('breaks equal wins and win rate by username', () => {
		expect(names(rankLeaderboard([row('cy', 0, 0), row('bo', 0, 3), row('al', 0, 0)]))).toEqual([
			'al',
			'bo',
			'cy'
		]);
	});

	it('numbers ranks from 1 in sorted order', () => {
		const ranked = rankLeaderboard([row('a', 0, 0), row('b', 2, 2)]);
		expect(ranked.map((r) => [r.username, r.rank])).toEqual([
			['b', 1],
			['a', 2]
		]);
	});

	it('does not mutate its input', () => {
		const input = [row('a', 0, 0), row('b', 1, 1)];
		rankLeaderboard(input);
		expect(names(input)).toEqual(['a', 'b']);
	});
});

describe('filterByName', () => {
	const ranked = rankLeaderboard([row('Alice', 3, 3), row('bob', 2, 2), row('alfred', 1, 1)]);

	it('matches case-insensitively and keeps the global rank', () => {
		expect(filterByName(ranked, ' AL ').map((r) => [r.username, r.rank])).toEqual([
			['Alice', 1],
			['alfred', 3]
		]);
	});

	it('returns every row for a blank query', () => {
		expect(filterByName(ranked, '  ')).toHaveLength(3);
	});
});
