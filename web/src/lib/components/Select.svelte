<script lang="ts">
	let {
		value = $bindable(''),
		id,
		name,
		disabled = false,
		required = false,
		invalid = false,
		options,
		onchange,
		class: className = ''
	}: {
		value?: string;
		id?: string;
		name?: string;
		disabled?: boolean;
		required?: boolean;
		invalid?: boolean;
		options: { value: string; label: string }[];
		onchange?: (value: string) => void;
		class?: string;
	} = $props();

	function handleChange(event: Event) {
		const next = (event.currentTarget as HTMLSelectElement).value;
		value = next;
		onchange?.(next);
	}
</script>

<div class="relative">
	<select
		{id}
		{name}
		{disabled}
		{required}
		value={value}
		onchange={handleChange}
		aria-invalid={invalid || undefined}
		class="w-full appearance-none rounded-lg border bg-white py-2 pl-3 pr-9 text-sm text-slate-900 transition focus:outline-none focus:ring-2 disabled:cursor-not-allowed disabled:opacity-50 dark:bg-slate-950/70 dark:text-slate-100 {invalid
			? 'border-rose-500/70 focus:ring-rose-500/40'
			: 'border-slate-300 focus:border-brand-500 focus:ring-brand-500/30 dark:border-slate-700'} {className}"
	>
		{#each options as option (option.value)}
			<option value={option.value}>{option.label}</option>
		{/each}
	</select>
	<svg
		class="pointer-events-none absolute top-1/2 right-3 h-4 w-4 -translate-y-1/2 text-slate-500 dark:text-slate-400"
		viewBox="0 0 24 24"
		fill="none"
		stroke="currentColor"
		stroke-width="2"
		stroke-linecap="round"
		stroke-linejoin="round"
		aria-hidden="true"
	>
		<path d="m6 9 6 6 6-6" />
	</svg>
</div>
