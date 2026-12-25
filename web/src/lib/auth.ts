const ADMIN_TOKEN_STORAGE_KEY = 'we-local.adminToken';

let adminToken: string | null = null;

export function getAdminToken(): string {
	if (adminToken !== null) {
		return adminToken;
	}
	if (typeof window === 'undefined') {
		adminToken = '';
		return adminToken;
	}
	let token = '';
	const hash = window.location.hash.replace(/^#/, '');
	if (hash) {
		const params = new URLSearchParams(hash);
		const fromHash = params.get('token');
		if (fromHash) {
			token = fromHash;
		}
	}
	if (!token) {
		try {
			token = window.sessionStorage.getItem(ADMIN_TOKEN_STORAGE_KEY) ?? '';
		} catch {
			token = '';
		}
	}
	if (token) {
		try {
			window.sessionStorage.setItem(ADMIN_TOKEN_STORAGE_KEY, token);
		} catch {
			// ignore storage failures in restricted browsers
		}
	}
	adminToken = token;
	return adminToken;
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

export function setAdminToken(token: string): void {
	adminToken = token;
	if (typeof window === 'undefined') {
		return;
	}
	try {
		window.sessionStorage.setItem(ADMIN_TOKEN_STORAGE_KEY, token);
	} catch {
		// ignore storage failures in restricted browsers
	}
}

export function clearAdminToken(): void {
	adminToken = '';
	if (typeof window === 'undefined') {
		return;
	}
	try {
		window.sessionStorage.removeItem(ADMIN_TOKEN_STORAGE_KEY);
	} catch {
		// ignore storage failures in restricted browsers
	}
}
