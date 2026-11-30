<script lang="ts">
	// Plora change, see CHANGES.md ("Optional passkey setup after a login code"):
	// shown after a login code sign-in when the user has no passkey. They can set one up or skip,
	// and either way continue to where they were going (for an app's sign-in, back to the app).
	import { goto } from '$app/navigation';
	import SignInWrapper from '#lib/components/login-wrapper.svelte';
	import { Button } from '#lib/components/ui/button/index.ts';
	import { m } from '#lib/paraglide/messages.js';
	import WebAuthnService from '#lib/services/webauthn-service.ts';
	import { getWebauthnErrorMessage } from '#lib/utils/error-util.ts';
	import { tryCatch } from '#lib/utils/try-catch-util.ts';
	import { startRegistration } from '@simplewebauthn/browser';
	import { fade } from 'svelte/transition';
	import LoginLogoErrorSuccessIndicator from '../login/components/login-logo-error-success-indicator.svelte';

	let { data } = $props();

	const webauthnService = new WebAuthnService();

	let isLoading = $state(false);
	let success = $state(false);
	let error: string | undefined = $state();

	async function continueToApp() {
		try {
			await goto(data.redirect);
		} catch {
			error = m.invalid_redirect_url();
		}
	}

	async function setUpPasskey() {
		isLoading = true;
		error = undefined;

		const optsResult = await tryCatch(webauthnService.getRegistrationOptions());
		if (optsResult.error) {
			error = getWebauthnErrorMessage(optsResult.error);
			isLoading = false;
			return;
		}

		// The browser or device guides the user through creating the passkey
		const attRespResult = await tryCatch(startRegistration({ optionsJSON: optsResult.data }));
		if (attRespResult.error) {
			error = getWebauthnErrorMessage(attRespResult.error);
			isLoading = false;
			return;
		}

		const finishResult = await tryCatch(webauthnService.finishRegistration(attRespResult.data));
		if (finishResult.error) {
			error = getWebauthnErrorMessage(finishResult.error);
			isLoading = false;
			return;
		}

		success = true;
		isLoading = false;
		await continueToApp();
	}

	async function skip() {
		// Pocket ID's own account pages also offer passkey setup; don't ask there again today
		localStorage.setItem('skip-passkey-setup-until', (Date.now() + 24 * 60 * 60 * 1000).toString());
		await continueToApp();
	}
</script>

<svelte:head>
	<title>{m.setup_your_passkey()}</title>
</svelte:head>

<SignInWrapper>
	<div class="w-full text-center">
		<div class="flex justify-center">
			<LoginLogoErrorSuccessIndicator {success} error={!!error} />
		</div>
		<h1 class="font-heading mt-5 text-3xl font-bold sm:text-4xl">
			{m.plora_set_up_a_passkey_optional()}
		</h1>
		<p class="text-muted-foreground mt-2" in:fade>
			{#if error}
				{error}. {m.plora_passkey_setup_failed()}
			{:else if success}
				{m.plora_passkey_added_continuing()}
			{:else}
				{m.plora_passkey_setup_description()}
			{/if}
		</p>
		<div class="mt-10 flex w-full justify-between gap-2">
			<Button variant="secondary" onclick={skip} disabled={isLoading || success} class="flex-1">
				{m.skip_for_now()}
			</Button>
			<Button onclick={setUpPasskey} {isLoading} disabled={success} class="flex-1">
				{error ? m.try_again() : m.plora_set_up_passkey()}
			</Button>
		</div>
	</div>
</SignInWrapper>
