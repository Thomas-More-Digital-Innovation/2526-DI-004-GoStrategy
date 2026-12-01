<script lang="ts">
	import { resolve } from '$app/paths';
	import Card from '#lib/components/ui/Card.svelte';
	import type { User } from '#lib/types/game.js';
	import type { FriendEntry, FriendStats } from '#lib/types/generated/models.js';
	import { rankLeaderboard } from '../_utils/leaderboard';

	interface Props {
		me: User;
		myStats: FriendStats | null;
		friends: FriendEntry[];
	}

	let { me, myStats, friends }: Props = $props();

	const NO_STATS: FriendStats = { total_games: 0, wins: 0, losses: 0, draws: 0 };

	const rows = $derived(
		rankLeaderboard([
			{ username: me.username, stats: myStats ?? NO_STATS, isMe: true },
			...friends.map((f) => ({
				username: f.user.username,
				stats: f.stats ?? NO_STATS,
				isMe: false
			}))
		])
	);
</script>

<Card class="space-y-3">
	<h2 class="text-lg font-bold uppercase tracking-wider text-white">Leaderboard</h2>
	<table class="w-full text-sm">
		<thead class="text-left text-xs uppercase tracking-wider text-white/40">
			<tr>
				<th class="py-2 w-8">#</th>
				<th>Player</th>
				<th class="text-right">W</th>
				<th class="text-right">L</th>
				<th class="text-right">D</th>
				<th class="text-right">Games</th>
			</tr>
		</thead>
		<tbody>
			{#each rows as row, i (row.username)}
				<tr class="border-t border-white/5 {row.isMe ? 'text-brand-accent' : 'text-white'}">
					<td class="py-2 text-white/40">{i + 1}</td>
					<td class="font-bold">
						<a
							class="hover:underline"
							href={resolve('/profile/[username]', { username: row.username })}
						>
							{row.username}
						</a>
					</td>
					<td class="text-right">{row.stats.wins}</td>
					<td class="text-right">{row.stats.losses}</td>
					<td class="text-right">{row.stats.draws}</td>
					<td class="text-right">{row.stats.total_games}</td>
				</tr>
			{/each}
		</tbody>
	</table>
</Card>
