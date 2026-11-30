// Plora change, see CHANGES.md ("Email-first login"):
// state shared by the login page and the login code page, kept for the browser tab only.
import UserService from '#lib/services/user-service.ts';
import { getAxiosErrorCode, getAxiosErrorMessage } from '#lib/utils/error-util.ts';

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
		return getAxiosErrorMessage(e);
	}
}
