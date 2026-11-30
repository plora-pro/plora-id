<script lang="ts">
	// Plora changes, see CHANGES.md:
	// - "Resend login code": a resend button, available 60 seconds after each code is sent;
	// - "Optional passkey setup after a login code": a user without a passkey is offered to set one up
	//   (or skip) before continuing to where they were going;
	// - "Sign-up by email code": for an address without an account, the code leads to the sign-up page;
	// - "Numeric login codes": the code is 6 digits, and there is no "I have a longer code" option.
	//   A longer code still works when it comes in the page's link (an admin's login link, /lc/<code>).
	import { afterNavigate, goto } from '$app/navigation';
	import { page } from '$app/state';
	import SignInWrapper from '#lib/components/login-wrapper.svelte';
	import { Button } from '#lib/components/ui/button/index.ts';
	import * as InputOTP from '#lib/components/ui/input-otp/index.js';
	import { m } from '#lib/paraglide/messages.js';
	import WebAuthnService from '#lib/services/webauthn-service.ts';
	import userStore from '#lib/stores/user-store.js';
	import { getAxiosErrorMessage } from '#lib/utils/error-util.ts';
	import { preventDefault } from '#lib/utils/event-util.ts';
	import {
		exchangeLoginCode,
		resendWaitSeconds,
		sendLoginCode,
		sentCodeEmail
	} from '#lib/utils/plora-login-code.ts';
	import { onMount } from 'svelte';
	import LoginLogoErrorSuccessIndicator from '../../components/login-logo-error-success-indicator.svelte';

	let { data } = $props();
	let code = $state(data.code ?? '');
	let isLoading = $state(false);
	let error: string | undefined = $state();
	let backHref = $state('/login' + page.url.search);
	const shortCodeLength = 6;
	const longCodeLength = 12;

	// Only a code from the link may be the long one; a typed code is always 6 digits
	let codeFromLink = $state(code.length === longCodeLength);
	let codeComplete = $derived(
		codeFromLink ? code.length === longCodeLength : /^[0-9]{6}$/.test(code)
	);

	const webauthnService = new WebAuthnService();

	// Resend: only offered when this tab sent the code, so the address is known
	const sentTo = sentCodeEmail();
	let resendIn = $state(resendWaitSeconds());
	let resending = $state(false);
	let resendMessage: string | undefined = $state();
	let resendError: string | undefined = $state();

	// If the previous page is a Pocket ID page, go back there instead of the sign-in page
	afterNavigate((e) => {
		if (e.from?.url?.pathname && !e.shallow) {
			backHref = e.from.url.pathname + e.from.url.search;
		}
	});

	async function authenticate() {
		if (!code?.trim()) return;
		if (!codeComplete) return;
		isLoading = true;
		try {
			const user = await exchangeLoginCode(code);
			if (!user) {
				// A new address: create the account first
				await goto('/login/register?redirect=' + encodeURIComponent(data.redirect));
				return;
			}
			await userStore.setUser(user);

			// A user without a passkey is offered to set one up before continuing
			const passkeys = await webauthnService.listCredentials().catch(() => undefined);
			const target =
				passkeys && passkeys.length === 0
					? `/passkey-setup?redirect=${encodeURIComponent(data.redirect)}`
					: data.redirect;

			try {
				await goto(target);
			} catch {
				error = m.invalid_redirect_url();
			}
		} catch (e) {
			error = getAxiosErrorMessage(e);
			// A failed long code from the link: show the 6-digit boxes instead
			if (codeFromLink) {
				codeFromLink = false;
				code = '';
			}
		}

		isLoading = false;
	}

	async function resend() {
		if (!sentTo || resendIn > 0) return;
		resending = true;
		resendMessage = undefined;
		resendError = await sendLoginCode(sentTo, page.url.searchParams.get('redirect') || undefined);
		resending = false;
		if (!resendError) {
			code = '';
			error = undefined;
			resendMessage = m.plora_new_code_sent({ email: sentTo });
			resendIn = resendWaitSeconds();
		}
	}

	onMount(() => {
		const timer = setInterval(() => (resendIn = resendWaitSeconds()), 1000);
		if (code) {
			authenticate();
		}
		return () => clearInterval(timer);
	});
</script>

<svelte:head>
	<title>{m.login_code()}</title>
</svelte:head>

<SignInWrapper>
	<div class="flex justify-center">
		<LoginLogoErrorSuccessIndicator error={!!error} />
	</div>
	<h1 class="font-heading mt-5 text-4xl font-bold">{m.login_code()}</h1>
	{#if error}
		<p class="text-muted-foreground mt-2">
			{error}. {m.please_try_again()}
		</p>
	{:else if sentTo}
		<p class="text-muted-foreground mt-2">{m.plora_enter_the_code_sent_to({ email: sentTo })}</p>
	{:else}
		<p class="text-muted-foreground mt-2">{m.enter_the_code_you_received_to_sign_in()}</p>
	{/if}
	<form onsubmit={preventDefault(authenticate)} class="mt-8 flex w-full flex-col items-center">
		<div class="flex w-full flex-col items-center justify-center">
			{#if !codeFromLink}
				<InputOTP.Root
					maxlength={shortCodeLength}
					bind:value={code}
					pattern={'^[0-9]*$'}
					inputmode="numeric"
					autocomplete="one-time-code"
					autofocus
				>
					{#snippet children({ cells })}
						<InputOTP.Group>
							{#each cells as cell (cell)}
								<InputOTP.Slot {cell} />
							{/each}
						</InputOTP.Group>
					{/snippet}
				</InputOTP.Root>
			{/if}
		</div>
		<div class="flex w-full max-w-[450px] gap-4 pt-7">
			<Button class="flex-1" variant="secondary" href={backHref}>
				{m.go_back()}
			</Button>
			<Button class="flex-1" type="submit" disabled={!codeComplete} {isLoading}>
				{m.submit()}
			</Button>
		</div>
		{#if sentTo}
			<div class="mt-5 flex flex-col items-center gap-1 text-sm">
				{#if resendIn > 0}
					<p class="text-muted-foreground">{m.plora_resend_code_in({ seconds: resendIn })}</p>
				{:else}
					<Button size="sm" variant="ghost" type="button" isLoading={resending} onclick={resend}>
						{m.plora_resend_code()}
					</Button>
				{/if}
				{#if resendError}
					<p class="text-destructive">{resendError}</p>
				{:else if resendMessage}
					<p class="text-muted-foreground">{resendMessage}</p>
				{/if}
			</div>
		{/if}
	</form>
</SignInWrapper>
