import OidcService from '#lib/services/oidc-service.ts';
import WebAuthnService from '#lib/services/webauthn-service.ts';
import userStore from '#lib/stores/user-store.ts';
import { getAxiosErrorMessage, getAxiosErrorCode } from '#lib/utils/error-util.ts';
import { redirect } from '@sveltejs/kit';
import type { PageLoad } from './$types';

// Plora change, see CHANGES.md ("Email-first entry from apps"): app sign-in uses the same email-first page as direct sign-in
export const load: PageLoad = async ({ url, parent }) => {
    const { user } = await parent();
    const interactionSessionId = url.searchParams.get('interaction');
    if (!interactionSessionId) return redirectToError('Missing authorize interaction');
    const service = new OidcService();
    let interactionSession = await service.getAuthorizeInteraction(interactionSessionId)
        .catch((e) => redirectToError(getAxiosErrorMessage(e)));
    const resume = new URLSearchParams({ interaction: interactionSessionId });
    if (interactionSession.currentStep === 'reauthenticate') resume.set('email_reauth', 'true');
    if (interactionSession.currentStep === 'select_account' && url.searchParams.get('email_account') === 'true') resume.set('email_account', 'true');
    const login = '/login?redirect=' + encodeURIComponent('/interaction?' + resume.toString());

    // Complete only authentication steps automatically; consent remains an explicit user choice
    if (!user) redirect(302, login);
    for (let attempt = 0; attempt < 3; attempt++) {
        const step = interactionSession.currentStep;
        if (!step) redirect(302, '/authorize?' + new URLSearchParams({ interaction: interactionSessionId }));
        if (step !== 'authenticate' && step !== 'reauthenticate' &&
            !(step === 'select_account' && url.searchParams.get('email_account') === 'true')) break;
        const result = await service.completeAuthorizeInteractionStep(interactionSessionId, step).catch(async (e) => {
            if (step === 'reauthenticate' && url.searchParams.get('email_reauth') !== 'true' && getAxiosErrorCode(e) === 'validation_failed') {
                await new WebAuthnService().logout();
                userStore.clearUser();
                resume.set('email_reauth', 'true');
                redirect(302, '/login?redirect=' + encodeURIComponent('/interaction?' + resume.toString()));
            }
            return redirectToError(getAxiosErrorMessage(e));
        });
        if (result.redirectUrl) redirect(302, result.redirectUrl);
        if (result.interaction) interactionSession = result.interaction;
    }
    return { interactionSession };
};

function redirectToError(errorMessage: string): never {
    redirect(302, `/interaction/error?${new URLSearchParams({ error: errorMessage }).toString()}`);
}
