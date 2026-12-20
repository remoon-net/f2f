import { errorMessage, listFriends } from '#lib/api.js';

export async function load({ fetch, depends }) {
	depends('app:friends');
	try {
		return { friends: await listFriends(fetch), friendsError: null };
	} catch (error) {
		return { friends: [], friendsError: errorMessage(error) };
	}
}
