import { errorMessage, getSiteSettings } from '#lib/api.js';

export async function load({ fetch, depends }) {
	depends('app:settings');
	try {
		return { settings: await getSiteSettings(fetch), loadError: null };
	} catch (error) {
		return { settings: null, loadError: errorMessage(error) };
	}
}
