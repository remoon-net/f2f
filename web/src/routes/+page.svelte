<script lang="ts">
	import { onMount } from 'svelte';
	import { ApiError, errorMessage, getSiteSettings, updateSettingValue } from '#lib/api.js';
	import { notifications } from '#lib/notifications.svelte.js';
	import type { SiteSettings } from '#lib/types.js';
	import Button from '#lib/components/Button.svelte';
	import Card from '#lib/components/Card.svelte';
	import FieldError from '#lib/components/FieldError.svelte';
	import Input from '#lib/components/Input.svelte';
	import LoadingState from '#lib/components/LoadingState.svelte';
	import Textarea from '#lib/components/Textarea.svelte';

	let settings = $state<SiteSettings | null>(null);
	let loading = $state(true);
	let loadError = $state<string | null>(null);
	let saving = $state(false);
	let nameError = $state<string | null>(null);
	let profileError = $state<string | null>(null);

	let form = $state({
		name: '',
		title: '',
		bio: '',
		avatar: ''
	});

	function applySettings(value: SiteSettings) {
		settings = value;
		form = {
			name: value.name,
			title: value.profile.title,
			bio: value.profile.bio,
			avatar: value.profile.avatar
		};
	}

	async function load(showSpinner = true) {
		if (showSpinner) {
			loading = true;
		}
		loadError = null;
		try {
			applySettings(await getSiteSettings());
		} catch (error) {
			loadError = errorMessage(error);
		} finally {
			loading = false;
		}
	}

	onMount(() => {
		void load();
	});

	function settingError(error: unknown): string {
		if (error instanceof ApiError) {
			const fields = error.fieldErrors();
			return fields.value || error.message;
		}
		return errorMessage(error);
	}

	async function save(event: SubmitEvent) {
		event.preventDefault();
		if (saving || !settings) {
			return;
		}
		const nameRow = settings.rows.name;
		const profileRow = settings.rows.profile;
		if (!nameRow || !profileRow) {
			loadError = '缺少默认 settings 记录';
			return;
		}
		saving = true;
		nameError = null;
		profileError = null;
		try {
			const results = await Promise.allSettled([
				updateSettingValue(nameRow.id, form.name.trim()),
				updateSettingValue(profileRow.id, {
					title: form.title,
					bio: form.bio,
					avatar: form.avatar.trim()
				})
			]);
			const [nameResult, profileResult] = results;
			if (nameResult.status === 'rejected') {
				nameError = settingError(nameResult.reason);
			}
			if (profileResult.status === 'rejected') {
				profileError = settingError(profileResult.reason);
			}
			if (nameResult.status === 'fulfilled' && profileResult.status === 'fulfilled') {
				notifications.success('主页设置已保存');
				await load(false);
			} else if (nameResult.status === 'fulfilled') {
				notifications.error('主页资料保存失败');
				await load(false);
			} else {
				notifications.error('主页设置保存失败');
			}
		} finally {
			saving = false;
		}
	}

	const previewTitle = $derived(form.title.trim() || form.name.trim() || '未命名');
	const previewBio = $derived(form.bio.trim() || '暂无简介');
	const previewInitial = $derived((form.name.trim() || form.title.trim() || 'W').charAt(0).toUpperCase());

	function hostURL(host: string, path = '/'): string {
		const port = typeof window === 'undefined' ? '7799' : window.location.port;
		return `http://${host}${port ? `:${port}` : ''}${path}`;
	}
</script>

<svelte:head>
	<title>主页设置 · well-net</title>
</svelte:head>

<div class="space-y-6">
	<header class="space-y-2">
		<p class="text-xs font-medium uppercase tracking-widest text-brand-600 dark:text-brand-400">well-net</p>
		<h1 class="text-2xl font-semibold tracking-tight sm:text-3xl">主页设置</h1>
		<p class="text-sm text-slate-600 dark:text-slate-400">配置显示名称与个人资料，好友通过 well-known 发现你的主页。</p>
	</header>

	{#if loading}
		<Card>
			<LoadingState label="正在读取设置…" />
		</Card>
	{:else if loadError}
		<Card>
			<div class="flex flex-col items-center gap-4 py-8 text-center">
				<p class="text-sm text-rose-600 dark:text-rose-300">{loadError}</p>
				<Button onclick={() => void load()}>重试</Button>
			</div>
		</Card>
	{:else}
		<div class="grid gap-6 xl:grid-cols-[minmax(0,1fr)_20rem]">
			<Card title="个人资料" description="名称用于 well-known 发现，资料展示在主页。">
				<form class="space-y-5" onsubmit={save}>
					<div class="space-y-1.5">
						<label for="setting-name" class="block text-sm font-medium text-slate-800 dark:text-slate-200">显示名称</label>
						<Input
							id="setting-name"
							bind:value={form.name}
							placeholder="alice"
							disabled={saving}
							invalid={Boolean(nameError)}
							maxlength={100}
						/>
						<p class="text-xs text-slate-500">最多 100 个字符，显示在 well-known 的 name 字段</p>
						<FieldError message={nameError} />
					</div>

					<div class="grid gap-5 sm:grid-cols-2">
						<div class="space-y-1.5">
							<label for="setting-title" class="block text-sm font-medium text-slate-800 dark:text-slate-200">主页标题</label>
							<Input
								id="setting-title"
								bind:value={form.title}
								placeholder="Alice 的小站"
								disabled={saving}
								invalid={Boolean(profileError)}
								maxlength={200}
							/>
						</div>
						<div class="space-y-1.5">
							<label for="setting-avatar" class="block text-sm font-medium text-slate-800 dark:text-slate-200">头像地址</label>
							<Input
								id="setting-avatar"
								bind:value={form.avatar}
								placeholder="https://example.com/avatar.png"
								disabled={saving}
								invalid={Boolean(profileError)}
								maxlength={2000}
							/>
						</div>
					</div>

					<div class="space-y-1.5">
						<label for="setting-bio" class="block text-sm font-medium text-slate-800 dark:text-slate-200">简介</label>
						<Textarea
							id="setting-bio"
							bind:value={form.bio}
							placeholder="介绍一下自己"
							disabled={saving}
							invalid={Boolean(profileError)}
							maxlength={2000}
							rows={4}
						/>
						<FieldError message={profileError} />
					</div>

					<div class="flex justify-end">
						<Button variant="primary" type="submit" loading={saving}>保存设置</Button>
					</div>
				</form>
			</Card>

			<div class="space-y-6">
				<Card title="主页预览" description="保存后立即生效">
					<div class="space-y-4">
						<div class="flex items-center gap-3">
							{#if form.avatar.trim()}
								<img
									src={form.avatar.trim()}
									alt="头像预览"
									class="h-12 w-12 rounded-full border border-slate-300 object-cover dark:border-slate-700"
									onerror={(event) => {
										(event.currentTarget as HTMLImageElement).style.display = 'none';
									}}
								/>
							{:else}
								<span
									class="flex h-12 w-12 items-center justify-center rounded-full bg-brand-500/20 text-lg font-semibold text-brand-700 dark:text-brand-200"
								>
									{previewInitial}
								</span>
							{/if}
							<div class="min-w-0">
								<p class="truncate text-base font-semibold text-slate-900 dark:text-slate-100">
									{previewTitle}
								</p>
								<p class="truncate text-xs text-slate-500">{form.name.trim() || '未填写显示名称'}</p>
							</div>
						</div>
						<p class="whitespace-pre-wrap text-sm text-slate-600 dark:text-slate-400">{previewBio}</p>
					</div>
				</Card>

				<Card title="访问地址">
					<dl class="space-y-3 text-xs">
						<div class="space-y-1">
							<dt class="text-slate-500">主页</dt>
							<dd class="break-all font-mono text-brand-700 dark:text-brand-300">{hostURL('well.localhost')}</dd>
						</div>
						<div class="space-y-1">
							<dt class="text-slate-500">well-known 服务发现</dt>
							<dd class="break-all font-mono text-brand-700 dark:text-brand-300">
								{hostURL('well.localhost', '/.well-known/well-net.json')}
							</dd>
						</div>
					</dl>
				</Card>
			</div>
		</div>
	{/if}
</div>
