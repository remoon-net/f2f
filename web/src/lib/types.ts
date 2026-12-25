export interface Profile {
	title: string;
	bio: string;
	avatar: string;
}

export interface ListResponse<T> {
	page: number;
	perPage: number;
	totalItems: number;
	totalPages: number;
	items: T[];
}

export interface SettingRecord {
	id: string;
	key: string;
	value: unknown;
	created?: string;
	updated?: string;
}

export interface SiteSettings {
	name: string;
	profile: Profile;
	stunUrls: string[];
	localListen: boolean;
	rows: Record<string, SettingRecord>;
}

export type DirectPolicy = 'auto' | 'relay_only' | 'direct_only';

export interface PolicyProfileRecord {
	id: string;
	name: string;
	direct_policy: DirectPolicy;
	allowed_services: string[];
	is_default: boolean;
	created?: string;
	updated?: string;
}

export interface PolicyProfileInput {
	name: string;
	direct_policy?: DirectPolicy;
	allowed_services?: string[];
}

export type PolicyProfilePatch = Partial<PolicyProfileInput>;

export interface FriendRecord {
	id: string;
	alias: string;
	display_name: string;
	identity_public: string;
	peer_public: string;
	pairing_code: string;
	has_psk: boolean;
	profile?: string;
	whip_urls: string[] | null;
	on_demand: boolean;
	enabled: boolean;
	do_action?: string;
	invite_link?: string;
	invite_code?: string;
	invite_expires_at?: string;
	created?: string;
	updated?: string;
}

export interface FriendInput {
	alias: string;
	display_name?: string;
	peer_public: string;
	identity_private?: string;
	identity_public?: string;
	psk?: string;
	pairing_code?: string;
	profile?: string;
	whip_urls?: string[];
	on_demand?: boolean;
	enabled?: boolean;
}

export interface IdentityKeyPair {
	identity_private: string;
	identity_public: string;
}

export type FriendPatch = Partial<FriendInput> & {
	do_action?: 'reconnect' | 'disconnect';
};

export type FriendConnectionState = 'disconnected' | 'connecting' | 'relay' | 'direct';

export interface FriendStatusItem {
	id: string;
	alias: string;
	state: FriendConnectionState;
	connected: boolean;
	transport: '' | 'relay' | 'direct';
	inbound: boolean;
	outbound: boolean;
	session_id?: string;
}

export interface FriendStatusesResponse {
	items: FriendStatusItem[];
}

export interface FriendServiceInfo {
	name: string;
	title: string;
	description: string;
}

export interface FriendServicesResponse {
	port: number;
	services: FriendServiceInfo[];
}

export interface ServiceRecord {
	id: string;
	name: string;
	title: string;
	description: string;
	upstream: string;
	caddyfile: string;
	enabled: boolean;
	do_action?: string;
	created?: string;
	updated?: string;
}

export interface ServiceInput {
	name: string;
	title?: string;
	description?: string;
	upstream?: string;
	caddyfile?: string;
	enabled?: boolean;
}

export type ServicePatch = Partial<Omit<ServiceInput, 'name'>> & {
	do_action?: 'reload';
};

export const HOME_SERVICE_NAME = '@';

export interface LinkerRecord {
	id: string;
	name: string;
	disabled: boolean;
	status: string;
	linker: string;
	whip: string;
	do_action?: string;
	created?: string;
	updated?: string;
}

export interface LinkerInput {
	name?: string;
	linker: string;
	whip?: string;
	disabled?: boolean;
}

export type LinkerPatch = Partial<LinkerInput> & {
	do_action?: 'reconnect' | 'disconnect';
};

export interface PairInviteResponse {
	invite_id: string;
	link: string;
	code: string;
	expires_at: string;
	alias: string;
	display_name: string;
	profile: string;
}

export interface PairInviteInput {
	alias: string;
	display_name?: string;
	profile?: string;
}

export interface PairFriendInfo {
	id: string;
	alias: string;
	display_name: string;
	identity_public: string;
	peer_public: string;
	has_psk: boolean;
	whip_urls: string[];
	enabled: boolean;
}

export interface PairJoinInput {
	link: string;
	code: string;
	alias: string;
	display_name?: string;
	profile?: string;
	whip_urls?: string[];
	peer_whip_urls?: string[];
	on_demand?: boolean;
	enabled?: boolean;
}

export interface PairJoinResponse {
	friend: PairFriendInfo;
}
