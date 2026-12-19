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
		class: className = ''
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
	aria-invalid={invalid || undefined}
	class="w-full resize-y rounded-lg border bg-slate-950/70 px-3 py-2 text-sm text-slate-100 placeholder:text-slate-500 transition focus:outline-none focus:ring-2 disabled:cursor-not-allowed disabled:opacity-50 {invalid
		? 'border-rose-500/70 focus:ring-rose-500/40'
		: 'border-slate-700 focus:border-sky-500 focus:ring-sky-500/30'} {className}"
></textarea>
