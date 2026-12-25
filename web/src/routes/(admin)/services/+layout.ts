import { errorMessage, listServices } from '#lib/api.js';

export async function load({ fetch, depends }) {
	depends('app:services');
	try {
		return { services: await listServices(fetch), servicesError: null };
	} catch (error) {
		return { services: [], servicesError: errorMessage(error) };
	}
}
