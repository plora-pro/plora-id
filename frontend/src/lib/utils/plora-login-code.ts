// Plora change, see CHANGES.md ("Email-first login"):
// state shared by the login page and the login code page, kept for the browser tab only.
import { m } from '#lib/paraglide/messages.js';
import UserService from '#lib/services/user-service.ts';
import { getAxiosErrorCode, getAxiosErrorMessage } from '#lib/utils/error-util.ts';
import { isAxiosError } from 'axios';
import APIService from '#lib/services/api-service.ts';
import type { User } from '#lib/types/user.type.ts';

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

// Plora change, see CHANGES.md ("Sign-up by email code"): an address without an account gets a sign-up code;
// entering it returns a sign-up ticket instead of signing in, and the account is created with the user's name.

const signUpStorageKey = 'plora-sign-up';

type SignUpRequired = { signUpRequired: true; ticket: string; email: string };

class PloraLoginService extends APIService {
	exchangeCode = async (code: string) =>
		(await this.api.post(`/one-time-access-token/${encodeURIComponent(code)}`)).data as
			| User
			| SignUpRequired;

	completeSignUp = async (ticket: string, name: string) =>
		(await this.api.post('/one-time-access-signup', { ticket, name })).data as User;
}

/**
 * Exchanges a login code. Returns the signed-in user, or undefined when the address has no account yet:
 * the sign-up ticket is then kept for the sign-up page.
 */
export async function exchangeLoginCode(code: string): Promise<User | undefined> {
	const result = await new PloraLoginService().exchangeCode(code);
	if ('signUpRequired' in result && result.signUpRequired) {
		sessionStorage.setItem(
			signUpStorageKey,
			JSON.stringify({ ticket: result.ticket, email: result.email })
		);
		return undefined;
	}
	return result as User;
}

/** The pending sign-up of this tab, if any */
export function pendingSignUp(): { ticket: string; email: string } | undefined {
	try {
		const value = JSON.parse(sessionStorage.getItem(signUpStorageKey) ?? 'null');
		return value?.ticket ? value : undefined;
	} catch {
		return undefined;
	}
}

/** Creates the account for the pending sign-up and signs the user in */
export async function completeSignUp(name: string): Promise<User> {
	const pending = pendingSignUp();
	if (!pending) throw new Error('No sign-up in progress');
	const user = await new PloraLoginService().completeSignUp(pending.ticket, name);
	sessionStorage.removeItem(signUpStorageKey);
	return user;
}
