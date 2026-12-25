import { browser } from '$app/env';
import { redirect } from '@sveltejs/kit';
import { getAppVersion } from '#lib/api.js';
import { ensureAdminAuthRecord, hasAdminToken } from '#lib/auth.js';

function redirectToLogin(url: URL): never {
	const target = `${url.pathname}${url.search}`;
	const redirectParam = target === '/' ? '' : `?redirect=${encodeURIComponent(target)}`;
	throw redirect(307, `/login/${redirectParam}`);
}

export async function load({ url, fetch }) {
	if (!browser) {
		return { version: '' };
	}
	if (!hasAdminToken()) {
		redirectToLogin(url);
	}
	if (!(await ensureAdminAuthRecord(fetch))) {
		redirectToLogin(url);
	}
	const version = await getAppVersion(fetch).catch(() => '');
	return { version };
}
