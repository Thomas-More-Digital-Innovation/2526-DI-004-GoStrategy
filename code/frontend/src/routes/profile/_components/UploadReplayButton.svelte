<script lang="ts">
	import { goto } from '$app/navigation';
	import { resolve } from '$app/paths';
	import { Upload } from '@lucide/svelte';
	import Button from '#lib/components/ui/Button.svelte';
	import { toastStore } from '#lib/state/toast.svelte.js';
	import { validateReplayJson } from '#lib/replayEngine.js';

	let fileInput = $state<HTMLInputElement | null>(null);

	async function handleFileSelected(event: Event) {
		const target = event.target as HTMLInputElement;
		const file = target.files?.[0];
		if (!file) return;

		try {
			const text = await file.text();
			const raw = JSON.parse(text);
			const result = validateReplayJson(raw);

			if (!result.valid || !result.data) {
				toastStore.error(result.error ?? 'Invalid replay format');
				return;
			}

			sessionStorage.setItem('gostrategy_local_replay', JSON.stringify(result.data));
			goto(resolve('game/local?replay=true'));
		} catch {
			toastStore.error('Failed to parse replay file as JSON');
		} finally {
			target.value = '';
		}
	}
</script>

<Button variant="ghost" size="sm" onclick={() => fileInput?.click()}>
	<Upload class="mr-1.5 size-3.5" />
	Upload Replay
</Button>
<input
	bind:this={fileInput}
	type="file"
	accept=".json,application/json"
	class="hidden"
	onchange={handleFileSelected}
/>
