<script lang="ts">
	// Plora change, see CHANGES.md ("Sign-up by email code"): after a sign-up code, the new user gives their
	// name (one word, 2-12 English letters), asked as "How do we call you?"; the account is then created (with a generated username) and signed in, and the
	// optional passkey step follows.
	import { goto } from '$app/navigation';
	import SignInWrapper from '#lib/components/login-wrapper.svelte';
	import { Button } from '#lib/components/ui/button/index.ts';
	import Input from '#lib/components/ui/input/input.svelte';
	import { m } from '#lib/paraglide/messages.js';
	import userStore from '#lib/stores/user-store.ts';
	import { getAxiosErrorMessage } from '#lib/utils/error-util.ts';
	import { preventDefault } from '#lib/utils/event-util.ts';
	import { completeSignUp, pendingSignUp } from '#lib/utils/plora-login-code.ts';
	import { fade } from 'svelte/transition';
	import LoginLogoErrorSuccessIndicator from '../components/login-logo-error-success-indicator.svelte';

	let { data } = $props();

	const pending = pendingSignUp();
	let name = $state('');
	let isLoading = $state(false);
	let error: string | undefined = $state();

	// One word of 2-12 English letters, saved trimmed; it is the name shown in greetings, banners and emails.
	// The server checks the same.
	const cleaned = $derived(name.trim());
	const validChars = $derived(/^[A-Za-z]*$/.test(cleaned));
	const complete = $derived(validChars && cleaned.length >= 2 && cleaned.length <= 12);

	async function createAccount() {
		if (!complete) return;
		isLoading = true;
		error = undefined;
		try {
			const user = await completeSignUp(cleaned);
			await userStore.setUser(user);
			// A new account has no passkey: offer one, then continue to where the sign-in was going
			await goto(`/passkey-setup?redirect=${encodeURIComponent(data.redirect)}`);
		} catch (e) {
			error = getAxiosErrorMessage(e);
		}
		isLoading = false;
	}
</script>

<svelte:head>
	<title>{m.plora_create_account()}</title>
</svelte:head>

<SignInWrapper>
	<div class="flex justify-center">
		<LoginLogoErrorSuccessIndicator error={!!error || !pending} />
	</div>
	{#if !pending}
		<p class="text-muted-foreground mt-2" in:fade>{m.plora_sign_up_expired()}</p>
		<div class="mt-8 flex w-full max-w-[450px]">
			<Button class="flex-1" href="/login">{m.go_back()}</Button>
		</div>
	{:else}
		<form onsubmit={preventDefault(createAccount)} class="mt-5 flex w-full max-w-[450px] flex-col gap-3">
			<label for="Name" class="font-heading text-3xl font-bold sm:text-4xl">{m.plora_how_do_we_call_you()}</label>
			<p class="text-muted-foreground">{m.plora_name_description()}</p>
			<Input
				id="Name"
				class="mt-4"
				placeholder={m.plora_name_placeholder()}
				bind:value={name}
				autocomplete="nickname"
				autocapitalize="words"
				spellcheck={false}
				maxlength={12}
				required
				autofocus
			/>
			{#if !validChars}
				<p class="text-destructive text-sm" in:fade>{m.plora_name_rules()}</p>
			{:else if error}
				<p class="text-destructive text-sm" in:fade>{error}</p>
			{:else}
				<p class="text-muted-foreground text-sm">{m.plora_name_rules()}</p>
			{/if}
			<Button class="mt-2 w-full" type="submit" {isLoading} disabled={!complete}>
				{m.plora_create_account()}
			</Button>
		</form>
	{/if}
</SignInWrapper>
