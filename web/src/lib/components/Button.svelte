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
		primary: 'bg-sky-500 text-slate-950 hover:bg-sky-400 focus-visible:ring-sky-400',
		secondary:
			'border border-slate-700 bg-slate-800/80 text-slate-100 hover:bg-slate-700 focus-visible:ring-slate-500',
		ghost: 'text-slate-300 hover:bg-slate-800 hover:text-slate-100 focus-visible:ring-slate-600',
		danger:
			'border border-rose-500/40 bg-rose-500/10 text-rose-200 hover:bg-rose-500/20 focus-visible:ring-rose-400'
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
