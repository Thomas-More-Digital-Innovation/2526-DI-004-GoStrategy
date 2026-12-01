import { stats as statsApi, users as usersApi, type ApiError } from '#lib/api/client.js';
import { toastStore } from '#lib/state/toast.svelte.js';
import type { User, UserStats } from '#lib/types/game.js';

export interface ProfileApi {
	getByName(username: string): Promise<User>;
	getStats(userId: number): Promise<UserStats>;
}

const defaultApi: ProfileApi = { getByName: usersApi.getByName, getStats: statsApi.getForUser };

export class ProfileState {
	user = $state<User | null>(null);
	stats = $state<UserStats | null>(null);
	notFound = $state(false);
	loading = $state(true);

	constructor(private api: ProfileApi = defaultApi) {}

	// shortcut: a slow earlier load can overwrite a later one, add a request token if profiles link to each other
	async load(username: string) {
		this.loading = true;
		this.notFound = false;
		this.user = null;
		this.stats = null;
		try {
			this.user = await this.api.getByName(username);
			this.stats = await this.api.getStats(this.user.id);
		} catch (e) {
			if ((e as ApiError).status === 404 && !this.user) this.notFound = true;
			else toastStore.handleApiMessage(e, 'Failed to load profile');
		} finally {
			this.loading = false;
		}
	}
}
