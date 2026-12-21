import { errorMessage, getFriendStatuses, listFriends } from '#lib/api.js';
import type { FriendRecord, FriendStatusItem } from '#lib/types.js';

export async function load({ fetch, depends }) {
	depends('app:friends');
	let friends: FriendRecord[] = [];
	let friendsError: string | null = null;
	try {
		friends = await listFriends(fetch);
	} catch (error) {
		friendsError = errorMessage(error);
	}
	let friendStatuses: FriendStatusItem[] = [];
	try {
		friendStatuses = (await getFriendStatuses(fetch)).items;
	} catch {
		// 状态刷新失败时保留默认未连接展示
	}
	return { friends, friendsError, friendStatuses };
}
