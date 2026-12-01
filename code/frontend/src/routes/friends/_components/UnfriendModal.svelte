<script lang="ts">
	import Button from '#lib/components/ui/Button.svelte';
	import Modal from '#lib/components/ui/Modal.svelte';
	import type { FriendEntry } from '#lib/types/generated/models.js';

	interface Props {
		friend: FriendEntry | null;
		onClose: () => void;
		onConfirm: (friend: FriendEntry) => Promise<void>;
	}

	let { friend, onClose, onConfirm }: Props = $props();
	let removing = $state(false);

	async function confirm(target: FriendEntry) {
		removing = true;
		try {
			await onConfirm(target);
		} finally {
			removing = false;
		}
	}
</script>

<Modal
	isOpen={friend !== null}
	title={friend ? `Unfriend ${friend.user.username}?` : ''}
	maxWidth="md"
	{onClose}
>
	<p class="text-white/70">You will need a new friend request to become friends again.</p>
	{#snippet actions()}
		<div class="flex justify-end gap-3">
			<Button variant="ghost" onclick={onClose}>Cancel</Button>
			{#if friend}
				<Button loading={removing} variant="secondary" onclick={() => confirm(friend)}>
					Unfriend
				</Button>
			{/if}
		</div>
	{/snippet}
</Modal>
