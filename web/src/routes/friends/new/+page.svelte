<script lang="ts">
	import { goto } from '$app/navigation';
	import { ApiError, createFriend, errorMessage } from '#lib/api.js';
	import { directPolicyLabel } from '#lib/directPolicy.js';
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
		ping_interval: '0',
		profile: '',
		enabled: true
	});

	const defaultProfile = $derived(data.profiles.find((profile) => profile.is_default) ?? null);

	const profileOptions = $derived([
		{
			value: '',
			label: defaultProfile
				? `默认（${defaultProfile.name} · ${directPolicyLabel(defaultProfile.direct_policy)}）`
				: '默认'
		},
		...data.profiles
			.filter((profile) => !profile.is_default)
			.map((profile) => ({
				value: profile.id,
				label: `${profile.name}（${directPolicyLabel(profile.direct_policy)}）`
			}))
	]);

	function parseWhipUrls(raw: string): string[] {
		return raw
			.split(/\r?\n/)
			.map((line) => line.trim())
			.filter(Boolean);
	}

	function parsePingInterval(raw: string): number {
		if (!/^\d+$/.test(raw.trim())) {
			return 0;
		}
		return Math.min(Number.parseInt(raw.trim(), 10), 120);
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
				ping_interval: parsePingInterval(form.ping_interval),
				profile: form.profile || undefined,
				enabled: form.enabled
			});
			notifications.success(`已添加好友 ${created.alias}`);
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
	<title>添加好友 · we-local</title>
</svelte:head>

<div class="space-y-6">
	<header class="flex flex-wrap items-start justify-between gap-4">
		<div class="space-y-2">
			<p class="text-xs font-medium uppercase tracking-widest text-brand-600 dark:text-brand-400">we-local</p>
			<h1 class="text-2xl font-semibold tracking-tight sm:text-3xl">添加好友</h1>
			<p class="text-sm text-slate-600 dark:text-slate-400">
				填写好友关系的公钥与认证信息，内部密钥由服务端自动生成。
			</p>
		</div>
		<ButtonLink href="/">返回好友列表</ButtonLink>
	</header>

	<Card
		title="好友信息"
		description="别名对应 <alias>.we.localhost，PSK 与配对码至少填写一个。"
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
						别名 <span class="text-rose-600 dark:text-rose-400">*</span>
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
						小写字母、数字或 -，长度 1-32，对应 &lt;alias&gt;.we.localhost
					</p>
					<FieldError message={fieldErrors.alias} />
				</div>

				<div class="space-y-1.5">
					<label
						for="friend-display-name"
						class="block text-sm font-medium text-slate-800 dark:text-slate-200"
					>
						显示名称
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
					对方公钥 <span class="text-rose-600 dark:text-rose-400">*</span>
				</label>
				<Input
					id="friend-peer-public"
					bind:value={form.peer_public}
					placeholder="64 位十六进制"
					disabled={submitting}
					invalid={Boolean(fieldErrors.peer_public)}
					class="font-mono"
				/>
				<p class="text-xs text-slate-500">好友在该关系中的 X25519 公钥（hex，32 字节）</p>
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
						placeholder="64 位十六进制，可选"
						disabled={submitting}
						invalid={Boolean(fieldErrors.psk)}
						class="font-mono"
					/>
					<p class="text-xs text-slate-500">与配对码至少填写一个</p>
					<FieldError message={fieldErrors.psk} />
				</div>

				<div class="space-y-1.5">
					<label
						for="friend-pairing-code"
						class="block text-sm font-medium text-slate-800 dark:text-slate-200"
					>
						配对码
					</label>
					<Input
						id="friend-pairing-code"
						bind:value={form.pairing_code}
						placeholder="如 6 位数字"
						disabled={submitting}
						invalid={Boolean(fieldErrors.pairing_code)}
						maxlength={128}
					/>
					<p class="text-xs text-slate-500">首次配对时使用，与 PSK 至少填写一个</p>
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
					placeholder="wss://linker.example.com/api/salt/whip/ep
每行一个地址"
					disabled={submitting}
					invalid={Boolean(fieldErrors.whip_urls)}
					rows={3}
					class="font-mono"
				/>
				<p class="text-xs text-slate-500">出站拨号地址，每行一个；留空表示只接受对方连接</p>
				<FieldError message={fieldErrors.whip_urls} />
			</div>

			<div class="space-y-1.5">
				<label
					for="friend-ping-interval"
					class="block text-sm font-medium text-slate-800 dark:text-slate-200"
				>
					定时 Ping（秒）
				</label>
				<Input
					id="friend-ping-interval"
					bind:value={form.ping_interval}
					placeholder="0-120（0 关闭）"
					disabled={submitting}
					invalid={Boolean(fieldErrors.ping_interval)}
					inputmode="numeric"
					maxlength={3}
				/>
				<p class="text-xs text-slate-500">0-120 秒，0 关闭；启用后按间隔主动保活，断开时会触发按需连接</p>
				<FieldError message={fieldErrors.ping_interval} />
			</div>

			<div class="space-y-1.5">
				<label
					for="friend-profile"
					class="block text-sm font-medium text-slate-800 dark:text-slate-200"
				>
					策略方案
				</label>
				<Select
					id="friend-profile"
					bind:value={form.profile}
					options={profileOptions}
					disabled={submitting}
					invalid={Boolean(fieldErrors.profile)}
				/>
				<p class="text-xs text-slate-500">
					选择好友的出站直连策略方案，可在 <a
						href="/profiles/"
						class="text-brand-700 underline-offset-2 hover:underline dark:text-brand-300">策略方案</a
					> 中管理
				</p>
				{#if data.profilesError}
					<p class="text-xs text-rose-600 dark:text-rose-300">{data.profilesError}</p>
				{/if}
				<FieldError message={fieldErrors.profile} />
			</div>

			<div class="flex flex-wrap items-center justify-between gap-4">
				<Switch bind:checked={form.enabled} label="创建后立即启用" disabled={submitting} />
				<div class="flex items-center gap-2">
					<ButtonLink variant="ghost" href="/">取消</ButtonLink>
					<Button variant="primary" type="submit" loading={submitting}>添加好友</Button>
				</div>
			</div>
		</form>
	</Card>
</div>
