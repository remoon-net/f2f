<script lang="ts">
	let {
		checked = $bindable(false),
		label,
		disabled = false,
		ariaLabel,
		onchange
	}: {
		checked?: boolean;
		label?: string;
		disabled?: boolean;
		ariaLabel?: string;
		onchange?: (checked: boolean) => void;
	} = $props();

	function toggle() {
		checked = !checked;
		onchange?.(checked);
	}
</script>

<button
	type="button"
	role="switch"
	aria-checked={checked}
	aria-label={ariaLabel}
	{disabled}
	onclick={toggle}
	class="group inline-flex items-center gap-2.5 rounded-lg text-left transition focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-brand-400 disabled:cursor-not-allowed disabled:opacity-50"
>
	<span
		class="relative inline-flex h-5 w-9 shrink-0 items-center rounded-full transition {checked
			? 'bg-brand-500'
			: 'bg-slate-300 dark:bg-slate-700'}"
		aria-hidden="true"
	>
		<span
			class="inline-block h-4 w-4 transform rounded-full bg-white shadow transition {checked
				? 'translate-x-4'
				: 'translate-x-0.5'}"
		></span>
	</span>
	{#if label}
		<span class="text-sm text-slate-800 dark:text-slate-200">{label}</span>
	{/if}
</button>
