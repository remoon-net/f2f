import { errorMessage, listFriends, listProfiles } from '#lib/api.js';
import type { FriendRecord, PolicyProfileRecord } from '#lib/types.js';

export async function load({ fetch, depends }) {
	depends('app:friends');
	depends('app:profiles');
	let friends: FriendRecord[] = [];
	let friendsError: string | null = null;
	try {
		friends = await listFriends(fetch);
	} catch (error) {
		friendsError = errorMessage(error);
	}
	let profiles: PolicyProfileRecord[] = [];
	let profilesError: string | null = null;
	try {
		profiles = await listProfiles(fetch);
	} catch (error) {
		profilesError = errorMessage(error);
	}
	return { friends, friendsError, profiles, profilesError };
}
