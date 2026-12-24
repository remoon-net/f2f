<script lang="ts">
	import { untrack } from 'svelte';
	import jsQR from 'jsqr';
	import { t } from '#lib/i18n.svelte.js';
	import Button from './Button.svelte';

	let {
		open = $bindable(false),
		onscanned,
		onclose
	}: {
		open?: boolean;
		onscanned: (link: string) => void;
		onclose?: () => void;
	} = $props();

	const MAX_CAMERA_EDGE = 1024;
	const MAX_IMAGE_EDGE = 1200;

	let dialog = $state<HTMLDialogElement | null>(null);
	let video = $state<HTMLVideoElement | null>(null);
	let canvas = $state<HTMLCanvasElement | null>(null);
	let fileInput = $state<HTMLInputElement | null>(null);

	let stream: MediaStream | null = null;
	let rafId = 0;
	let session = 0;
	let scanned = false;

	let scanning = $state(false);
	let cameraError = $state<string | null>(null);
	let scanHint = $state<string | null>(null);
	let imageError = $state<string | null>(null);

	$effect(() => {
		const el = dialog;
		if (!el) {
			return;
		}
		if (open && !el.open) {
			el.showModal();
		} else if (!open && el.open) {
			el.close();
		}
	});

	$effect(() => {
		if (open) {
			untrack(() => {
				void startCamera();
			});
		} else {
			untrack(() => {
				stopCamera();
				cameraError = null;
				scanHint = null;
				imageError = null;
			});
		}
		return () => {
			session += 1;
			untrack(() => stopCamera());
		};
	});

	function stopCamera() {
		if (rafId) {
			cancelAnimationFrame(rafId);
			rafId = 0;
		}
		if (video) {
			video.pause();
			video.srcObject = null;
		}
		if (stream) {
			for (const track of stream.getTracks()) {
				track.stop();
			}
			stream = null;
		}
		scanning = false;
	}

	function cameraErrorMessage(error: unknown): string {
		const name = error instanceof DOMException ? error.name : '';
		if (name === 'NotAllowedError' || name === 'SecurityError') {
			return t('qrScanner.errPermission');
		}
		if (name === 'NotFoundError' || name === 'OverconstrainedError') {
			return t('qrScanner.errNotFound');
		}
		return t('qrScanner.errOpenFailed');
	}

	async function startCamera() {
		const token = ++session;
		stopCamera();
		cameraError = null;
		scanHint = null;
		imageError = null;
		scanned = false;
		if (!navigator.mediaDevices?.getUserMedia) {
			cameraError = t('qrScanner.errUnsupported');
			return;
		}
		try {
			const media = await navigator.mediaDevices.getUserMedia({
				audio: false,
				video: {
					facingMode: { ideal: 'environment' },
					width: { ideal: 1280 },
					height: { ideal: 720 }
				}
			});
			if (token !== session) {
				for (const track of media.getTracks()) {
					track.stop();
				}
				return;
			}
			stream = media;
			const el = video;
			if (!el) {
				stopCamera();
				return;
			}
			el.muted = true;
			el.srcObject = media;
			await el.play();
			if (token !== session) {
				return;
			}
			scanning = true;
			rafId = requestAnimationFrame(scanFrame);
		} catch (error) {
			if (token !== session) {
				return;
			}
			stopCamera();
			cameraError = cameraErrorMessage(error);
		}
	}

	function scanFrame() {
		rafId = 0;
		const el = video;
		const target = canvas;
		if (!el || !target || !stream) {
			return;
		}
		if (el.readyState < el.HAVE_ENOUGH_DATA || !el.videoWidth || !el.videoHeight) {
			rafId = requestAnimationFrame(scanFrame);
			return;
		}
		const scale = Math.min(1, MAX_CAMERA_EDGE / Math.max(el.videoWidth, el.videoHeight));
		const width = Math.max(1, Math.round(el.videoWidth * scale));
		const height = Math.max(1, Math.round(el.videoHeight * scale));
		target.width = width;
		target.height = height;
		const ctx = target.getContext('2d', { willReadFrequently: true });
		if (!ctx) {
			stopCamera();
			cameraError = t('qrScanner.errCanvas');
			return;
		}
		ctx.drawImage(el, 0, 0, width, height);
		const image = ctx.getImageData(0, 0, width, height);
		const code = jsQR(image.data, image.width, image.height);
		if (code?.data) {
			if (acceptDecoded(code.data, 'camera')) {
				return;
			}
		}
		rafId = requestAnimationFrame(scanFrame);
	}

	function acceptDecoded(raw: string, source: 'camera' | 'image'): boolean {
		const link = raw.trim();
		if (!link.startsWith('we-local://pair')) {
			const message = t('qrScanner.errNotPairLink');
			if (source === 'camera') {
				scanHint = message;
			} else {
				imageError = message;
			}
			return false;
		}
		if (scanned) {
			return true;
		}
		scanned = true;
		stopCamera();
		onscanned(link);
		close();
		return true;
	}

	async function handleFileChange(event: Event) {
		const input = event.currentTarget as HTMLInputElement;
		const file = input.files?.[0];
		input.value = '';
		if (!file) {
			return;
		}
		imageError = null;
		try {
			const bitmap = await createImageBitmap(file);
			const scale = Math.min(1, MAX_IMAGE_EDGE / Math.max(bitmap.width, bitmap.height));
			const width = Math.max(1, Math.round(bitmap.width * scale));
			const height = Math.max(1, Math.round(bitmap.height * scale));
			const target = canvas;
			if (!target) {
				bitmap.close();
				return;
			}
			target.width = width;
			target.height = height;
			const ctx = target.getContext('2d', { willReadFrequently: true });
			if (!ctx) {
				bitmap.close();
				imageError = t('qrScanner.errImageCanvas');
				return;
			}
			ctx.drawImage(bitmap, 0, 0, width, height);
			bitmap.close();
			const image = ctx.getImageData(0, 0, width, height);
			const code = jsQR(image.data, image.width, image.height);
			if (!code?.data) {
				imageError = t('qrScanner.errNoQR');
				return;
			}
			acceptDecoded(code.data, 'image');
		} catch {
			imageError = t('qrScanner.errImageRead');
		}
	}

	function close() {
		stopCamera();
		open = false;
		onclose?.();
	}
</script>

<dialog
	bind:this={dialog}
	onclose={() => {
		stopCamera();
		open = false;
		onclose?.();
	}}
	oncancel={(event) => {
		event.preventDefault();
		close();
	}}
	class="m-auto max-h-[calc(100dvh-1.5rem)] w-[min(30rem,calc(100vw-1.5rem))] overflow-hidden rounded-xl border border-slate-200 bg-white p-0 text-slate-900 shadow-2xl backdrop:bg-slate-900/40 dark:border-slate-700 dark:bg-slate-900 dark:text-slate-100 dark:backdrop:bg-slate-950/70"
>
	<div class="flex max-h-[calc(100dvh-1.5rem)] flex-col">
		<div class="min-h-0 flex-1 space-y-3 overflow-y-auto overscroll-contain p-4 sm:p-5">
			<div class="space-y-1.5">
				<h2 class="text-base font-semibold text-slate-900 dark:text-slate-100">{t('qrScanner.title')}</h2>
				<p class="text-sm text-slate-600 dark:text-slate-400">
					{t('qrScanner.description')}
				</p>
			</div>

			<div
				class="relative flex aspect-video max-h-[45dvh] w-full items-center justify-center overflow-hidden rounded-lg border border-slate-200 bg-slate-900 text-center text-xs text-slate-300 dark:border-slate-700"
			>
				<video bind:this={video} class="h-full w-full object-cover" muted playsinline></video>
				{#if cameraError}
					<p class="absolute inset-0 flex items-center justify-center bg-slate-900/95 px-6">
						{cameraError}
					</p>
				{:else if scanning}
					<span
						class="pointer-events-none absolute inset-0 flex items-end justify-center bg-gradient-to-t from-slate-950/70 to-transparent pb-3"
					>
						{t('qrScanner.scanning')}
					</span>
				{/if}
			</div>

			{#if scanHint}
				<p class="text-sm text-amber-600 dark:text-amber-300" role="status">{scanHint}</p>
			{/if}
			{#if imageError}
				<p class="text-sm text-rose-600 dark:text-rose-300" role="alert">{imageError}</p>
			{/if}
		</div>

		<canvas bind:this={canvas} class="hidden" aria-hidden="true"></canvas>
		<input
			bind:this={fileInput}
			type="file"
			accept="image/*"
			class="hidden"
			onchange={handleFileChange}
		/>

		<div
			class="flex flex-wrap justify-end gap-2 border-t border-slate-200 px-4 pt-3 pb-[max(0.75rem,env(safe-area-inset-bottom))] dark:border-slate-700 sm:px-5 sm:pb-4"
		>
			<Button onclick={() => fileInput?.click()}>{t('qrScanner.chooseImage')}</Button>
			<Button variant="ghost" onclick={close}>{t('common.close')}</Button>
		</div>
	</div>
</dialog>
