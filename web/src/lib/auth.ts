// Matches PocketBase Admin UI's LocalAuthStore key for the /_/ path.
const ADMIN_TOKEN_STORAGE_KEY = '__pb_superusers__/_';
const LEGACY_TOKEN_STORAGE_KEY = 'we-local.adminToken';

interface AdminAuth {
	token: string;
	record?: unknown;
}

let adminAuth: AdminAuth | null = null;

function readStoredAuth(): AdminAuth | null {
	if (typeof window === 'undefined') {
		return null;
	}
	try {
		const raw = window.localStorage.getItem(ADMIN_TOKEN_STORAGE_KEY);
		if (!raw) {
			return null;
		}
		const parsed = JSON.parse(raw) as { token?: unknown; record?: unknown };
		if (typeof parsed?.token !== 'string' || !parsed.token) {
			return null;
		}
		return { token: parsed.token, record: parsed.record };
	} catch {
		return null;
	}
}

function persistAuth(auth: AdminAuth): void {
	if (typeof window === 'undefined') {
		return;
	}
	try {
		window.localStorage.setItem(ADMIN_TOKEN_STORAGE_KEY, JSON.stringify(auth));
		window.sessionStorage.removeItem(LEGACY_TOKEN_STORAGE_KEY);
	} catch {
		// ignore storage failures in restricted browsers
	}
}

function loadAdminAuth(): AdminAuth | null {
	if (adminAuth !== null) {
		return adminAuth.token ? adminAuth : null;
	}
	if (typeof window === 'undefined') {
		adminAuth = { token: '' };
		return null;
	}
	let next: AdminAuth | null = null;
	const hash = window.location.hash.replace(/^#/, '');
	if (hash) {
		const params = new URLSearchParams(hash);
		const fromHash = params.get('token');
		if (fromHash) {
			const stored = readStoredAuth();
			next = {
				token: fromHash,
				record: stored?.token === fromHash ? stored.record : undefined
			};
		}
	}
	if (!next) {
		next = readStoredAuth();
	}
	if (!next) {
		try {
			const legacyToken = window.sessionStorage.getItem(LEGACY_TOKEN_STORAGE_KEY);
			if (legacyToken) {
				next = { token: legacyToken };
			}
		} catch {
			// ignore storage access errors
		}
	}
	adminAuth = next ?? { token: '' };
	if (next) {
		persistAuth(next);
	}
	return next;
}

export function getAdminToken(): string {
	return loadAdminAuth()?.token ?? '';
}

export function stripAdminTokenFromUrl(): string | null {
	if (typeof window === 'undefined') {
		return null;
	}
	const hash = window.location.hash.replace(/^#/, '');
	if (!hash) {
		return null;
	}
	const params = new URLSearchParams(hash);
	if (!params.has('token')) {
		return null;
	}
	params.delete('token');
	const rest = params.toString();
	return `${window.location.pathname}${window.location.search}${rest ? `#${rest}` : ''}`;
}

export function hasAdminToken(): boolean {
	return getAdminToken() !== '';
}

export function setAdminAuth(token: string, record?: unknown): void {
	adminAuth = { token, record };
	persistAuth(adminAuth);
}

export async function ensureAdminAuthRecord(fetcher: typeof fetch = fetch): Promise<boolean> {
	const auth = loadAdminAuth();
	if (!auth) {
		return false;
	}
	if (auth.record) {
		return true;
	}
	try {
		const response = await fetcher('/api/collections/_superusers/auth-refresh', {
			method: 'POST',
			headers: { Accept: 'application/json', Authorization: auth.token }
		});
		if (!response.ok) {
			if (response.status === 401 || response.status === 403) {
				clearAdminToken();
				return false;
			}
			return true;
		}
		const payload = (await response.json()) as { token?: unknown; record?: unknown };
		const token = typeof payload.token === 'string' && payload.token ? payload.token : auth.token;
		setAdminAuth(token, payload.record);
		return true;
	} catch {
		return true;
	}
}

export function clearAdminToken(): void {
	adminAuth = { token: '' };
	if (typeof window === 'undefined') {
		return;
	}
	try {
		window.localStorage.removeItem(ADMIN_TOKEN_STORAGE_KEY);
		window.sessionStorage.removeItem(LEGACY_TOKEN_STORAGE_KEY);
	} catch {
		// ignore storage failures in restricted browsers
	}
}
