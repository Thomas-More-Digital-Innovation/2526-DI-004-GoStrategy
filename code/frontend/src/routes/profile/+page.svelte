<script lang="ts">
	import { onMount } from 'svelte';
	import { goto } from '$app/navigation';
	import { resolve } from '$app/paths';
	import { authStore } from '#lib/state/auth.svelte.js';
	import { stats } from '#lib/api/client.js';
	import Button from '#lib/components/ui/Button.svelte';
	import { toastStore } from '#lib/state/toast.svelte.js';
	import ChangePasswordModal from '#lib/components/ChangePasswordModal.svelte';
	import MatchHistory from './_components/MatchHistory.svelte';
	import ProfileHeader from './_components/ProfileHeader.svelte';
	import StatsGrid from './_components/StatsGrid.svelte';
	import UploadReplayButton from './_components/UploadReplayButton.svelte';
	import type { UserStats } from '#lib/types/game.js';

	let userStats = $state<UserStats | null>(null);
	let isChangePasswordOpen = $state(false);

	onMount(async () => {
		await authStore.check();
		if (!authStore.user) {
			goto(resolve('login'));
			return;
		}
		try {
			userStats = await stats.getMine();
		} catch (e) {
			toastStore.handleApiMessage(e, 'Failed to load stats');
		}
		sessionStorage.removeItem('gostrategy_local_replay');
	});

	async function handleLogout() {
		await authStore.logout();
		goto(resolve('login'));
	}
</script>

<ChangePasswordModal
	bind:isOpen={isChangePasswordOpen}
	onClose={() => (isChangePasswordOpen = false)}
/>

<svelte:head>
	<title>GoStrategy — Profile</title>
</svelte:head>

{#if authStore.user}
	<div class="space-y-8">
		<ProfileHeader user={authStore.user}>
			<Button variant="outline" onclick={() => (isChangePasswordOpen = true)}>
				Change Password
			</Button>
			<Button variant="secondary" onclick={handleLogout}>Logout</Button>
		</ProfileHeader>

		{#if userStats}
			<StatsGrid stats={userStats} />
		{/if}

		<MatchHistory userId={authStore.user.id}>
			{#snippet actions()}
				<UploadReplayButton />
			{/snippet}
		</MatchHistory>
	</div>
{/if}
