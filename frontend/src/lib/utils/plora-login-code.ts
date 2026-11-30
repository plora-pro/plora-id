// Plora change, see CHANGES.md ("Email-first login"):
// state shared by the login page and the login code page, kept for the browser tab only.
import { m } from '#lib/paraglide/messages.js';
import UserService from '#lib/services/user-service.ts';
import { getAxiosErrorCode, getAxiosErrorMessage } from '#lib/utils/error-util.ts';
import { isAxiosError } from 'axios';

/** Seconds after a code is sent before another one can be requested */
export const RESEND_AFTER_SECONDS = 60;

const storageKey = 'plora-login-code';

type SentCode = { email: string; sentAt: number };

function read(): SentCode | undefined {
	try {
		const value = JSON.parse(sessionStorage.getItem(storageKey) ?? 'null');
		return value?.email ? value : undefined;
	} catch {
		return undefined;
	}
}

/** The address the last code was sent to in this tab, if any */
export function sentCodeEmail(): string | undefined {
	return read()?.email;
}

/** Seconds left before another code can be requested, 0 when it can be requested now */
export function resendWaitSeconds(): number {
	const sent = read();
	if (!sent) return 0;
	const elapsed = Math.floor((Date.now() - sent.sentAt) / 1000);
	return Math.max(0, RESEND_AFTER_SECONDS - elapsed);
}

/**
 * Requests a login code email for the address and records when it was sent.
 * Returns undefined on success, or the message to show.
 */
export async function sendLoginCode(email: string, redirectPath?: string): Promise<string | undefined> {
	try {
		await new UserService().requestOneTimeAccessEmailAsUnauthenticatedUser(email, redirectPath);
		sessionStorage.setItem(storageKey, JSON.stringify({ email, sentAt: Date.now() }));
		return undefined;
	} catch (e) {
		const code = getAxiosErrorCode(e);
		if (code === 'login_code_email_limit' || code === 'rate_limited') {
			const retryAfter = isAxiosError(e) ? Number(e.response?.headers?.['retry-after']) : NaN;
			const minutes = Number.isFinite(retryAfter) ? Math.max(1, Math.ceil(retryAfter / 60)) : undefined;
			return minutes
				? m.plora_login_code_limit_try_in({ minutes })
				: m.plora_login_code_limit();
		}
		return getAxiosErrorMessage(e);
	}
}
