<script lang="ts">
	let {
		value = $bindable(''),
		id,
		placeholder,
		name,
		rows = 3,
		disabled = false,
		required = false,
		invalid = false,
		maxlength,
		class: className = '',
		oninput
	}: {
		value?: string;
		id?: string;
		placeholder?: string;
		name?: string;
		rows?: number;
		disabled?: boolean;
		required?: boolean;
		invalid?: boolean;
		maxlength?: number;
		class?: string;
		oninput?: (event: Event) => void;
	} = $props();
</script>

<textarea
	{id}
	{placeholder}
	{name}
	{rows}
	{disabled}
	{required}
	{maxlength}
	bind:value
	{oninput}
	aria-invalid={invalid || undefined}
	class="w-full resize-y rounded-lg border bg-white px-3 py-2 text-sm text-slate-900 placeholder:text-slate-500 transition focus:outline-none focus:ring-2 disabled:cursor-not-allowed disabled:opacity-50 dark:bg-slate-950/70 dark:text-slate-100 {invalid
		? 'border-rose-500/70 focus:ring-rose-500/40'
		: 'border-slate-300 focus:border-brand-500 focus:ring-brand-500/30 dark:border-slate-700'} {className}"
></textarea>
