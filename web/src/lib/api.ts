import { clearAdminToken, getAdminToken, setAdminAuth } from './auth.js';
import { t } from './i18n.svelte.js';
import type {
	FriendInput,
	IdentityKeyPair,
	FriendPatch,
	FriendRecord,
	FriendServicesResponse,
	FriendStatusesResponse,
	LinkerInput,
	LinkerPatch,
	LinkerRecord,
	ListResponse,
	PairInviteInput,
	PairInviteResponse,
	PairJoinInput,
	PairJoinResponse,
	PolicyProfileInput,
	PolicyProfilePatch,
	PolicyProfileRecord,
	Profile,
	ServiceInput,
	ServicePatch,
	ServiceRecord,
	SettingRecord,
	SiteSettings
} from './types';

const FRIENDS_URL = '/api/collections/friends/records';
const SERVICES_URL = '/api/collections/services/records';
const LINKERS_URL = '/api/collections/linkers/records';
const PROFILES_URL = '/api/collections/profiles/records';
const SETTINGS_URL = '/api/collections/settings/records';
const PAIR_JOIN_URL = '/api/welocal/pair/join';
const KEYPAIR_URL = '/api/welocal/keypair';
const VERSION_URL = '/api/welocal/version';
const SUPERUSER_AUTH_URL = '/api/collections/_superusers/auth-with-password';

export class ApiError extends Error {
	readonly status: number;
	readonly data: Record<string, unknown>;

	constructor(status: number, message: string, data: Record<string, unknown> = {}) {
		super(message);
		this.name = 'ApiError';
		this.status = status;
		this.data = data;
	}

	fieldErrors(): Record<string, string> {
		const out: Record<string, string> = {};
		for (const [field, value] of Object.entries(this.data)) {
			const message = fieldErrorMessage(value);
			if (message) {
				out[field] = message;
			}
		}
		return out;
	}
}

function fieldErrorMessage(value: unknown): string {
	if (typeof value === 'string') {
		return value;
	}
	if (value && typeof value === 'object' && 'message' in value) {
		const message = (value as { message?: unknown }).message;
		if (typeof message === 'string') {
			return message;
		}
	}
	return '';
}

export function errorMessage(error: unknown): string {
	if (error instanceof Error && error.message) {
		return error.message;
	}
	return t('common.requestFailed');
}

interface AuthPasswordResponse {
	token: string;
	record?: unknown;
}

export async function loginAdmin(identity: string, password: string): Promise<void> {
	const result = await request<AuthPasswordResponse>('POST', SUPERUSER_AUTH_URL, {
		identity,
		password
	});
	setAdminAuth(result.token, result.record);
}

type FetchLike = typeof fetch;

let redirectingToLogin = false;

function handleUnauthorizedToken() {
	if (typeof window === 'undefined' || redirectingToLogin) {
		return;
	}
	if (window.location.pathname === '/login/') {
		return;
	}
	clearAdminToken();
	redirectingToLogin = true;
	const target = `${window.location.pathname}${window.location.search}`;
	const redirectParam = target === '/' ? '' : `?redirect=${encodeURIComponent(target)}`;
	window.location.replace(`/login/${redirectParam}`);
}

async function request<T>(
	method: string,
	path: string,
	body?: unknown,
	fetcher: FetchLike = fetch
): Promise<T> {
	const headers: Record<string, string> = { Accept: 'application/json' };
	const token = path === SUPERUSER_AUTH_URL ? '' : getAdminToken();
	if (token) {
		headers.Authorization = token;
	}
	if (body !== undefined) {
		headers['Content-Type'] = 'application/json';
	}
	let response: Response;
	try {
		response = await fetcher(path, {
			method,
			headers,
			body: body !== undefined ? JSON.stringify(body) : undefined,
			credentials: 'same-origin',
			cache: 'no-store'
		});
	} catch {
		throw new ApiError(0, t('common.connectFailed'));
	}

	if (!response.ok) {
		if (
			token &&
			path.startsWith('/api/collections/') &&
			(response.status === 401 || response.status === 403)
		) {
			handleUnauthorizedToken();
		}
		let message = t('common.requestStatusFailed', { status: response.status });
		let data: Record<string, unknown> = {};
		try {
			const payload = (await response.json()) as {
				message?: unknown;
				data?: Record<string, unknown>;
			};
			if (typeof payload.message === 'string' && payload.message) {
				message = payload.message;
			}
			if (payload.data && typeof payload.data === 'object') {
				data = payload.data;
			}
		} catch {
			// keep generic message when the error body is not JSON
		}
		throw new ApiError(response.status, message, data);
	}

	if (response.status === 204) {
		return undefined as T;
	}
	try {
		return (await response.json()) as T;
	} catch {
		throw new ApiError(response.status, t('common.invalidResponse'));
	}
}

export async function listFriends(fetcher?: FetchLike): Promise<FriendRecord[]> {
	const data = await request<ListResponse<FriendRecord>>(
		'GET',
		`${FRIENDS_URL}?perPage=200&sort=alias`,
		undefined,
		fetcher
	);
	return data.items;
}

export function createFriend(input: FriendInput): Promise<FriendRecord> {
	return request<FriendRecord>('POST', FRIENDS_URL, input);
}

export function generateIdentityKeyPair(): Promise<IdentityKeyPair> {
	return request<IdentityKeyPair>('POST', KEYPAIR_URL);
}

export function updateFriend(id: string, patch: FriendPatch): Promise<FriendRecord> {
	return request<FriendRecord>('PATCH', `${FRIENDS_URL}/${encodeURIComponent(id)}`, patch);
}

export function deleteFriend(id: string): Promise<void> {
	return request<void>('DELETE', `${FRIENDS_URL}/${encodeURIComponent(id)}`);
}

export function runFriendAction(
	id: string,
	action: 'reconnect' | 'disconnect'
): Promise<FriendRecord> {
	return updateFriend(id, { do_action: action });
}

export function getFriendStatuses(fetcher?: FetchLike): Promise<FriendStatusesResponse> {
	return request<FriendStatusesResponse>('GET', '/api/welocal/friends/status', undefined, fetcher);
}

export function getFriendServices(id: string, fetcher?: FetchLike): Promise<FriendServicesResponse> {
	return request<FriendServicesResponse>(
		'GET',
		`/api/welocal/friends/${encodeURIComponent(id)}/services`,
		undefined,
		fetcher
	);
}

function pairInviteFromFriend(record: FriendRecord): PairInviteResponse {
	return {
		invite_id: record.id,
		link: record.invite_link ?? '',
		code: record.invite_code ?? '',
		expires_at: record.invite_expires_at ?? '',
		alias: record.alias,
		display_name: record.display_name ?? '',
		profile: record.profile ?? ''
	};
}

export async function listPairInvites(fetcher?: FetchLike): Promise<PairInviteResponse[]> {
	const filter = encodeURIComponent('pairing_code != "" && peer_public = "" && has_psk = false');
	const data = await request<ListResponse<FriendRecord>>(
		'GET',
		`${FRIENDS_URL}?perPage=200&sort=alias&filter=${filter}`,
		undefined,
		fetcher
	);
	return data.items.map(pairInviteFromFriend);
}

export async function createPairInvite(input: PairInviteInput): Promise<PairInviteResponse> {
	const record = await request<FriendRecord>('POST', FRIENDS_URL, {
		...input,
		do_action: 'pair'
	});
	return pairInviteFromFriend(record);
}

export async function regeneratePairInviteCode(inviteID: string): Promise<PairInviteResponse> {
	const record = await request<FriendRecord>(
		'PATCH',
		`${FRIENDS_URL}/${encodeURIComponent(inviteID)}`,
		{ do_action: 'regenerate_code' }
	);
	return pairInviteFromFriend(record);
}

export function deletePairInvite(inviteID: string): Promise<void> {
	return request<void>('DELETE', `${FRIENDS_URL}/${encodeURIComponent(inviteID)}`);
}

export function joinPairInvite(input: PairJoinInput): Promise<PairJoinResponse> {
	return request<PairJoinResponse>('POST', PAIR_JOIN_URL, input);
}

export async function listServices(fetcher?: FetchLike): Promise<ServiceRecord[]> {
	const data = await request<ListResponse<ServiceRecord>>(
		'GET',
		`${SERVICES_URL}?perPage=200&sort=name`,
		undefined,
		fetcher
	);
	return data.items;
}

export function createService(input: ServiceInput): Promise<ServiceRecord> {
	return request<ServiceRecord>('POST', SERVICES_URL, input);
}

export function updateService(id: string, patch: ServicePatch): Promise<ServiceRecord> {
	return request<ServiceRecord>('PATCH', `${SERVICES_URL}/${encodeURIComponent(id)}`, patch);
}

export function deleteService(id: string): Promise<void> {
	return request<void>('DELETE', `${SERVICES_URL}/${encodeURIComponent(id)}`);
}

export function reloadService(id: string): Promise<ServiceRecord> {
	return updateService(id, { do_action: 'reload' });
}

export async function listLinkers(fetcher?: FetchLike): Promise<LinkerRecord[]> {
	const data = await request<ListResponse<LinkerRecord>>(
		'GET',
		`${LINKERS_URL}?perPage=200&sort=linker`,
		undefined,
		fetcher
	);
	return data.items;
}

export function createLinker(input: LinkerInput): Promise<LinkerRecord> {
	return request<LinkerRecord>('POST', LINKERS_URL, input);
}

export function updateLinker(id: string, patch: LinkerPatch): Promise<LinkerRecord> {
	return request<LinkerRecord>('PATCH', `${LINKERS_URL}/${encodeURIComponent(id)}`, patch);
}

export function deleteLinker(id: string): Promise<void> {
	return request<void>('DELETE', `${LINKERS_URL}/${encodeURIComponent(id)}`);
}

export function runLinkerAction(
	id: string,
	action: 'reconnect' | 'disconnect'
): Promise<LinkerRecord> {
	return updateLinker(id, { do_action: action });
}

function normalizePolicyProfile(record: PolicyProfileRecord): PolicyProfileRecord {
	return {
		...record,
		allowed_services: parseStringArray(record.allowed_services)
	};
}

export async function listProfiles(fetcher?: FetchLike): Promise<PolicyProfileRecord[]> {
	const data = await request<ListResponse<PolicyProfileRecord>>(
		'GET',
		`${PROFILES_URL}?perPage=200&sort=name`,
		undefined,
		fetcher
	);
	return data.items.map(normalizePolicyProfile);
}

export async function createProfile(input: PolicyProfileInput): Promise<PolicyProfileRecord> {
	const record = await request<PolicyProfileRecord>('POST', PROFILES_URL, input);
	return normalizePolicyProfile(record);
}

export async function updateProfile(id: string, patch: PolicyProfilePatch): Promise<PolicyProfileRecord> {
	const record = await request<PolicyProfileRecord>(
		'PATCH',
		`${PROFILES_URL}/${encodeURIComponent(id)}`,
		patch
	);
	return normalizePolicyProfile(record);
}

export function deleteProfile(id: string): Promise<void> {
	return request<void>('DELETE', `${PROFILES_URL}/${encodeURIComponent(id)}`);
}

export async function listSettings(fetcher?: FetchLike): Promise<SettingRecord[]> {
	const data = await request<ListResponse<SettingRecord>>(
		'GET',
		`${SETTINGS_URL}?perPage=200&sort=key`,
		undefined,
		fetcher
	);
	return data.items;
}

export function updateSettingValue(id: string, value: unknown): Promise<SettingRecord> {
	return request<SettingRecord>('PATCH', `${SETTINGS_URL}/${encodeURIComponent(id)}`, { value });
}

function parseProfile(value: unknown): Profile {
	if (!value || typeof value !== 'object') {
		return { title: '', bio: '', avatar: '' };
	}
	const source = value as Record<string, unknown>;
	return {
		title: typeof source.title === 'string' ? source.title : '',
		bio: typeof source.bio === 'string' ? source.bio : '',
		avatar: typeof source.avatar === 'string' ? source.avatar : ''
	};
}

function parseStringArray(value: unknown): string[] {
	if (!Array.isArray(value)) {
		return [];
	}
	return value.filter((item): item is string => typeof item === 'string');
}

function parseBoolean(value: unknown): boolean {
	return typeof value === 'boolean' ? value : false;
}

export async function getAppVersion(fetcher?: FetchLike): Promise<string> {
	const data = await request<{ version: string }>('GET', VERSION_URL, undefined, fetcher);
	return data.version;
}

export async function getSiteSettings(fetcher?: FetchLike): Promise<SiteSettings> {
	const records = await listSettings(fetcher);
	const rows: Record<string, SettingRecord> = {};
	for (const record of records) {
		rows[record.key] = record;
	}
	const nameRecord = rows.name;
	const profileRecord = rows.profile;
	const stunRecord = rows.stun_urls;
	const localListenRecord = rows.local_listen;
	return {
		rows,
		name: typeof nameRecord?.value === 'string' ? nameRecord.value : '',
		profile: parseProfile(profileRecord?.value),
		stunUrls: parseStringArray(stunRecord?.value),
		localListen: parseBoolean(localListenRecord?.value)
	};
}
