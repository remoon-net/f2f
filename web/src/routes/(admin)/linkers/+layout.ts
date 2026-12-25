import { errorMessage, getSiteSettings, listLinkers } from '#lib/api.js';

export async function load({ fetch, depends }) {
	depends('app:linkers');
	const [linkersResult, settingsResult] = await Promise.allSettled([
		listLinkers(fetch),
		getSiteSettings(fetch)
	]);
	return {
		linkers: linkersResult.status === 'fulfilled' ? linkersResult.value : [],
		linkersError: linkersResult.status === 'rejected' ? errorMessage(linkersResult.reason) : null,
		settings: settingsResult.status === 'fulfilled' ? settingsResult.value : null,
		settingsError: settingsResult.status === 'rejected' ? errorMessage(settingsResult.reason) : null
	};
}
