<script lang="ts">
	import { goto } from '$app/navigation';
	import { page } from '$app/state';
	import { ApiError, errorMessage, loginAdmin } from '#lib/api.js';
	import { t } from '#lib/i18n.svelte.js';
	import Button from '#lib/components/Button.svelte';
	import Card from '#lib/components/Card.svelte';
	import Input from '#lib/components/Input.svelte';

	let identity = $state('admin@we-net.localhost');
	let password = $state('');
	let submitting = $state(false);
	let error = $state<string | null>(null);
	let fieldInvalid = $state(false);

	function redirectTarget(): string {
		const target = page.url.searchParams.get('redirect') ?? '';
		return target.startsWith('/') && !target.startsWith('//') ? target : '/';
	}

	async function submit(event: SubmitEvent) {
		event.preventDefault();
		if (submitting) {
			return;
		}
		const trimmedIdentity = identity.trim();
		if (!trimmedIdentity || !password) {
			error = t('login.required');
			fieldInvalid = true;
			return;
		}
		submitting = true;
		error = null;
		fieldInvalid = false;
		try {
			await loginAdmin(trimmedIdentity, password);
			await goto(redirectTarget(), { replace: true });
		} catch (err) {
			if (err instanceof ApiError && err.status === 400) {
				error = t('login.invalidCredentials');
				fieldInvalid = true;
			} else {
				error = errorMessage(err);
			}
		} finally {
			submitting = false;
		}
	}
</script>

<svelte:head>
	<title>{t('login.pageTitle')}</title>
</svelte:head>

<Card title={t('login.title')} description={t('login.description')}>
	<form class="space-y-5" onsubmit={submit} novalidate>
		{#if error}
			<p
				class="rounded-lg border border-rose-300 bg-rose-50 px-3 py-2 text-sm text-rose-700 dark:border-rose-500/40 dark:bg-rose-500/10 dark:text-rose-200"
				role="alert"
			>
				{error}
			</p>
		{/if}

		<div class="space-y-1.5">
			<label for="login-identity" class="block text-sm font-medium text-slate-800 dark:text-slate-200">
				{t('login.identity')}
			</label>
			<Input
				id="login-identity"
				type="email"
				name="email"
				bind:value={identity}
				placeholder={t('login.identityPlaceholder')}
				disabled={submitting}
				required
				invalid={fieldInvalid}
			/>
		</div>

		<div class="space-y-1.5">
			<label for="login-password" class="block text-sm font-medium text-slate-800 dark:text-slate-200">
				{t('login.password')}
			</label>
			<Input
				id="login-password"
				type="password"
				name="password"
				bind:value={password}
				placeholder={t('login.passwordPlaceholder')}
				disabled={submitting}
				required
				invalid={fieldInvalid}
			/>
		</div>

		<Button variant="primary" type="submit" loading={submitting} class="w-full">
			{submitting ? t('login.submitting') : t('login.submit')}
		</Button>
	</form>
</Card>
