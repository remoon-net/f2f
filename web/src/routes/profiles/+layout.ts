import { errorMessage, listProfiles, listServices } from '#lib/api.js';
import type { PolicyProfileRecord, ServiceRecord } from '#lib/types.js';

export async function load({ fetch, depends }) {
	depends('app:profiles');
	depends('app:services');
	let profiles: PolicyProfileRecord[] = [];
	let profilesError: string | null = null;
	try {
		profiles = await listProfiles(fetch);
	} catch (error) {
		profilesError = errorMessage(error);
	}
	let services: ServiceRecord[] = [];
	let servicesError: string | null = null;
	try {
		services = await listServices(fetch);
	} catch (error) {
		servicesError = errorMessage(error);
	}
	return { profiles, profilesError, services, servicesError };
}
