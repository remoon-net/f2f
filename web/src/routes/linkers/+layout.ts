import { errorMessage, listLinkers } from '#lib/api.js';

export async function load({ fetch, depends }) {
	depends('app:linkers');
	try {
		return { linkers: await listLinkers(fetch), linkersError: null };
	} catch (error) {
		return { linkers: [], linkersError: errorMessage(error) };
	}
}
