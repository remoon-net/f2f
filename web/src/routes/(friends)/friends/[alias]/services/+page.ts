import { errorMessage, getFriendServices } from '#lib/api.js';

export const prerender = false;

function emptyServices() {
	return Promise.resolve({ services: null, port: 0, error: null });
}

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
			services: emptyServices()
		};
	}
	const friend = parentData.friends.find((item) => item.alias === alias) ?? null;
	if (!friend) {
		return {
			alias,
			friend: null,
			loadError: `好友 ${alias} 不存在`,
			services: emptyServices()
		};
	}
	const services = getFriendServices(friend.id, fetch).then(
		(result) => ({ services: result.services, port: result.port, error: null }),
		(error) => ({ services: null, port: 0, error: errorMessage(error) })
	);
	return {
		alias,
		friend,
		loadError: null,
		services
	};
}
