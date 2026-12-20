import { errorMessage, getFriendServices } from '#lib/api.js';

export const prerender = false;

export async function load({ fetch, params, parent, depends }) {
	depends('app:friends');
	depends('app:friend-services');
	const alias = params.alias ?? '';
	const parentData = await parent();
	if (parentData.friendsError) {
		return {
			alias,
			friend: null,
			loadError: parentData.friendsError,
			services: null,
			servicesError: null,
			port: 0
		};
	}
	const friend = parentData.friends.find((item) => item.alias === alias) ?? null;
	if (!friend) {
		return {
			alias,
			friend: null,
			loadError: `好友 ${alias} 不存在`,
			services: null,
			servicesError: null,
			port: 0
		};
	}
	try {
		const result = await getFriendServices(friend.id, fetch);
		return {
			alias,
			friend,
			loadError: null,
			services: result.services,
			servicesError: null,
			port: result.port
		};
	} catch (error) {
		return {
			alias,
			friend,
			loadError: null,
			services: null,
			servicesError: errorMessage(error),
			port: 0
		};
	}
}
