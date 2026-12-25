import { browser } from '$app/env';
import { redirect } from '@sveltejs/kit';
import { hasAdminToken } from '#lib/auth.js';

export function load({ url }) {
	if (browser && !hasAdminToken()) {
		const target = `${url.pathname}${url.search}`;
		const redirectParam = target === '/' ? '' : `?redirect=${encodeURIComponent(target)}`;
		throw redirect(307, `/login/${redirectParam}`);
	}
	return {};
}
