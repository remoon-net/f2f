<script lang="ts">
	import { goto, invalidate } from '$app/navigation';
	import Button from '#lib/components/Button.svelte';
	import ButtonLink from '#lib/components/ButtonLink.svelte';
	import Card from '#lib/components/Card.svelte';
	import ProfileForm from '#lib/components/ProfileForm.svelte';
	import type { PageProps } from './$types';

	let { data }: PageProps = $props();
</script>

<svelte:head>
	<title>编辑策略方案 · we-local</title>
</svelte:head>

<div class="space-y-6">
	<header class="flex flex-wrap items-start justify-between gap-4">
		<div class="space-y-2">
			<p class="text-xs font-medium uppercase tracking-widest text-brand-600 dark:text-brand-400">we-local</p>
			<h1 class="text-2xl font-semibold tracking-tight sm:text-3xl">编辑策略方案</h1>
			<p class="text-sm text-slate-600 dark:text-slate-400">
				修改后引用该策略方案的好友会按新的直连策略重新连接，并只能访问所选服务。
			</p>
		</div>
		<ButtonLink href="/profiles/">返回策略方案列表</ButtonLink>
	</header>

	{#if data.loadError}
		<Card>
			<div class="flex flex-col items-center gap-4 py-8 text-center">
				<p class="text-sm text-rose-600 dark:text-rose-300">{data.loadError}</p>
				<Button onclick={() => void invalidate('app:profiles')}>重试</Button>
			</div>
		</Card>
	{:else if data.profile}
		{#key data.profile.id}
			<Card title={`编辑策略方案 ${data.profile.name}`}>
				<ProfileForm
					profile={data.profile}
					services={data.services}
					servicesError={data.servicesError}
					onSaved={() => void goto('/profiles/')}
					onCancel={() => void goto('/profiles/')}
				/>
			</Card>
		{/key}
	{/if}
</div>
