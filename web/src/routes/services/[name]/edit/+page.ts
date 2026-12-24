import { HOME_SERVICE_NAME } from '#lib/types.js';

export const prerender = false;

export async function load({ params, parent, depends }) {
	depends('app:services');
	const parentData = await parent();
	const name = params.name ?? '';
	if (parentData.servicesError) {
		return { name, service: null, loadError: parentData.servicesError };
	}
	const service = parentData.services.find((item) => item.name === name) ?? null;
	return { name, service, loadError: null };
}
