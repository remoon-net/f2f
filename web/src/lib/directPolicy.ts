import { t } from './i18n.svelte.js';
import type { DirectPolicy } from './types';

export function directPolicyOptions(): { value: DirectPolicy; label: string }[] {
	return [
		{ value: 'auto', label: t('directPolicy.option.auto') },
		{ value: 'relay_only', label: t('directPolicy.option.relay') },
		{ value: 'direct_only', label: t('directPolicy.option.direct') }
	];
}

export function normalizeDirectPolicy(policy: string | null | undefined): DirectPolicy {
	if (policy === 'relay_only' || policy === 'direct_only') {
		return policy;
	}
	return 'auto';
}

export function directPolicyLabel(policy: string | null | undefined): string {
	const normalized = normalizeDirectPolicy(policy);
	if (normalized === 'relay_only') {
		return t('directPolicy.label.relay');
	}
	if (normalized === 'direct_only') {
		return t('directPolicy.label.direct');
	}
	return t('directPolicy.label.auto');
}
