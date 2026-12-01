<script module lang="ts">
	export interface TabItem<K = string> {
		id: K;
		label: string;
		count?: number;
	}
</script>

<script lang="ts" generics="T extends string = string">
	import type { Snippet } from 'svelte';
	import { Spring } from 'svelte/motion';

	interface Props {
		tabs: TabItem<T>[];
		active?: T;
		onchange?: (id: T) => void;
		children?: Snippet<[T]>;
		class?: string;
	}

	let {
		tabs,
		active = $bindable(tabs[0]?.id),
		onchange,
		children,
		class: className = ''
	}: Props = $props();

	function selectTab(id: T) {
		active = id;
		onchange?.(id);
	}

	const buttons: Partial<Record<T, HTMLButtonElement>> = {};
	const pill = new Spring({ x: 0, w: 0 }, { stiffness: 0.12, damping: 0.6 });
	let measured = $state(false);
	let pillEl: HTMLElement | undefined = $state();

	$effect(() => {
		const btn = active === undefined ? undefined : buttons[active];
		if (!btn) return;
		// first placement snaps so the pill doesn't fly in from 0
		pill.set({ x: btn.offsetLeft, w: btn.offsetWidth }, { instant: !measured });
		measured = true;
	});

	// ponytail: spring output is continuous, so it goes through style; tailwind can't express it. buttons re-measure only when active/tabs change, not on container resize
	$effect(() => {
		if (!pillEl) return;
		pillEl.style.width = `${pill.current.w}px`;
		pillEl.style.transform = `translateX(${pill.current.x}px)`;
	});
</script>

<div class="space-y-6 {className}">
	<div
		class="relative flex items-center gap-2 p-1.5 rounded-xl bg-surface-elevated/30 border border-white/10 w-fit backdrop-blur-md"
	>
		<div
			bind:this={pillEl}
			aria-hidden="true"
			class="absolute left-0 inset-y-1.5 rounded-lg bg-brand-primary shadow-sm {measured
				? ''
				: 'opacity-0'}"
		></div>
		{#each tabs as tab (tab.id)}
			<button
				bind:this={buttons[tab.id]}
				type="button"
				class="relative px-4 py-2 rounded-lg text-xs font-semibold uppercase tracking-wider transition-colors duration-200 cursor-pointer {active ===
				tab.id
					? 'text-black font-bold'
					: 'text-white/60 hover:text-white hover:bg-white/5'}"
				onclick={() => selectTab(tab.id)}
			>
				{tab.label}
				{#if tab.count !== undefined}
					<span
						class="ml-1 px-1.5 py-0.5 rounded-full text-[10px] {active === tab.id
							? 'bg-black/20 text-black'
							: 'bg-white/10 text-white/70'}"
					>
						{tab.count}
					</span>
				{/if}
			</button>
		{/each}
	</div>

	{#if children}
		{@render children(active)}
	{/if}
</div>
