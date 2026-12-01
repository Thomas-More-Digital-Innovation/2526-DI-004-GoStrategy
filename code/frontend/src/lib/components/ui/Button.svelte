<script lang="ts">
	import type { Snippet } from 'svelte';

	interface Props {
		type?: 'button' | 'submit' | 'reset';
		variant?: 'primary' | 'secondary' | 'ghost' | 'outline';
		size?: 'sm' | 'md' | 'lg';
		disabled?: boolean;
		loading?: boolean;
		onclick?: () => void;
		children: Snippet;
		class?: string;
		disabledMessage?: string;
		href?: string;
		target?: string;
		rel?: string;
	}

	let {
		type = 'button',
		variant = 'primary',
		size = 'md',
		disabled = false,
		loading = false,
		onclick,
		children,
		class: className = '',
		disabledMessage,
		href,
		target,
		rel
	}: Props = $props();

	const shared = `inline-flex items-center justify-center rounded-xl whitespace-nowrap uppercase tracking-wider font-bold
    cursor-pointer transition-[transform,box-shadow,filter,background-color] duration-200 ease-[cubic-bezier(0.34,1.56,0.64,1)] active:duration-75 active:ease-out
    focus-visible:outline-2 focus-visible:outline-offset-2 focus-visible:outline-white/70
    disabled:opacity-50 disabled:pointer-events-none disabled:shadow-none`;

	// hard edge in a darker shade of the face; sinks to 0 on press
	const raised = 'active:translate-y-1 active:shadow-none';

	const variants = {
		primary: `${raised} bg-brand-primary text-white hover:brightness-110
            shadow-[0_4px_0_0_color-mix(in_oklab,var(--color-brand-primary)_70%,black)]`,
		secondary: `${raised} bg-brand-secondary text-white hover:brightness-110
            shadow-[0_4px_0_0_color-mix(in_oklab,var(--color-brand-secondary)_70%,black)]`,
		outline: `${raised} border-2 border-brand-accent/50 text-brand-accent hover:bg-brand-accent/10
            shadow-[0_4px_0_0_color-mix(in_oklab,var(--color-brand-accent)_40%,transparent)]`,
		ghost: `text-brand-accent/80 hover:text-brand-accent hover:bg-brand-accent/10 active:bg-brand-accent/20`
	};

	const sizes = {
		sm: 'px-3 py-1.5 text-sm',
		md: 'px-5 py-2.5 text-base',
		lg: 'px-8 py-3.5 text-lg font-semibold'
	};
</script>

<div class="relative group inline-block {className}">
	{#if href}
		<!-- eslint-disable-next-line svelte/no-navigation-without-resolve -->
		<a {href} {target} {rel} {onclick} class="{shared} {variants[variant]} {sizes[size]} w-full">
			{@render children()}
		</a>
	{:else}
		<button
			{type}
			disabled={disabled || loading}
			{onclick}
			class="{shared} {variants[variant]} {sizes[size]} w-full"
		>
			{#if loading}
				<div class="absolute inset-0 flex items-center justify-center">
					<div
						class="w-4 h-4 border-2 border-white/20 border-t-current rounded-full animate-spin"
					></div>
				</div>
				<span class="opacity-0">
					{@render children()}
				</span>
			{:else}
				{@render children()}
			{/if}
		</button>
	{/if}

	{#if (disabled || loading) && disabledMessage}
		<div
			class="absolute top-full left-1/2 -translate-x-1/2 mt-2 px-2 py-1
            bg-black/80 backdrop-blur-sm text-white text-[10px] rounded-md
            pointer-events-none opacity-0 group-hover:opacity-100 transition-all duration-200
            z-50 whitespace-nowrap shadow-xl border border-white/10"
		>
			{disabledMessage}
		</div>
	{/if}
</div>
