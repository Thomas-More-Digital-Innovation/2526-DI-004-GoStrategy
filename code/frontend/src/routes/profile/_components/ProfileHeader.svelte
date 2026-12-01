<script lang="ts">
	import type { Snippet } from 'svelte';
	import Card from '#lib/components/ui/Card.svelte';
	import type { User } from '#lib/types/game.js';

	interface Props {
		user: User;
		children?: Snippet;
	}

	let { user, children }: Props = $props();
</script>

<Card class="flex items-center gap-6">
	<div
		class="w-16 h-16 rounded-full bg-linear-to-br from-brand-primary to-brand-secondary flex items-center justify-center text-white text-2xl font-bold shrink-0"
	>
		{user.username[0]?.toUpperCase() || '?'}
	</div>
	<div class="flex-1">
		<h1 class="text-xl font-bold text-white">
			{user.username}
		</h1>
		<p class="text-white/40 text-sm">
			Joined {new Date(user.created_at).toLocaleDateString()}
		</p>
	</div>
	{#if children}
		<div>
			{@render children()}
		</div>
	{/if}
</Card>
