<script lang="ts">
	import { resolve } from '$app/paths';
	import Button from '#lib/components/ui/Button.svelte';
	import Input from '#lib/components/ui/Input.svelte';
	import type { User } from '#lib/types/game.js';
	import type { FriendEntry, FriendStats } from '#lib/types/generated/models.js';
	import { filterByName, rankLeaderboard } from '../_utils/leaderboard';

	interface Props {
		me: User;
		myStats: FriendStats | null;
		friends: FriendEntry[];
		onUnfriend: (friend: FriendEntry) => void;
	}

	let { me, myStats, friends, onUnfriend }: Props = $props();
	let query = $state('');

	const NO_STATS: FriendStats = { total_games: 0, wins: 0, losses: 0, draws: 0 };

	const ranked = $derived(
		rankLeaderboard([
			{ username: me.username, stats: myStats ?? NO_STATS, friend: null },
			...friends.map((f) => ({ username: f.user.username, stats: f.stats ?? NO_STATS, friend: f }))
		])
	);
	const visible = $derived(filterByName(ranked, query));
</script>

<Input placeholder="Filter by name" bind:value={query} />
<!-- why: separate borders, because cells only round reliably outside the collapsed border model -->
<table class="w-full border-separate border-spacing-0 text-sm">
	<!-- why: sticks to the viewport, so the parent Card must not clip overflow -->
	<thead class="sticky top-0 z-10 text-left text-xs uppercase tracking-wider text-white/40">
		<tr class="*:border-b *:border-brand-primary *:bg-surface-glass *:backdrop-blur-2xl">
			<th class="py-2 pl-2 w-10">#</th>
			<th>Player</th>
			<th class="text-right">W</th>
			<th class="text-right">L</th>
			<th class="text-right">D</th>
			<th class="text-right">Games</th>
			<th><span class="sr-only">Actions</span></th>
		</tr>
	</thead>
	<tbody>
		{#each visible as row (row.username)}
			<tr
				class="*:border-t *:border-white/5 {row.friend === null
					? '*:bg-brand-secondary/30 [&>td:first-child]:rounded-l-sm [&>td:last-child]:rounded-r-sm'
					: ''}"
			>
				<td class="py-2 pl-2 text-white/40">{row.rank}</td>
				<td class="font-bold">
					{#if row.friend !== null}
						<a
							class="hover:underline"
							href={resolve('/profile/[username]', { username: row.username })}
						>
							{row.username}
						</a>
					{:else}
						{row.username} <span class="font-normal text-xs">(You)</span>
					{/if}
				</td>

				<td class="text-right">{row.stats.wins}</td>
				<td class="text-right">{row.stats.losses}</td>
				<td class="text-right">{row.stats.draws}</td>
				<td class="text-right">{row.stats.total_games}</td>
				<td class="text-right">
					{#if row.friend}
						{@const friend = row.friend}
						<Button size="sm" variant="ghost" onclick={() => onUnfriend(friend)}>Unfriend</Button>
					{/if}
				</td>
			</tr>
		{:else}
			<tr>
				<td colspan="7" class="py-4 text-center text-white/50">No friend matches "{query}".</td>
			</tr>
		{/each}
	</tbody>
</table>
