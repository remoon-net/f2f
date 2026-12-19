<script lang="ts">
	let {
		value = $bindable(''),
		id,
		type = 'text',
		placeholder,
		name,
		disabled = false,
		readonly = false,
		required = false,
		invalid = false,
		inputmode,
		maxlength,
		class: className = ''
	}: {
		value?: string;
		id?: string;
		type?: string;
		placeholder?: string;
		name?: string;
		disabled?: boolean;
		readonly?: boolean;
		required?: boolean;
		invalid?: boolean;
		inputmode?: 'none' | 'text' | 'decimal' | 'numeric' | 'tel' | 'search' | 'email' | 'url';
		maxlength?: number;
		class?: string;
	} = $props();
</script>

<input
	{id}
	{type}
	{placeholder}
	{name}
	{disabled}
	{readonly}
	{required}
	{inputmode}
	{maxlength}
	bind:value
	aria-invalid={invalid || undefined}
	class="w-full rounded-lg border bg-white px-3 py-2 text-sm text-slate-900 placeholder:text-slate-500 transition focus:outline-none focus:ring-2 disabled:cursor-not-allowed disabled:opacity-50 dark:bg-slate-950/70 dark:text-slate-100 {invalid
		? 'border-rose-500/70 focus:ring-rose-500/40'
		: 'border-slate-300 focus:border-brand-500 focus:ring-brand-500/30 dark:border-slate-700'} {className}"
/>
