<script lang="ts">
	import { goto } from '$app/navigation';
	import { ApiError, createFriend, errorMessage } from '#lib/api.js';
	import { directPolicyLabel } from '#lib/directPolicy.js';
	import { t } from '#lib/i18n.svelte.js';
	import { notifications } from '#lib/notifications.svelte.js';
	import Button from '#lib/components/Button.svelte';
	import ButtonLink from '#lib/components/ButtonLink.svelte';
	import Card from '#lib/components/Card.svelte';
	import FieldError from '#lib/components/FieldError.svelte';
	import Input from '#lib/components/Input.svelte';
	import Select from '#lib/components/Select.svelte';
	import Switch from '#lib/components/Switch.svelte';
	import Textarea from '#lib/components/Textarea.svelte';
	import type { PageProps } from './$types';

	let { data }: PageProps = $props();

	let submitting = $state(false);
	let formError = $state<string | null>(null);
	let fieldErrors = $state<Record<string, string>>({});
	let form = $state({
		alias: '',
		display_name: '',
		peer_public: '',
		psk: '',
		pairing_code: '',
		whip_urls: '',
		on_demand: true,
		profile: '',
		enabled: true
	});

	const defaultProfile = $derived(data.profiles.find((profile) => profile.is_default) ?? null);

	const profileOptions = $derived([
		{
			value: '',
			label: defaultProfile
				? t('friendManage.defaultProfile', {
						name: defaultProfile.name,
						policy: directPolicyLabel(defaultProfile.direct_policy)
					})
				: t('friendManage.default')
		},
		...data.profiles
			.filter((profile) => !profile.is_default)
			.map((profile) => ({
				value: profile.id,
				label: t('friendManage.profileOption', {
					name: profile.name,
					policy: directPolicyLabel(profile.direct_policy)
				})
			}))
	]);

	function parseWhipUrls(raw: string): string[] {
		return raw
			.split(/\r?\n/)
			.map((line) => line.trim())
			.filter(Boolean);
	}

	async function submit(event: SubmitEvent) {
		event.preventDefault();
		if (submitting) {
			return;
		}
		submitting = true;
		fieldErrors = {};
		formError = null;
		try {
			const created = await createFriend({
				alias: form.alias.trim(),
				display_name: form.display_name.trim(),
				peer_public: form.peer_public.trim(),
				psk: form.psk.trim() || undefined,
				pairing_code: form.pairing_code.trim() || undefined,
				whip_urls: parseWhipUrls(form.whip_urls),
				on_demand: form.on_demand,
				profile: form.profile || undefined,
				enabled: form.enabled
			});
			notifications.success(t('friendNew.addedToast', { alias: created.alias }));
			await goto('/');
		} catch (error) {
			if (error instanceof ApiError) {
				fieldErrors = error.fieldErrors();
				formError = error.message;
			} else {
				formError = errorMessage(error);
			}
		} finally {
			submitting = false;
		}
	}
</script>

<svelte:head>
	<title>{t('friendNew.pageTitle')}</title>
</svelte:head>

<div class="space-y-6">
	<header class="flex flex-wrap items-start justify-between gap-4">
		<div class="space-y-2">
			<p class="text-xs font-medium uppercase tracking-widest text-brand-600 dark:text-brand-400">we-local</p>
			<h1 class="text-2xl font-semibold tracking-tight sm:text-3xl">{t('friendNew.title')}</h1>
			<p class="text-sm text-slate-600 dark:text-slate-400">
				{t('friendNew.description')}
			</p>
		</div>
		<ButtonLink href="/">{t('friendNew.back')}</ButtonLink>
	</header>

	<Card
		title={t('friendNew.cardTitle')}
		description={t('friendNew.cardDescription')}
	>
		<form class="space-y-5" onsubmit={submit}>
			{#if formError && Object.keys(fieldErrors).length === 0}
				<p
					class="rounded-lg border border-rose-300 bg-rose-50 px-3 py-2 text-sm text-rose-700 dark:border-rose-500/40 dark:bg-rose-500/10 dark:text-rose-200"
					role="alert"
				>
					{formError}
				</p>
			{/if}

			<div class="grid gap-5 sm:grid-cols-2">
				<div class="space-y-1.5">
					<label
						for="friend-alias"
						class="block text-sm font-medium text-slate-800 dark:text-slate-200"
					>
						{t('friendNew.alias')} <span class="text-rose-600 dark:text-rose-400">*</span>
					</label>
					<Input
						id="friend-alias"
						bind:value={form.alias}
						placeholder="alice"
						disabled={submitting}
						invalid={Boolean(fieldErrors.alias)}
						maxlength={32}
					/>
					<p class="text-xs text-slate-500">
						{t('friendNew.aliasHint')}
					</p>
					<FieldError message={fieldErrors.alias} />
				</div>

				<div class="space-y-1.5">
					<label
						for="friend-display-name"
						class="block text-sm font-medium text-slate-800 dark:text-slate-200"
					>
						{t('friendNew.displayName')}
					</label>
					<Input
						id="friend-display-name"
						bind:value={form.display_name}
						placeholder="Alice"
						disabled={submitting}
						invalid={Boolean(fieldErrors.display_name)}
						maxlength={100}
					/>
					<FieldError message={fieldErrors.display_name} />
				</div>
			</div>

			<div class="space-y-1.5">
				<label
					for="friend-peer-public"
					class="block text-sm font-medium text-slate-800 dark:text-slate-200"
				>
					{t('friendNew.peerPublic')} <span class="text-rose-600 dark:text-rose-400">*</span>
				</label>
				<Input
					id="friend-peer-public"
					bind:value={form.peer_public}
					placeholder={t('friendNew.peerPublicPlaceholder')}
					disabled={submitting}
					invalid={Boolean(fieldErrors.peer_public)}
					class="font-mono"
				/>
				<p class="text-xs text-slate-500">{t('friendNew.peerPublicHint')}</p>
				<FieldError message={fieldErrors.peer_public} />
			</div>

			<div class="grid gap-5 sm:grid-cols-2">
				<div class="space-y-1.5">
					<label
						for="friend-psk"
						class="block text-sm font-medium text-slate-800 dark:text-slate-200">PSK</label
					>
					<Input
						id="friend-psk"
						type="password"
						bind:value={form.psk}
						placeholder={t('friendNew.pskPlaceholder')}
						disabled={submitting}
						invalid={Boolean(fieldErrors.psk)}
						class="font-mono"
					/>
					<p class="text-xs text-slate-500">{t('friendNew.pskHint')}</p>
					<FieldError message={fieldErrors.psk} />
				</div>

				<div class="space-y-1.5">
					<label
						for="friend-pairing-code"
						class="block text-sm font-medium text-slate-800 dark:text-slate-200"
					>
						{t('friendNew.pairingCode')}
					</label>
					<Input
						id="friend-pairing-code"
						bind:value={form.pairing_code}
						placeholder={t('friendNew.pairingCodePlaceholder')}
						disabled={submitting}
						invalid={Boolean(fieldErrors.pairing_code)}
						maxlength={128}
					/>
					<p class="text-xs text-slate-500">{t('friendNew.pairingCodeHint')}</p>
					<FieldError message={fieldErrors.pairing_code} />
				</div>
			</div>

			<div class="space-y-1.5">
				<label
					for="friend-whip-urls"
					class="block text-sm font-medium text-slate-800 dark:text-slate-200"
				>
					Whip URLs
				</label>
				<Textarea
					id="friend-whip-urls"
					bind:value={form.whip_urls}
					placeholder={t('friendNew.whipPlaceholder')}
					disabled={submitting}
					invalid={Boolean(fieldErrors.whip_urls)}
					rows={3}
					class="font-mono"
				/>
				<p class="text-xs text-slate-500">{t('friendNew.whipHint')}</p>
				<FieldError message={fieldErrors.whip_urls} />
			</div>

			<div class="space-y-1.5">
				<label
					for="friend-profile"
					class="block text-sm font-medium text-slate-800 dark:text-slate-200"
				>
					{t('friendNew.profile')}
				</label>
				<Select
					id="friend-profile"
					bind:value={form.profile}
					options={profileOptions}
					disabled={submitting}
					invalid={Boolean(fieldErrors.profile)}
				/>
				<p class="text-xs text-slate-500">
					{t('friendNew.profileHintBefore')}<a
						href="/profiles/"
						class="text-brand-700 underline-offset-2 hover:underline dark:text-brand-300">{t('nav.profiles')}</a
					>{t('friendNew.profileHintAfter')}
				</p>
				{#if data.profilesError}
					<p class="text-xs text-rose-600 dark:text-rose-300">{data.profilesError}</p>
				{/if}
				<FieldError message={fieldErrors.profile} />
			</div>

			<div class="flex items-start justify-between gap-3 rounded-lg border border-slate-200 p-3 dark:border-slate-700">
				<div class="space-y-0.5">
					<p class="text-sm font-medium text-slate-800 dark:text-slate-200">{t('friendManage.onDemand')}</p>
					<p class="text-xs text-slate-500">{t('friendManage.onDemandHint')}</p>
				</div>
				<Switch bind:checked={form.on_demand} ariaLabel={t('friendManage.onDemand')} disabled={submitting} />
			</div>

			<div class="flex flex-wrap items-center justify-between gap-4">
				<Switch bind:checked={form.enabled} label={t('friendNew.enableNow')} disabled={submitting} />
				<div class="flex items-center gap-2">
					<ButtonLink variant="ghost" href="/">{t('common.cancel')}</ButtonLink>
					<Button variant="primary" type="submit" loading={submitting}>{t('friendNew.title')}</Button>
				</div>
			</div>
		</form>
	</Card>
</div>
