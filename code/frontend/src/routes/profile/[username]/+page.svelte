<script lang="ts">
	import { page } from '$app/state';
	import Card from '#lib/components/ui/Card.svelte';
	import MatchHistory from '../_components/MatchHistory.svelte';
	import ProfileHeader from '../_components/ProfileHeader.svelte';
	import StatsGrid from '../_components/StatsGrid.svelte';
	import { ProfileState } from './_state/profile.svelte';

	const profile = new ProfileState();

	$effect(() => {
		profile.load(page.params.username ?? '');
	});
</script>

<svelte:head>
	<title>GoStrategy — {page.params.username}</title>
</svelte:head>

{#if profile.notFound}
	<Card class="text-center space-y-2">
		<h1 class="text-xl font-bold text-white">Player not found</h1>
		<p class="text-sm text-white/40">No player is called {page.params.username}.</p>
	</Card>
{:else if profile.user}
	<div class="space-y-8">
		<ProfileHeader user={profile.user} />

		{#if profile.stats}
			<StatsGrid stats={profile.stats} />
		{/if}

		<!-- why: MatchHistory fetches on mount, so remount it when the route switches user -->
		{#key profile.user.id}
			<MatchHistory userId={profile.user.id} />
		{/key}
	</div>
{/if}
