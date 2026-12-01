<script lang="ts">
	import './layout.css';
	import { page } from '$app/state';
	import logo from '#lib/assets/favicon.png';
	import baseBg from '#lib/assets/background.webp';
	import profileBg from '#lib/assets/background-profile.webp';
	import boardBg from '#lib/assets/background-board-setup.webp';
	import EarlyAccessDisclaimer from '#lib/components/EarlyAccessDisclaimer.svelte';
	import SideBar from '#lib/components/sidebar/SideBar.svelte';
	import Toaster from '#lib/components/ui/Toaster.svelte';
	import SmallScreenMessage from '#lib/components/SmallScreenMessage.svelte';

	let { children } = $props();

	const isFullPage = $derived(page.url.pathname.startsWith('/game/'));

	const backgrounds = [baseBg, profileBg, boardBg];

	const activeBackground = $derived.by(() => {
		if (page.url.pathname.startsWith('/profile') || page.url.pathname.startsWith('/friends'))
			return profileBg;
		if (page.url.pathname.startsWith('/board-setups')) return boardBg;
		return baseBg;
	});
</script>

<svelte:head>
	<link rel="icon" href={logo} />
</svelte:head>

<div class="min-h-screen flex bg-surface-base/20 relative overflow-x-clip">
	<!-- all backgrounds stay mounted so they are preloaded; only opacity changes -->
	<div class="app-background">
		{#each backgrounds as src (src)}
			<img
				{src}
				alt=""
				class="absolute inset-0 size-full object-cover transition-opacity duration-600 {src ===
				activeBackground
					? 'opacity-100'
					: 'opacity-0'}"
			/>
		{/each}
		<div class="app-background-overlay"></div>
	</div>

	{#if !isFullPage}
		<SideBar />
	{/if}

	<main class="flex-1 {isFullPage ? '' : 'ml-64'} p-10">
		<div class="{isFullPage ? 'max-w-350' : 'max-w-6xl'} mx-auto w-full">
			{@render children()}
		</div>
	</main>

	<EarlyAccessDisclaimer />
	<SmallScreenMessage />
	<Toaster />
</div>
