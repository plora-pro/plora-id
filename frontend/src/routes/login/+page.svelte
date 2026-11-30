<script lang="ts">
	// Plora change, see CHANGES.md ("Email-first login"): the sign-in page offers both a passkey and an email
	// login code. A failed passkey attempt (for example no passkey on this device) keeps the user on this page.
	import { goto } from '$app/navigation';
	import { page } from '$app/state';
	import SignInWrapper from '#lib/components/login-wrapper.svelte';
	import { Button } from '#lib/components/ui/button/index.ts';
	import Input from '#lib/components/ui/input/input.svelte';
	import { m } from '#lib/paraglide/messages.js';
	import WebAuthnService from '#lib/services/webauthn-service.ts';
	import appConfigStore from '#lib/stores/application-configuration-store.ts';
	import userStore from '#lib/stores/user-store.ts';
	import { getWebauthnErrorMessage } from '#lib/utils/error-util.ts';
	import { preventDefault } from '#lib/utils/event-util.ts';
	import { sendLoginCode, sentCodeEmail } from '#lib/utils/plora-login-code.ts';
	import { startAuthentication } from '@simplewebauthn/browser';
	import { fade } from 'svelte/transition';
	import LoginLogoErrorSuccessIndicator from './components/login-logo-error-success-indicator.svelte';

	let { data } = $props();

	const webauthnService = new WebAuthnService();
	const emailLoginEnabled = $derived($appConfigStore.emailOneTimeAccessAsUnauthenticatedEnabled);

	let passkeyLoading = $state(false);
	let passkeyError: string | undefined = $state(undefined);

	let email = $state(sentCodeEmail() ?? '');
	let emailLoading = $state(false);
	let emailError: string | undefined = $state(undefined);

	async function signInWithPasskey() {
		passkeyError = undefined;
		emailError = undefined;
		passkeyLoading = true;
		try {
			const loginOptions = await webauthnService.getLoginOptions();
			const authResponse = await startAuthentication({ optionsJSON: loginOptions });
			const user = await webauthnService.finishLogin(authResponse);

			await userStore.setUser(user);
			await goto(data.redirect || '/settings');
		} catch (e) {
			// Stay on this page: the user can still sign in with an email code below
			passkeyError = getWebauthnErrorMessage(e);
		}
		passkeyLoading = false;
	}

	async function sendCode() {
		if (!email.trim()) return;
		passkeyError = undefined;
		emailError = undefined;
		emailLoading = true;
		const redirect = page.url.searchParams.get('redirect') || undefined;
		emailError = await sendLoginCode(email.trim(), redirect);
		emailLoading = false;
		if (!emailError) {
			await goto('/login/alternative/code' + page.url.search);
		}
	}
</script>

<svelte:head>
	<title>{m.sign_in()}</title>
</svelte:head>

<SignInWrapper showAlternativeSignInMethodButton>
	<div class="flex justify-center">
		<LoginLogoErrorSuccessIndicator error={!!passkeyError || !!emailError} />
	</div>
	<h1 class="font-heading mt-5 text-3xl font-bold sm:text-4xl">
		{m.sign_in_to_appname({ appName: $appConfigStore.appName })}
	</h1>
	<p class="text-muted-foreground mt-2" in:fade>
		{emailLoginEnabled
			? m.plora_sign_in_with_passkey_or_email()
			: m.authenticate_with_passkey_to_access_account()}
	</p>

	<div class="mt-8 flex w-full max-w-[450px] flex-col gap-3">

		{#if emailLoginEnabled}
			<form onsubmit={preventDefault(sendCode)} class="flex w-full flex-col gap-3">
				<Input
					id="Email"
					placeholder={m.your_email()}
					aria-label={m.email()}
					bind:value={email}
					type="email"
					autocomplete="email"
					required
					autofocus
				/>
				<Button class="w-full" type="submit" isLoading={emailLoading} disabled={!email.trim()}>
					{m.plora_send_otp_code()}
				</Button>
				{#if emailError}
					<p class="text-destructive text-sm" in:fade>{emailError}</p>
				{/if}
			</form>
		{/if}

		{#if emailLoginEnabled}
			<div class="text-muted-foreground my-3 flex items-center gap-3 text-xs">
				<div class="bg-border h-px flex-1"></div>
				{m.or()}
				<div class="bg-border h-px flex-1"></div>
			</div>
		{/if}

		<Button class="w-full" variant={emailLoginEnabled ? 'secondary' : 'default'} isLoading={passkeyLoading} onclick={signInWithPasskey}>
			{m.plora_sign_in_with_passkey()}
		</Button>
		{#if passkeyError}
			<p class="text-destructive text-sm" in:fade>
				{passkeyError}. {emailLoginEnabled ? m.plora_passkey_failed_use_email() : m.please_try_again()}
			</p>
		{/if}

		{#if $appConfigStore.allowUserSignups === 'open'}
			<Button class="mt-2 w-full" variant="ghost" href="/signup">
				{m.signup()}
			</Button>
		{/if}
	</div>
</SignInWrapper>
