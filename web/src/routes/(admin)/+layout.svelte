<script lang="ts">
	import { afterNavigate } from '$app/navigation';
	import { page } from '$app/state';
	import appIcon from '#lib/assets/icon.png';
	import { t } from '#lib/i18n.svelte.js';
	import type { LayoutProps } from './$types';

	let { children, data }: LayoutProps = $props();

	let navOpen = $state(false);
	let closing = $state(false);
	let drawerEl = $state<HTMLDialogElement | null>(null);
	let closeTimer: ReturnType<typeof setTimeout> | null = null;

	const nav = $derived([
		{ href: '/', label: t('nav.home') },
		{ href: '/friends/', label: t('nav.friends') },
		{ href: '/profiles/', label: t('nav.profiles') },
		{ href: '/services/', label: t('nav.services') },
		{ href: '/linkers/', label: t('nav.linkers') },
		{ href: '/settings/', label: t('nav.settings') }
	]);

	function isActive(href: string, pathname: string): boolean {
		if (href === '/') {
			return pathname === '/';
		}
		return pathname === href || pathname.startsWith(href);
	}

	function openNav() {
		if (closeTimer) {
			clearTimeout(closeTimer);
			closeTimer = null;
		}
		closing = false;
		navOpen = true;
	}

	function closeNav() {
		if (closing) return;
		if (!navOpen || !drawerEl?.open) {
			navOpen = false;
			return;
		}
		if (window.matchMedia('(prefers-reduced-motion: reduce)').matches) {
			navOpen = false;
			return;
		}
		closing = true;
		closeTimer = setTimeout(() => {
			closeTimer = null;
			closing = false;
			navOpen = false;
		}, 180);
	}

	function handleDrawerClose() {
		if (closeTimer) {
			clearTimeout(closeTimer);
			closeTimer = null;
		}
		closing = false;
		navOpen = false;
	}

	function handleDrawerClick(event: MouseEvent) {
		if (event.target === drawerEl) {
			closeNav();
		}
	}

	function handleDrawerKeydown(event: KeyboardEvent) {
		if (event.key === 'Escape') {
			event.preventDefault();
			closeNav();
		}
	}

	afterNavigate(() => {
		closeNav();
	});

	$effect(() => {
		return () => {
			if (closeTimer) {
				clearTimeout(closeTimer);
				closeTimer = null;
			}
		};
	});

	$effect(() => {
		const el = drawerEl;
		if (!el) return;
		if (navOpen && !el.open) {
			el.showModal();
		} else if (!navOpen && el.open) {
			el.close();
		}
	});

	$effect(() => {
		if (!navOpen) return;
		const previous = document.body.style.overflow;
		document.body.style.overflow = 'hidden';
		return () => {
			document.body.style.overflow = previous;
		};
	});

	$effect(() => {
		const desktop = window.matchMedia('(min-width: 1024px)');
		const handleChange = () => {
			if (desktop.matches) {
				handleDrawerClose();
			}
		};
		handleChange();
		desktop.addEventListener('change', handleChange);
		return () => desktop.removeEventListener('change', handleChange);
	});
</script>

{#snippet brand()}
	<a
		href="/"
		class="inline-flex items-center gap-2.5 rounded-lg focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-brand-400"
	>
		<img src={appIcon} alt="" class="h-8 w-8 rounded-lg" />
		<span class="leading-tight">
			<span class="block text-sm font-semibold tracking-wide text-slate-900 dark:text-slate-100">we-local</span>
			<span class="block text-xs text-slate-500">{t('layout.subtitle')}</span>
		</span>
	</a>
{/snippet}

{#snippet navItems(closeOnClick: boolean)}
	<nav class="flex flex-col gap-1" aria-label={t('layout.mainNav')}>
		{#each nav as item (item.href)}
			{@const active = isActive(item.href, page.url.pathname)}
			<a
				href={item.href}
				aria-current={active ? 'page' : undefined}
				onclick={() => {
					if (closeOnClick) closeNav();
				}}
				class="group flex items-center gap-3 rounded-lg px-3 py-2 text-sm transition focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-brand-400 {active
					? 'bg-brand-500/15 text-brand-700 dark:text-brand-200'
					: 'text-slate-600 hover:bg-slate-100 hover:text-slate-900 dark:text-slate-400 dark:hover:bg-slate-800/70 dark:hover:text-slate-100'}"
			>
				<span
					class="h-1.5 w-1.5 rounded-full {active
						? 'bg-brand-400'
						: 'bg-slate-400 group-hover:bg-slate-600 dark:bg-slate-600 dark:group-hover:bg-slate-400'}"
					aria-hidden="true"
				></span>
				<span class="font-medium">{item.label}</span>
			</a>
		{/each}
	</nav>
{/snippet}

{#snippet sidebarFooter()}
	<div class="mt-auto flex items-center justify-between gap-2 border-t border-slate-200 pt-4 text-xs text-slate-500 dark:border-slate-800/80">
		<a
			href="https://github.com/remoon-net/we"
			target="_blank"
			rel="noopener noreferrer"
			class="inline-flex items-center gap-1.5 transition hover:text-brand-600 focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-brand-400 dark:hover:text-brand-300"
		>
			<svg class="h-3.5 w-3.5" viewBox="0 0 24 24" fill="currentColor" aria-hidden="true">
				<path d="M12 .5a12 12 0 0 0-3.8 23.4c.6.1.8-.3.8-.6v-2.1c-3.3.7-4-1.4-4-1.4-.6-1.4-1.4-1.8-1.4-1.8-1.1-.8.1-.8.1-.8 1.2.1 1.9 1.3 1.9 1.3 1.1 1.9 2.9 1.3 3.6 1 .1-.8.4-1.3.8-1.6-2.7-.3-5.5-1.3-5.5-5.9 0-1.3.5-2.4 1.2-3.2-.1-.3-.5-1.5.1-3.1 0 0 1-.3 3.3 1.2a11.5 11.5 0 0 1 6 0c2.3-1.5 3.3-1.2 3.3-1.2.6 1.6.2 2.8.1 3.1.8.8 1.2 1.9 1.2 3.2 0 4.6-2.8 5.6-5.5 5.9.4.4.8 1.1.8 2.2v3.2c0 .3.2.7.8.6A12 12 0 0 0 12 .5Z" />
			</svg>
			<span>{t('layout.source')}</span>
		</a>
		{#if data.version}
			<span class="font-mono" title={t('settings.version')}>v{data.version}</span>
		{/if}
	</div>
{/snippet}

<div class="flex min-h-screen flex-col bg-slate-50 text-slate-900 dark:bg-slate-950 dark:text-slate-100">
	<header
		class="sticky top-0 z-20 flex items-center gap-2 border-b border-slate-200 bg-white/90 px-4 py-3 backdrop-blur lg:hidden dark:border-slate-800/80 dark:bg-slate-950/90"
	>
		<button
			type="button"
			onclick={openNav}
			aria-label={t('layout.openNav')}
			aria-controls="mobile-navigation"
			aria-expanded={navOpen}
			class="-ml-1 inline-flex h-9 w-9 items-center justify-center rounded-lg text-slate-600 transition hover:bg-slate-100 hover:text-slate-900 focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-brand-400 dark:text-slate-400 dark:hover:bg-slate-800 dark:hover:text-slate-100"
		>
			<svg class="h-5 w-5" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.8" aria-hidden="true">
				<path stroke-linecap="round" d="M4 7h16M4 12h16M4 17h16" />
			</svg>
		</button>
		{@render brand()}
	</header>

	<div class="mx-auto flex w-full max-w-6xl flex-1 flex-col lg:flex-row">
		<aside
			class="hidden shrink-0 overflow-y-auto border-r border-slate-200 bg-white px-5 py-6 lg:sticky lg:top-0 lg:flex lg:h-screen lg:w-60 lg:flex-col dark:border-slate-800/80 dark:bg-slate-900/40"
		>
			{@render brand()}
			<div class="mt-8">
				{@render navItems(false)}
			</div>
			{@render sidebarFooter()}
		</aside>
		<main class="min-w-0 flex-1 px-4 py-6 sm:px-6 lg:px-10 lg:py-10">
			{@render children()}
		</main>
	</div>

	<dialog
		bind:this={drawerEl}
		id="mobile-navigation"
		onclose={handleDrawerClose}
		onclick={handleDrawerClick}
		onkeydown={handleDrawerKeydown}
		class="m-0 h-dvh max-h-none w-72 max-w-[85vw] border-0 bg-white p-0 text-slate-900 shadow-xl backdrop:bg-slate-900/50 dark:bg-slate-900 dark:text-slate-100 lg:hidden {closing
			? 'closing'
			: ''}"
	>
		<div class="flex h-full flex-col overflow-y-auto p-4">
			<div class="flex items-center justify-between gap-3">
				{@render brand()}
				<button
					type="button"
					onclick={closeNav}
					aria-label={t('layout.closeNav')}
					class="inline-flex h-9 w-9 shrink-0 items-center justify-center rounded-lg text-slate-500 transition hover:bg-slate-100 hover:text-slate-900 focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-brand-400 dark:text-slate-400 dark:hover:bg-slate-800 dark:hover:text-slate-100"
				>
					<svg class="h-5 w-5" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.8" aria-hidden="true">
						<path stroke-linecap="round" d="M6 6l12 12M18 6L6 18" />
					</svg>
				</button>
			</div>
			<div class="mt-6">
				{@render navItems(true)}
			</div>
			{@render sidebarFooter()}
		</div>
	</dialog>
</div>

<style>
	@keyframes drawer-slide-in {
		from {
			transform: translateX(-100%);
		}
		to {
			transform: none;
		}
	}

	dialog[open] {
		animation: drawer-slide-in 180ms ease-out;
	}

	dialog[open]::backdrop {
		animation: backdrop-fade-in 180ms ease-out;
	}

	dialog.closing {
		animation: drawer-slide-out 160ms ease-in forwards;
	}

	dialog.closing::backdrop {
		animation: backdrop-fade-out 160ms ease-in forwards;
	}

	@keyframes drawer-slide-out {
		from {
			transform: none;
		}
		to {
			transform: translateX(-100%);
		}
	}

	@keyframes backdrop-fade-in {
		from {
			opacity: 0;
		}
		to {
			opacity: 1;
		}
	}

	@keyframes backdrop-fade-out {
		from {
			opacity: 1;
		}
		to {
			opacity: 0;
		}
	}
</style>
