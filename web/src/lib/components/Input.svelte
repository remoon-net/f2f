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
	class="w-full rounded-lg border bg-slate-950/70 px-3 py-2 text-sm text-slate-100 placeholder:text-slate-500 transition focus:outline-none focus:ring-2 disabled:cursor-not-allowed disabled:opacity-50 {invalid
		? 'border-rose-500/70 focus:ring-rose-500/40'
		: 'border-slate-700 focus:border-sky-500 focus:ring-sky-500/30'} {className}"
/>
