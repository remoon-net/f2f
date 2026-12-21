import type { DirectPolicy } from './types';

export const DIRECT_POLICY_OPTIONS: { value: DirectPolicy; label: string }[] = [
	{ value: 'auto', label: 'auto（优先直连，失败回退中继）' },
	{ value: 'relay_only', label: '仅 WS 中继' },
	{ value: 'direct_only', label: '仅 WebRTC 直连' }
];

export function normalizeDirectPolicy(policy: string | null | undefined): DirectPolicy {
	if (policy === 'relay_only' || policy === 'direct_only') {
		return policy;
	}
	return 'auto';
}

export function directPolicyLabel(policy: string | null | undefined): string {
	const normalized = normalizeDirectPolicy(policy);
	if (normalized === 'relay_only') {
		return '仅 WS 中继';
	}
	if (normalized === 'direct_only') {
		return '仅 WebRTC 直连';
	}
	return 'auto';
}
