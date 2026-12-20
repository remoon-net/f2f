import { HOME_SERVICE_NAME } from '#lib/types.js';

export const prerender = false;

export async function load({ params, parent, depends }) {
	depends('app:services');
	const parentData = await parent();
	const name = params.name ?? '';
	if (parentData.servicesError) {
		return { service: null, loadError: parentData.servicesError };
	}
	const service = parentData.services.find((item) => item.name === name) ?? null;
	return {
		service,
		loadError: service ? null : `服务 ${name === HOME_SERVICE_NAME ? '@' : name} 不存在`
	};
}
