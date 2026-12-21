import { errorMessage, listFriends } from '#lib/api.js';
import type { FriendRecord } from '#lib/types.js';

export async function load({ fetch, depends }) {
	depends('app:friends');
	let friends: FriendRecord[] = [];
	let friendsError: string | null = null;
	try {
		friends = await listFriends(fetch);
	} catch (error) {
		friendsError = errorMessage(error);
	}
	return { friends, friendsError };
}
