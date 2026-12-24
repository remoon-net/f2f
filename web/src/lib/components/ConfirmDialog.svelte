<script lang="ts">
	import { t } from '#lib/i18n.svelte.js';
	import Button from './Button.svelte';

	let {
		open = $bindable(false),
		title,
		description = '',
		confirmLabel,
		cancelLabel,
		variant = 'danger',
		loading = false,
		onconfirm,
		onclose
	}: {
		open?: boolean;
		title: string;
		description?: string;
		confirmLabel?: string;
		cancelLabel?: string;
		variant?: 'danger' | 'primary';
		loading?: boolean;
		onconfirm?: () => void;
		onclose?: () => void;
	} = $props();

	const confirmText = $derived(confirmLabel ?? t('common.confirm'));
	const cancelText = $derived(cancelLabel ?? t('common.cancel'));

	let dialog = $state<HTMLDialogElement | null>(null);

	$effect(() => {
		const el = dialog;
		if (!el) {
			return;
		}
		if (open && !el.open) {
			el.showModal();
		} else if (!open && el.open) {
			el.close();
		}
	});

	function close() {
		if (loading) {
			return;
		}
		open = false;
		onclose?.();
	}

	function confirm() {
		onconfirm?.();
	}
</script>

<dialog
	bind:this={dialog}
	onclose={() => {
		open = false;
		onclose?.();
	}}
	oncancel={(event) => {
		event.preventDefault();
		close();
	}}
	class="m-auto max-h-[calc(100dvh-2rem)] w-[min(28rem,calc(100vw-2rem))] overflow-y-auto overscroll-contain rounded-xl border border-slate-200 bg-white p-0 text-slate-900 shadow-2xl backdrop:bg-slate-900/40 dark:border-slate-700 dark:bg-slate-900 dark:text-slate-100 dark:backdrop:bg-slate-950/70"
>
	<div class="space-y-4 p-5">
		<div class="space-y-1.5">
			<h2 class="text-base font-semibold text-slate-900 dark:text-slate-100">{title}</h2>
			{#if description}
				<p class="text-sm text-slate-600 dark:text-slate-400">{description}</p>
			{/if}
		</div>
		<div class="flex justify-end gap-2">
			<Button variant="ghost" disabled={loading} onclick={close}>{cancelText}</Button>
			<Button {variant} loading={loading} onclick={confirm}>{confirmText}</Button>
		</div>
	</div>
</dialog>
