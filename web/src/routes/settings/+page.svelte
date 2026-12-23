<script lang="ts">
	import { invalidate } from '$app/navigation';
	import { ApiError, errorMessage, updateSettingValue } from '#lib/api.js';
	import { notifications } from '#lib/notifications.svelte.js';
	import type { SiteSettings } from '#lib/types.js';
	import Button from '#lib/components/Button.svelte';
	import Card from '#lib/components/Card.svelte';
	import FieldError from '#lib/components/FieldError.svelte';
	import Input from '#lib/components/Input.svelte';
	import Textarea from '#lib/components/Textarea.svelte';
	import type { PageProps } from './$types';

	let { data }: PageProps = $props();

	let saving = $state(false);
	let nameError = $state<string | null>(null);
	let profileError = $state<string | null>(null);
	let stunError = $state<string | null>(null);
	let missingDefaultsError = $state<string | null>(null);

	let form = $state({
		name: '',
		title: '',
		bio: '',
		avatar: ''
	});

	let nextStunRowID = 0;
	let stunRows = $state([{ id: nextStunRowID++, value: '' }]);
	let dragIndex = $state<number | null>(null);
	let dragOverIndex = $state<number | null>(null);

	let syncedSignature = '';

	$effect(() => {
		const value: SiteSettings | null = data.settings;
		if (!value) {
			return;
		}
		const signature = JSON.stringify([value.name, value.profile, value.stunUrls]);
		if (signature !== syncedSignature) {
			syncedSignature = signature;
			form = {
				name: value.name,
				title: value.profile.title,
				bio: value.profile.bio,
				avatar: value.profile.avatar
			};
			const urls = value.stunUrls.map((url) => url.trim()).filter(Boolean);
			stunRows = (urls.length > 0 ? urls : ['']).map((url) => ({
				id: nextStunRowID++,
				value: url
			}));
		}
	});

	const currentStunURLs = $derived(
		stunRows
			.map((row) => row.value.trim())
			.filter(Boolean)
	);

	function addStunRow() {
		stunRows.push({ id: nextStunRowID++, value: '' });
	}

	function removeStunRow(index: number) {
		stunRows.splice(index, 1);
	}

	function startStunDrag(event: DragEvent, index: number) {
		dragIndex = index;
		dragOverIndex = index;
		if (event.dataTransfer) {
			event.dataTransfer.effectAllowed = 'move';
			event.dataTransfer.setData('text/plain', String(index));
		}
	}

	function dragOverStunRow(event: DragEvent, index: number) {
		if (dragIndex === null) {
			return;
		}
		event.preventDefault();
		dragOverIndex = index;
	}

	function dropStunRow(event: DragEvent, index: number) {
		event.preventDefault();
		if (dragIndex !== null && dragIndex !== index) {
			const [row] = stunRows.splice(dragIndex, 1);
			stunRows.splice(index, 0, row);
		}
		resetStunDrag();
	}

	function resetStunDrag() {
		dragIndex = null;
		dragOverIndex = null;
	}

	function settingError(error: unknown): string {
		if (error instanceof ApiError) {
			const fields = error.fieldErrors();
			return fields.value || error.message;
		}
		return errorMessage(error);
	}

	async function save(event: SubmitEvent) {
		event.preventDefault();
		const settings = data.settings;
		if (saving || !settings) {
			return;
		}
		const nameRow = settings.rows.name;
		const profileRow = settings.rows.profile;
		const stunRow = settings.rows.stun_urls;
		if (!nameRow || !profileRow || !stunRow) {
			missingDefaultsError = '缺少默认 settings 记录';
			return;
		}
		saving = true;
		nameError = null;
		profileError = null;
		stunError = null;
		missingDefaultsError = null;
		try {
			const results = await Promise.allSettled([
				updateSettingValue(nameRow.id, form.name.trim()),
				updateSettingValue(profileRow.id, {
					title: form.title,
					bio: form.bio,
					avatar: form.avatar.trim()
				}),
				updateSettingValue(stunRow.id, currentStunURLs)
			]);
			const [nameResult, profileResult, stunResult] = results;
			if (nameResult.status === 'rejected') {
				nameError = settingError(nameResult.reason);
			}
			if (profileResult.status === 'rejected') {
				profileError = settingError(profileResult.reason);
			}
			if (stunResult.status === 'rejected') {
				stunError = settingError(stunResult.reason);
			}
			if (
				nameResult.status === 'fulfilled' &&
				profileResult.status === 'fulfilled' &&
				stunResult.status === 'fulfilled'
			) {
				notifications.success('主页设置已保存');
				await invalidate('app:settings');
			} else if (nameResult.status === 'fulfilled' && profileResult.status === 'fulfilled') {
				notifications.error('STUN 设置保存失败');
			} else if (nameResult.status === 'fulfilled') {
				notifications.error('主页资料保存失败');
				await invalidate('app:settings');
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
	<title>主页设置 · we-local</title>
</svelte:head>

<div class="space-y-6">
	<header class="space-y-2">
		<p class="text-xs font-medium uppercase tracking-widest text-brand-600 dark:text-brand-400">we-local</p>
		<h1 class="text-2xl font-semibold tracking-tight sm:text-3xl">主页设置</h1>
		<p class="text-sm text-slate-600 dark:text-slate-400">配置显示名称与个人资料，用于展示你的主页。</p>
	</header>

	{#if data.loadError}
		<Card>
			<div class="flex flex-col items-center gap-4 py-8 text-center">
				<p class="text-sm text-rose-600 dark:text-rose-300">{data.loadError}</p>
				<Button onclick={() => void invalidate('app:settings')}>重试</Button>
			</div>
		</Card>
	{:else}
		<div class="grid gap-6 xl:grid-cols-[minmax(0,1fr)_20rem]">
			<Card title="个人资料" description="显示名称与个人资料展示在主页。">
				<form class="space-y-5" onsubmit={save}>
					{#if missingDefaultsError}
						<p
							class="rounded-lg border border-rose-300 bg-rose-50 px-3 py-2 text-sm text-rose-700 dark:border-rose-500/40 dark:bg-rose-500/10 dark:text-rose-200"
							role="alert"
						>
							{missingDefaultsError}
						</p>
					{/if}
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
						<p class="text-xs text-slate-500">最多 100 个字符，用于主页展示</p>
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

					<div class="space-y-1.5">
						<label for="setting-stun-urls-0" class="block text-sm font-medium text-slate-800 dark:text-slate-200">STUN 服务器</label>
						<ul class="space-y-2">
							{#each stunRows as row, index (row.id)}
								<li
									ondragover={(event) => dragOverStunRow(event, index)}
									ondrop={(event) => dropStunRow(event, index)}
									class="flex items-center gap-2 rounded-lg border border-slate-200 bg-slate-50 p-1.5 transition {dragOverIndex ===
									index && dragIndex !== index
										? 'border-brand-400 ring-2 ring-brand-400/30'
										: 'dark:border-slate-800'} dark:bg-slate-950/40"
								>
									<span
										role="button"
										tabindex="-1"
										draggable={!saving}
										ondragstart={(event) => startStunDrag(event, index)}
										ondragend={resetStunDrag}
										aria-label={`拖动排序 STUN 服务器 ${index + 1}`}
										title="拖动排序"
										class="inline-flex h-8 w-6 shrink-0 cursor-grab items-center justify-center text-slate-400 active:cursor-grabbing"
									>
										⋮⋮
									</span>
									<Input
										id={`setting-stun-urls-${index}`}
										bind:value={row.value}
										placeholder="stun:stun.remoon.net:80"
										disabled={saving}
										invalid={Boolean(stunError)}
										class="flex-1 font-mono text-xs"
									/>
									{#if index === 0}
										<button
											type="button"
											aria-label="添加 STUN 服务器"
											title="添加 STUN 服务器"
											disabled={saving}
											onclick={addStunRow}
											class="inline-flex h-8 w-8 shrink-0 items-center justify-center rounded-md border border-slate-300 text-base font-medium text-slate-600 transition hover:border-brand-400 hover:text-brand-600 focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-brand-400 disabled:cursor-not-allowed disabled:opacity-50 dark:border-slate-700 dark:text-slate-300"
										>
											+
										</button>
									{:else}
										<button
											type="button"
											aria-label={`删除 STUN 服务器 ${index + 1}`}
											title="删除"
											disabled={saving}
											onclick={() => removeStunRow(index)}
											class="inline-flex h-8 w-8 shrink-0 items-center justify-center rounded-md border border-slate-300 text-rose-600 transition hover:border-rose-400 hover:bg-rose-500/10 focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-rose-400 disabled:cursor-not-allowed disabled:opacity-50 dark:border-slate-700 dark:text-rose-400"
										>
											<svg
												viewBox="0 0 24 24"
												fill="none"
												stroke="currentColor"
												stroke-width="1.8"
												stroke-linecap="round"
												stroke-linejoin="round"
												class="h-4 w-4"
												aria-hidden="true"
											>
												<path d="M4 7h16M9 7V4h6v3M6 7l1 13h10l1-13M10 11v6M14 11v6" />
											</svg>
										</button>
									{/if}
								</li>
							{/each}
						</ul>
						<p class="text-xs text-slate-500">一行一个 STUN 地址，左侧拖动可调整顺序；留空表示不使用 STUN（仅 host candidates）</p>
						<FieldError message={stunError} />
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
							<dd class="break-all font-mono text-brand-700 dark:text-brand-300">{hostURL('we.localhost')}</dd>
						</div>
						<div class="space-y-1">
							<dt class="text-slate-500">well-known 服务发现</dt>
							<dd class="break-all font-mono text-brand-700 dark:text-brand-300">
								{hostURL('we.localhost', '/.well-known/we-local.json')}
							</dd>
						</div>
					</dl>
				</Card>
			</div>
		</div>
	{/if}
</div>
