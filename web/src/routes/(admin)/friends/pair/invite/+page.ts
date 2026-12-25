import { errorMessage, listPairInvites, listProfiles } from '#lib/api.js';
import type { PairInviteResponse, PolicyProfileRecord } from '#lib/types.js';

export async function load({ fetch, depends }) {
	depends('app:profiles');
	let profiles: PolicyProfileRecord[] = [];
	let profilesError: string | null = null;
	try {
		profiles = await listProfiles(fetch);
	} catch (error) {
		profilesError = errorMessage(error);
	}
	let invites: PairInviteResponse[] = [];
	let invitesError: string | null = null;
	try {
		invites = await listPairInvites(fetch);
	} catch (error) {
		invitesError = errorMessage(error);
	}
	return { profiles, profilesError, invites, invitesError };
}
