<script lang="ts">
	import type { Snippet } from 'svelte';

	type Variant = 'primary' | 'secondary' | 'ghost' | 'danger';
	type Size = 'sm' | 'md';

	let {
		variant = 'secondary',
		size = 'md',
		type = 'button',
		disabled = false,
		loading = false,
		class: className = '',
		title,
		ariaLabel,
		onclick,
		children
	}: {
		variant?: Variant;
		size?: Size;
		type?: 'button' | 'submit' | 'reset';
		disabled?: boolean;
		loading?: boolean;
		class?: string;
		title?: string;
		ariaLabel?: string;
		onclick?: (event: MouseEvent) => void;
		children: Snippet;
	} = $props();

	const variants: Record<Variant, string> = {
		primary: 'bg-brand-500 text-white hover:bg-brand-600 focus-visible:ring-brand-400',
		secondary:
			'border border-slate-300 bg-white text-slate-800 hover:bg-slate-100 focus-visible:ring-slate-500 dark:border-slate-700 dark:bg-slate-800/80 dark:text-slate-100 dark:hover:bg-slate-700',
		ghost:
			'text-slate-700 hover:bg-slate-100 hover:text-slate-900 focus-visible:ring-slate-600 dark:text-slate-300 dark:hover:bg-slate-800 dark:hover:text-slate-100',
		danger:
			'border border-rose-300 bg-rose-50 text-rose-700 hover:bg-rose-100 focus-visible:ring-rose-400 dark:border-rose-500/40 dark:bg-rose-500/10 dark:text-rose-200 dark:hover:bg-rose-500/20'
	};

	const sizes: Record<Size, string> = {
		sm: 'h-8 px-2.5 text-xs',
		md: 'h-9 px-3.5 text-sm'
	};
</script>

<button
	{type}
	disabled={disabled || loading}
	{title}
	aria-label={ariaLabel}
	aria-busy={loading}
	onclick={onclick}
	class="inline-flex items-center justify-center gap-1.5 rounded-lg font-medium transition focus-visible:outline-none focus-visible:ring-2 disabled:cursor-not-allowed disabled:opacity-50 {variants[
		variant
	]} {sizes[size]} {className}"
>
	{#if loading}
		<span
			class="h-3.5 w-3.5 animate-spin rounded-full border-2 border-current border-t-transparent"
			aria-hidden="true"
		></span>
	{/if}
	{@render children()}
</button>
