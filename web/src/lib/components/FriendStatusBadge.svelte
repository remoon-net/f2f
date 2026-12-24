<script lang="ts">
	import { t, type MessageKey } from '#lib/i18n.svelte.js';
	import type { FriendConnectionState } from '#lib/types.js';

	let { state = 'disconnected' }: { state?: FriendConnectionState } = $props();

	const labelKeys: Record<FriendConnectionState, MessageKey> = {
		disconnected: 'friendStatus.disconnected',
		connecting: 'friendStatus.connecting',
		relay: 'friendStatus.relay',
		direct: 'friendStatus.direct'
	};

	const styles: Record<FriendConnectionState, string> = {
		disconnected:
			'border-slate-300 bg-slate-100 text-slate-600 dark:border-slate-600 dark:bg-slate-800 dark:text-slate-400',
		connecting:
			'border-amber-500/30 bg-amber-500/10 text-amber-700 dark:border-amber-400/30 dark:text-amber-300',
		relay:
			'border-sky-500/30 bg-sky-500/10 text-sky-700 dark:border-sky-400/30 dark:text-sky-300',
		direct:
			'border-emerald-500/30 bg-emerald-500/10 text-emerald-700 dark:border-emerald-400/30 dark:text-emerald-300'
	};

	const label = $derived(t(labelKeys[state]));
	const style = $derived(styles[state]);
</script>

<span
	class="inline-flex shrink-0 items-center gap-1 rounded-full border px-2 py-0.5 text-[11px] {style}"
>
	<span
		class="h-1.5 w-1.5 rounded-full bg-current {state === 'connecting' ? 'animate-pulse' : ''}"
		aria-hidden="true"
	></span>
	{label}
</span>
