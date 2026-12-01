import { beforeEach, describe, expect, it, vi } from 'vitest';
import { toastStore } from '#lib/state/toast.svelte.js';
import { ProfileState, type ProfileApi } from './profile.svelte';

const alice = { id: 7, username: 'Alice', created_at: '', updated_at: '' };
const aliceStats = {
	id: 1,
	user_id: 7,
	total_games: 2,
	wins: 1,
	losses: 1,
	draws: 0,
	total_moves: 40,
	avg_game_duration_seconds: 90,
	created_at: '',
	updated_at: ''
};

function apiError(status: number, message: string) {
	return Object.assign(new Error(message), { status });
}

function fakeApi() {
	const api = {
		getByName: vi.fn().mockResolvedValue(alice),
		getStats: vi.fn().mockResolvedValue(aliceStats)
	};
	return { api, state: new ProfileState(api as ProfileApi) };
}

describe('ProfileState', () => {
	beforeEach(() => {
		toastStore.toasts = [];
	});

	it('resolves the name, then loads that user id', async () => {
		const { api, state } = fakeApi();

		await state.load('alice');

		expect(api.getByName).toHaveBeenCalledWith('alice');
		expect(api.getStats).toHaveBeenCalledWith(7);
		expect(state.user).toEqual(alice);
		expect(state.stats).toEqual(aliceStats);
		expect(state.notFound).toBe(false);
		expect(state.loading).toBe(false);
	});

	it('marks an unknown name as not found without a toast', async () => {
		const { api, state } = fakeApi();
		api.getByName.mockRejectedValue(apiError(404, 'User not found'));

		await state.load('nobody');

		expect(state.notFound).toBe(true);
		expect(state.user).toBeNull();
		expect(api.getStats).not.toHaveBeenCalled();
		expect(toastStore.toasts).toHaveLength(0);
	});

	it('keeps the user when only the stats are missing', async () => {
		const { api, state } = fakeApi();
		api.getStats.mockRejectedValue(apiError(404, 'Stats not found'));

		await state.load('alice');

		expect(state.notFound).toBe(false);
		expect(state.user).toEqual(alice);
		expect(state.stats).toBeNull();
	});

	it('toasts on any other failure', async () => {
		const { api, state } = fakeApi();
		api.getByName.mockRejectedValue(apiError(500, 'boom'));

		await state.load('alice');

		expect(state.notFound).toBe(false);
		expect(toastStore.toasts).toHaveLength(1);
		expect(state.loading).toBe(false);
	});

	it('clears the previous profile when loading another name', async () => {
		const { api, state } = fakeApi();
		await state.load('alice');
		api.getByName.mockRejectedValue(apiError(404, 'User not found'));

		await state.load('nobody');

		expect(state.user).toBeNull();
		expect(state.stats).toBeNull();
	});
});
