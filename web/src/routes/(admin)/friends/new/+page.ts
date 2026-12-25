import { errorMessage, listProfiles } from '#lib/api.js';

export async function load({ fetch, depends }) {
	depends('app:profiles');
	try {
		return { profiles: await listProfiles(fetch), profilesError: null };
	} catch (error) {
		return { profiles: [], profilesError: errorMessage(error) };
	}
}
