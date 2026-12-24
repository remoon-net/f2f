import {
	messages,
	type Locale,
	type MessageKey,
	type MessageParams as Params
} from './i18n/messages.js';

export type { Locale, MessageKey };

const STORAGE_KEY = 'we-local.locale';

function detectLocale(): Locale {
	if (typeof localStorage !== 'undefined') {
		try {
			const stored = localStorage.getItem(STORAGE_KEY);
			if (stored === 'zh' || stored === 'en') {
				return stored;
			}
		} catch {
			// ignore storage access errors (e.g. private mode)
		}
	}
	if (typeof navigator !== 'undefined') {
		return navigator.language?.toLowerCase().startsWith('zh') ? 'zh' : 'en';
	}
	return 'en';
}

class I18nState {
	locale = $state<Locale>(detectLocale());
}

export const i18n = new I18nState();

export function htmlLang(locale: Locale): string {
	return locale === 'zh' ? 'zh-CN' : 'en';
}

export function setLocale(locale: Locale): void {
	i18n.locale = locale;
	try {
		localStorage.setItem(STORAGE_KEY, locale);
	} catch {
		// ignore storage access errors (e.g. private mode)
	}
	if (typeof document !== 'undefined') {
		document.documentElement.lang = htmlLang(locale);
	}
}

export function t(key: MessageKey, params?: Params): string {
	const template = messages[i18n.locale][key] ?? messages.zh[key];
	if (!params) {
		return template;
	}
	return template.replace(/\{(\w+)\}/g, (match, name: string) => {
		const value = params[name];
		return value === undefined ? match : String(value);
	});
}
