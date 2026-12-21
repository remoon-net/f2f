<script lang="ts">
	import '../app.css';
	import { page } from '$app/state';
	import appIcon from '#lib/assets/icon.png';
	import Toaster from '#lib/components/Toaster.svelte';
	import type { LayoutProps } from './$types';

	let { children }: LayoutProps = $props();

	const nav = [
		{ href: '/', label: '主页' },
		{ href: '/friends/', label: '好友' },
		{ href: '/profiles/', label: '策略方案' },
		{ href: '/services/', label: '服务' },
		{ href: '/linkers/', label: '连接器' },
		{ href: '/settings/', label: '设置' }
	];

	function isActive(href: string, pathname: string): boolean {
		if (href === '/') {
			return pathname === '/';
		}
		return pathname === href || pathname.startsWith(href);
	}
</script>

<svelte:head>
	<link rel="icon" href={appIcon} />
</svelte:head>

<div class="min-h-screen bg-slate-50 text-slate-900 dark:bg-slate-950 dark:text-slate-100">
	<div class="mx-auto flex min-h-screen w-full max-w-6xl flex-col lg:flex-row">
		<aside
			class="border-b border-slate-200 bg-white px-4 py-4 lg:w-60 lg:shrink-0 lg:border-r lg:border-b-0 lg:px-5 lg:py-6 dark:border-slate-800/80 dark:bg-slate-900/40"
		>
			<a
				href="/"
				class="inline-flex items-center gap-2.5 rounded-lg focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-brand-400"
			>
				<img src={appIcon} alt="" class="h-8 w-8 rounded-lg" />
				<span class="leading-tight">
					<span class="block text-sm font-semibold tracking-wide text-slate-900 dark:text-slate-100">we-local</span>
					<span class="block text-xs text-slate-500">管理面板</span>
				</span>
			</a>
			<nav
				class="mt-4 flex gap-1.5 overflow-x-auto lg:mt-8 lg:flex-col"
				aria-label="主导航"
			>
				{#each nav as item (item.href)}
					{@const active = isActive(item.href, page.url.pathname)}
					<a
						href={item.href}
						aria-current={active ? 'page' : undefined}
						class="group flex shrink-0 items-center gap-3 rounded-lg px-3 py-2 text-sm transition focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-brand-400 {active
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
		</aside>
		<main class="min-w-0 flex-1 px-4 py-6 sm:px-6 lg:px-10 lg:py-10">
			{@render children()}
		</main>
	</div>
	<Toaster />
</div>
