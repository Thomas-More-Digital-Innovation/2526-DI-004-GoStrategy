<script lang="ts">
	import Card from '#lib/components/ui/Card.svelte';
	import type { UserStats } from '#lib/types/game.js';
	import { winRate } from '#lib/utils/stats.js';

	interface Props {
		stats: UserStats;
	}

	let { stats }: Props = $props();

	function formatDuration(seconds: number): string {
		const mins = Math.floor(seconds / 60);
		const secs = Math.floor(seconds % 60);
		return `${mins}m ${secs}s`;
	}
</script>

<div class="grid grid-cols-2 md:grid-cols-4 gap-4">
	<Card class="text-center">
		<div class="text-3xl font-bold text-white">
			{stats.total_games}
		</div>
		<div class="text-xs text-white/40 uppercase tracking-wider mt-1">Total Games</div>
	</Card>
	<Card class="text-center">
		<div class="text-3xl font-bold text-brand-accent">
			{stats.wins}
		</div>
		<div class="text-xs text-white/40 uppercase tracking-wider mt-1">Wins</div>
	</Card>
	<Card class="text-center">
		<div class="text-3xl font-bold text-brand-secondary">
			{stats.losses}
		</div>
		<div class="text-xs text-white/40 uppercase tracking-wider mt-1">Losses</div>
	</Card>
	<Card class="text-center">
		<div class="text-3xl font-bold text-white">
			{stats.draws}
		</div>
		<div class="text-xs text-white/40 uppercase tracking-wider mt-1">Draws</div>
	</Card>
</div>

<div class="grid grid-cols-1 md:grid-cols-3 gap-4">
	<Card class="text-center bg-linear-to-br from-brand-primary/10 to-brand-secondary/10">
		<div class="text-3xl font-bold text-brand-accent">
			{(winRate(stats) * 100).toFixed(1)}%
		</div>
		<div class="text-xs text-white/40 uppercase tracking-wider mt-1">Win Rate</div>
	</Card>
	<Card class="text-center">
		<div class="text-3xl font-bold text-white">
			{stats.total_moves}
		</div>
		<div class="text-xs text-white/40 uppercase tracking-wider mt-1">Total Moves</div>
	</Card>
	<Card class="text-center">
		<div class="text-3xl font-bold text-white">
			{formatDuration(stats.avg_game_duration_seconds)}
		</div>
		<div class="text-xs text-white/40 uppercase tracking-wider mt-1">Avg Duration</div>
	</Card>
</div>
