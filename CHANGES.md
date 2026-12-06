# Changes to Pocket ID

This repository is a fork of [Pocket ID](https://github.com/pocket-id/pocket-id) (git remote `upstream`), based on
**v2.19.3** (tag `v2.19.3`, released 2026-11-15) and changed as this file describes. Nothing else differs from
upstream. Paths below are relative to the repository root.

Changes 1 to 9 change Pocket ID itself; each is one commit on top of `v2.19.3`, named "Plora change N" in its
message. Change 14 also changes Pocket ID itself; it came later, in its own pull request. Changes 10 to 13 only set up the fork (its workflows, agent instructions, Docker build and readme). The service's
own files (`README.md`, `CLAUDE.md`, `VERSION`, `build-scripts/`, `documents/` (with `documents/service-application-specific-rules/service-application-exceptions.md`),
`.github/workflows/`, `.github/actionlint.yaml`) are not listed here: they are new, not changes to upstream files.

Every changed spot in the code of changes 1 to 9 and 14 carries a comment starting `Plora change`, pointing here and
naming the change below (the markers of changes 8 and 9 were added on 2026-12-01). Files that can't hold comments
(`frontend/messages/en.json`), regenerated files (the email templates under `backend/resources/`) and plain renames
(change 7's class rename `font-gloock` to `font-heading` in the Svelte pages and the header) have none; their
sections list them.

## Why

Plora apps sign people in through Plora ID, `https://id.plora.pro`.
Most users are influencers and dealers who won't have a passkey. So signing in by an emailed code must be the
normal way, a passkey stays optional, and the user is offered one only after signing in.

Upstream v2.19.3 is built the other way round:
- Its sign-in page shows only "Authenticate" (a passkey). Email login is behind "Don't have access to your
  passkey?" → "Email Login".
- After a code there is no passkey offer on the way back to an app.
- There is no "resend code", and the limit on code emails is per IP address only.

## The sign-in flow after these changes

1. **Sign-in page** (`/login`): email field and **Send OTP code** first, then an optional **Sign in with passkey** button.
   - A failed passkey attempt (no passkey on this device, prompt cancelled, ...) shows the error under the
     button and stays on the page, so the user can use the email form instead.
2. **Code page** (`/login/alternative/code`): "Enter the code we sent to <email>. It works in this browser only."
   - The code is **6 digits**, typed into 6 boxes (phones show the number keypad). There is no "I have a longer
     code" option.
   - **Resend code** appears 60 seconds after each code is sent, with a countdown until then.
   - After 5 wrong codes, the browser has to request a new code.
3. **New address only: "Create your account"** (`/login/register`). If the email has no account yet, the code
   leads here instead of signing in. The page shows only **How do we call you?**, a one-line description ("Pick a
   short, sweet one-word name. It's how we'll greet you in the app and in our emails."), the name field, and
   **Create account**. The account is then created with the email marked verified, and the user is signed in. See change 6.
4. **Optional passkey step** (`/passkey-setup`), only for a user who has no passkey: **Set up passkey** or **Skip for
   now**.
   - Set up: the browser or phone walks them through creating the passkey, then the sign-in continues.
   - Skip: the sign-in continues at once.
   - It is offered on every code sign-in until the user has a passkey.
5. The sign-in continues to where it was going: for an app, back to the app with its tokens.

A user may request at most **2 code emails per email address in any 10 minutes**: the first send and one resend.
A third request gets "Too many codes requested. You can request up to 2 codes every 10 minutes. Try again in N min."

Login codes are emailed **only to a user who asks for one** on the sign-in page. Admins and backends can't email a
user a login code (upstream's "Email Login Code from Admin" is switched off in the code).

## The changes

### 1. Email-first login

| File | Change |
| ---- | ------ |
| `frontend/src/routes/login/+page.svelte` | **Rewritten.** Email field and "Send OTP code" first, then "or" and an optional passkey button. After the email is sent, goes to the code page, keeping `?redirect=`. Passkey errors are shown inline and the page stays. When email login is turned off (`EMAIL_ONE_TIME_ACCESS_AS_UNAUTHENTICATED_ENABLED=false`), only the passkey button shows, as upstream. |
| `frontend/src/lib/utils/plora-login-code.ts` | **New.** Shared by the sign-in and code pages: sends the code email, remembers in the tab's `sessionStorage` (key `plora-login-code`) which address it went to and when, and turns the limit error into the message above. |
| `frontend/src/routes/login/alternative/email/+page.ts` | Upstream's separate email page now only redirects to `/login`, keeping `?redirect=`. |
| `frontend/src/routes/login/alternative/email/+page.svelte` | Emptied (never renders, the redirect runs first). |
| `frontend/src/routes/login/alternative/+page.svelte` | The "Email Login" entry under "alternative sign-in methods" links to `/login`. |

### 2. Resend login code

| File | Change |
| ---- | ------ |
| `frontend/src/routes/login/alternative/code/+page.svelte` | Shows the address the code went to, and a **Resend code** button 60 seconds after each send (`RESEND_AFTER_SECONDS` in `plora-login-code.ts`). Resending clears the entered code and says "A new code was sent to ...". The countdown survives a page reload. Resend shows only when this tab sent the code: opened from the email link in another tab, the page doesn't know the address. "Go back" now goes to `/login`. |

### 3. Optional passkey setup after a login code

| File | Change |
| ---- | ------ |
| `frontend/src/routes/login/alternative/code/+page.svelte` | After the code is accepted, if the user has no passkey, goes to `/passkey-setup?redirect=<where the sign-in was going>`. Otherwise continues as upstream. |
| `frontend/src/routes/passkey-setup/+page.svelte`, `+page.ts` | **New page.** "Set up a passkey?" with **Skip for now** and **Set up passkey**, then continues to `redirect`. On skip it also sets upstream's `skip-passkey-setup-until` (1 day), so Pocket ID's own account pages don't ask again right away. |

Upstream's own nudge is unchanged: a user without a passkey who opens Pocket ID's account pages (`/settings`) is
sent to `/signup/add-passkey`, which they can skip for a day.

### 4. Per-email limit on login code emails

| File | Change |
| ---- | ------ |
| `backend/internal/onetimeaccess/email_limit.go` | **New.** In-memory sliding window: at most 2 requests per address (lower-cased, trimmed) in any 10 minutes. Refused requests don't count. Requests for unregistered addresses count the same way, so the answer doesn't reveal whether an address is registered. Off when `DISABLE_RATE_LIMITING=true` and in test environments, like upstream's limits. |
| `backend/internal/onetimeaccess/email_limit_test.go` | **New.** Unit tests for the limit. |
| `backend/internal/onetimeaccess/service.go` | `RequestOneTimeAccessEmailAsUnauthenticatedUser` checks the limit first. |
| `backend/internal/apperror/error.go`, `constructors.go` | New error `login_code_email_limit`: HTTP 429 with a `Retry-After` header (seconds until the next request is allowed). |

Upstream's per-IP limit on the same endpoint is unchanged: 5 at once, then 2 every 10 minutes. The per-email
counts live in memory, so a restart clears them. That is fine for one instance; several instances would each
count on their own.

Only codes a user requests are emailed at all (change 5).

### 5. Numeric login codes

Upstream makes a code 6 characters (letters and digits) when it lives 15 minutes or less, and 12 characters
otherwise, and the code page has "I have a longer code" for the long ones. Now:

| Code | Format |
| ---- | ------ |
| emailed to a user who asked for it on the sign-in page (bound to that browser) | **6 digits** |
| anything else: an admin's "Login Code" link in the admin UI, the CLI's recovery link (`pocket-id one-time-access-token`) | the long 12-character code, whatever its lifetime. These are links, not emails, and not bound to a browser. |

With only a million 6-digit codes:
- **Codes are stored per browser.** Upstream stores a code under the code itself, so two people signing in at the
  same time could get the same code and one would overwrite the other. A 6-digit code is stored under the code and
  its browser's device token together.
- **Wrong codes are capped.** A browser may enter 5 wrong codes, then gets "Too many wrong codes. Request a new
  code". Together with 2 code emails per address every 10 minutes, and upstream's per-IP limit on entering codes
  (5 at once, then 1 every 10 seconds), a code can't be guessed.

| File | Change |
| ---- | ------ |
| `backend/internal/onetimeaccess/numeric_codes.go` | **New.** The storage key (`tokenActorID`), the wrong-code counter (5 per device token per 15 minutes, in memory), and `ploraAdminLoginCodeEmailsDisabled`. |
| `backend/internal/onetimeaccess/service.go` | `generateToken`: 6 digits for a browser-bound code, otherwise 12 characters. `StoreToken` stores under `tokenActorID`. `ExchangeToken`: a 6-digit code needs its device token and counts wrong attempts. `RequestOneTimeAccessEmailAsAdmin` always answers "One-time access is disabled". |
| `backend/internal/onetimeaccess/handler.go` | A 6-character code must be all digits. |
| `backend/internal/onetimeaccess/service_test.go` | Upstream tests adjusted to the new formats and keys, plus tests for two browsers with the same code, the wrong-code cap, and a 6-digit code without its browser. |
| `backend/internal/apperror/error.go`, `constructors.go` | New error `login_code_too_many_attempts` (HTTP 429). |
| `frontend/src/routes/login/alternative/code/+page.svelte` | "I have a longer code" removed. The 6 boxes take digits only, with the number keypad and `autocomplete="one-time-code"`. A long code still works when it comes in the page's link (`/lc/<code>`), and if it fails the 6 boxes show. |
| `frontend/src/lib/components/ui/input-otp/input-otp.svelte` | `inputmode` moved before the passed-in props, so the code page can ask for the number keypad. Other uses keep `text`. |
| `build-scripts/env/app.env.example` | `EMAIL_ONE_TIME_ACCESS_AS_ADMIN_ENABLED=false`, so the admin UI hides its "Send email" button. |

### 6. Sign-up by email code

Upstream's own sign-up (`ALLOW_USER_SIGNUPS=open`) is a separate form. It creates the account before the email is
verified, and deletes it later if nobody confirms it. It stays off here. Instead, an address without an account
gets a code like any other. Entering the code proves the person owns the address, and only then is the account
created.

1. **Code requested for an unknown address.** A 6-digit **sign-up code** is stored and emailed: the same email,
   format, browser binding, 15-minute lifetime and limits as a login code. The response is the same as for a
   registered address, so it still doesn't reveal who is registered.
2. **Code entered.** `POST /api/one-time-access-token/<code>` answers `{"signUpRequired": true, "ticket": "...",
   "email": "..."}` instead of signing in. The ticket is valid 30 minutes and works once.
3. **Name submitted.** `POST /api/one-time-access-signup` with `{ticket, name}` creates the user and signs them in:
   - name: **one word of 2 to 12 English letters** (`A`–`Z`, `a`–`z`). No spaces inside, no digits, accents, other
     scripts or special characters. It is saved trimmed. The server checks this. The page checks it too, and shows
     "One word, 2 to 12 English letters." It is the short name for greetings, banners and email templates. It is
     stored as the **display name**, and first and last name stay empty.
   - email: verified (`emailVerified: true`);
   - username: generated, **10 random lowercase letters** (`a`–`z`, no digits or symbols), for example
     `jylvjzmuhx`. Users never type it.

   If creating the account fails, the ticket is given back, so the user can correct the form and try again.
4. Then the optional passkey step, as for any user without a passkey.

**The name in tokens.** With the `profile` scope, the ID token and userinfo carry the name as `name` and
`display_name`, because upstream's `name` falls back to the display name when first and last name are empty.
`given_name` and `family_name` are empty, and `preferred_username` is the generated username. No change was
needed for that. A real token for a new account read
`"name": "Ravi Kumar", "display_name": "Ravi Kumar", "given_name": "", "family_name": "", "preferred_username": "xcycjkkbws"`.

| File | Change |
| ---- | ------ |
| `backend/internal/onetimeaccess/email_signup.go` | **New.** Sign-up codes (`requestSignUpEmail`), tickets (`signUpTicketFor`, prefix `signup-`, stored as token actors), `CompleteSignUp`, the username generator, and the `UserCreator` interface (upstream's `UserService.CreateUserInternal`, as upstream's sign-up uses it). |
| `backend/internal/onetimeaccess/email_signup_test.go` | **New.** Sign-up end to end, a ticket given back after a failed form, a login code refused as a ticket. |
| `backend/internal/onetimeaccess/actor.go` | `TokenState.SignUpEmail`: set instead of `UserID` for a sign-up code or ticket, and accepted by "consume". |
| `backend/internal/onetimeaccess/service.go` | An unknown address gets a sign-up code instead of nothing. `ExchangeToken` turns a sign-up code into a ticket. |
| `backend/internal/onetimeaccess/handler.go`, `module.go` | The ticket answer, and the route `POST /api/one-time-access-signup` (public, with the code-entry rate limit). |
| `backend/internal/bootstrap/services_bootstrap.go` | Passes the user service to the one-time access module as its `UserCreator`. |
| `frontend/src/lib/utils/plora-login-code.ts` | `exchangeLoginCode` (keeps the ticket in the tab's `sessionStorage`, key `plora-sign-up`), `pendingSignUp`, `completeSignUp`. |
| `frontend/src/routes/login/alternative/code/+page.svelte` | Sends a new address to `/login/register`, keeping `redirect`. |
| `frontend/src/routes/login/register/+page.svelte`, `+page.ts` | **New page**: "How do we call you?", the one-word-name description, the name field (placeholder "e.g. Sunny"), the rule hint, and **Create account**. It then goes to the passkey step and on to `redirect`. Without a pending sign-up, it says the sign-up expired. |

### 7. DM Sans font

Upstream uses Gloock (a serif display font) for headings, the email headings, and the initials on default profile
pictures. Gloock is removed, and DM Sans is used in its place everywhere. All headings (`h1` to `h3`) and card
titles use it too, including those that had the body font upstream. The fonts are served by Pocket ID itself,
because its Content-Security-Policy only allows fonts from its own address (`font-src 'self'`). Both are under the
SIL Open Font License; the license text sits next to each file.

| File | Change |
| ---- | ------ |
| `frontend/static/fonts/DMSans-Variable.woff2`, `DMSans-OFL.txt` | **New.** DM Sans, variable weight, Latin letters only (from `@fontsource-variable/dm-sans` 5.3.0). |
| `frontend/static/fonts/Gloock-Regular.woff` | **Removed.** |
| `frontend/src/app.css` | The `@font-face` for Gloock replaced by one for DM Sans. The theme font `--font-gloock` renamed `--font-heading` (DM Sans, then the system sans-serif). New base rule: `h1`, `h2`, `h3` and `[data-slot='card-title']` use it. |
| 13 pages under `frontend/src/routes`, and `lib/components/header/header.svelte` | The class `font-gloock` renamed `font-heading` (a plain rename: `grep -rl font-gloock frontend/src \| xargs sed -i 's/font-gloock/font-heading/g'`). |
| `email-templates/components/theme.ts` | `fonts.serif` (Gloock, Georgia, ...) replaced by `fonts.heading`: DM Sans, then the system sans-serif. |
| `email-templates/components/base-template.tsx` | The email's `@font-face` loads `<APP_URL>/fonts/DMSans-Variable.woff2`. The app name next to the logo uses `fonts.heading`, weight 600. |
| `email-templates/components/card-header.tsx` | The email title uses `fonts.heading`, weight 700 (Gloock had one weight, 400). |
| `backend/resources/email-templates/*_html.tmpl` | Rebuilt from the above (`pnpm build` in `email-templates`). Only the font lines changed; the text versions are unchanged. |
| `backend/resources/fonts/DMSans-SemiBold.ttf`, `DMSans-OFL.txt` | **New.** DM Sans SemiBold, for the profile picture initials (the image library needs a TrueType file). |
| `backend/resources/fonts/Gloock.ttf` | **Removed.** |
| `backend/internal/utils/image/profile_picture.go` | Loads `fonts/DMSans-SemiBold.ttf`. |

Email clients that don't load web fonts (Gmail among them) show the headings in the system sans-serif instead.

**Rebuilding the email templates.** This machine has no pnpm, so run it in a Node container, then delete the
`node_modules` folders it creates:

```sh
docker run --rm -u 1001:1001 -e HOME=/tmp -e npm_config_cache=/tmp/.npm -v "$PWD":/src -w /src node:24 sh -c \
  'npm i -g --prefix /tmp/pn pnpm@11 >/dev/null && export PATH=/tmp/pn/bin:$PATH &&
   pnpm install --frozen-lockfile --filter pocketid-email-templates && cd email-templates && pnpm build'
rm -rf node_modules email-templates/node_modules
```

### Texts

`frontend/messages/en.json`: new messages, all named `plora_*`, appended at the end. Only English has them; other
languages fall back to English for these texts.

### 8. Required consent scopes per client (2026-11-26)

`OIDC_REQUIRED_SCOPES` defines mandatory scopes for selected clients without changing other apps.
Format: `client-id:openid groups profile email`; separate additional client entries with semicolons.
Requests omitting a required scope and partial
consent approvals are rejected; the server never silently grants deselected information. Browser and device
consent metadata expose the policy, and required permissions are checked, labelled Required and disabled.
Users can cancel the whole sign-in. OpenID remains the implicit baseline requirement for other clients.

Changed source: `backend/internal/common/env_config.go`, `backend/internal/oidc/required_scopes.go`,
`authorization_service.go`, `device_service.go`, `interaction_session_dto.go`, `backend/internal/dto/oidc_dto.go`,
and the frontend scope-list/scope-item components and interaction/device pages. No database schema change.

### 9. Email-first entry from apps (2026-11-26)

OIDC app redirects previously opened `/interaction`, which started WebAuthn directly and bypassed
the customized login page. Anonymous app sign-ins now go through `/login` with the original interaction
preserved. The email form is first and focused; passkey authentication starts only when explicitly selected.
Consent remains an explicit choice, including required scopes. Switching accounts returns to the same email
login page and resumes account selection afterward.

For clients requiring reauthentication, the backend accepts a fresh full login whose trusted authentication
time is later than the interaction creation time. An existing older session still requires a new login; the
existing dedicated reauthentication-token path remains supported. Tests cover fresh, missing, stale and
wrong-user authentication. No database schema change.

Changed source: `frontend/src/routes/interaction/+page.ts`, `+page.svelte`,
`frontend/src/routes/login/+page.svelte`, `frontend/messages/en.json`,
`backend/internal/oidc/authorization_service.go` and `authorization_service_test.go`.

In the git history, the parts of `frontend/src/routes/login/+page.svelte` that belong to this change are in the
commit of change 1: that file's edits for changes 1 and 9 could not be told apart.

### 10. No upstream GitHub workflows (2026-12-01)

Upstream's `.github/workflows/*` (CI, releases, Crowdin, AAGUID updates, ...) and `.github/dependabot.yml` are
deleted: on this fork they would run against upstream's registries and services. The fork's own workflows
(`plora-id-build`, `plora-id-deploy`, `version-check`, `auto-merge`) replace them. The rest of `.github/` (issue
templates, `CODEOWNERS`, `pull_request_template.md`, `svelte-check-matcher.json`, `assets/`) is kept as upstream has it.

### 11. AGENTS.md is plora-id's entry file (2026-12-01, changed 2026-12-04)

`AGENTS.md` holds only the project guidelines' import block and a short note on plora-id. Upstream's text is
moved, unchanged, to `documents/service-application-specific-details/upstream-pocket-id-agent-notes.md`. When an
upstream merge changes `AGENTS.md`, keep ours and carry upstream's edits into that file.

### 12. Package mirror and health check in the Docker build (2026-12-01, health check 2026-12-04)

| File | Change |
| ---- | ------ |
| `docker/Dockerfile` | New optional build argument `PACKAGE_MIRROR`. When it is set, the frontend stage's pnpm install downloads npm packages from `${PACKAGE_MIRROR}/npm-group/` and the backend stage's `go mod download` uses `GOPROXY=${PACKAGE_MIRROR}/go-proxy/,direct` (both Nexus). Unset, nothing changes. See `documents/code-docs/build.md`, section (SEVK). |
| `docker/Dockerfile` | New build argument `GHCR_REGISTRY` (default `ghcr.io`): the registry the frontend stage's `vite-plus` base image is pulled from. CI passes the Nexus docker group (`IMAGE_MIRROR`). See `documents/code-docs/build.md`, section (ATHY). |
| `docker/Dockerfile` | `HEALTHCHECK` timings `--interval=30s --timeout=10s --start-period=120s --retries=3`, the project guidelines' fixed values, instead of upstream's 90s/5s/10s/3 (2026-12-04). See `documents/code-docs/build.md`, section (HZQB). |
| `.dockerignore` | Also leaves out `/build`, `/build-scripts` (its env files hold secrets) and `/documents`. See `documents/code-docs/build.md`, section (GIGN). |
| `.gitignore` | Upstream's file, with the block `(RPMI)` appended: `/build/`, the real env files `build-scripts/env/*.env` (they hold secrets) and `build-scripts/runtime/`. See `documents/code-docs/build.md`, section (RPMI). |

### 13. Upstream's README.md renamed UPSTREAM-README.md (2026-12-01)

`README.md` is the service's own readme (what Plora ID is and how it is run). Upstream's readme is kept, unchanged,
as `UPSTREAM-README.md`; its image links (`.github/assets/...`) still work, as it stays at the root. When an upstream
merge changes `README.md`, git usually follows the rename; otherwise move upstream's edits into `UPSTREAM-README.md`
and keep ours.

### 14. Groups in access tokens (2026-12-04)

Upstream puts the user's groups (`groups`, the group names) only in the ID token and in userinfo. App backends
authorize on the access token they receive, so the JWT access token now carries the same `groups` claim whenever
the `groups` scope was granted. Without that scope it has none; a user in no group gets an empty list.

- **Code grant and device grant:** the claim comes from the user's groups when the user approves the sign-in (the
  authorize or device step), stored with the grant like the ID token's claims. The token endpoint can't read them
  again there: fosite copies the granted scopes onto the token request only when it issues the tokens.
- **Refresh:** every refresh sets it again from the user's groups at that moment, so an app that renews its tokens
  after a group change gets the new groups. A user removed from a client's allowed groups is still refused on
  refresh, as upstream.
- **Removal:** when an access token is generated without the `groups` scope, the claim is dropped
  (`withoutUngrantedGroups`, in the access token strategy), so a stored claim never outlives its scope.
- **Introspection** reports the same `groups` as the access token (its groups when it was issued). **Userinfo** is
  unchanged: it always reads the current groups.
- The admin UI's token preview shows the claim too.

| File | Change |
| ---- | ------ |
| `backend/internal/oidc/access_token_groups.go` | **New.** `applyGroupsToAccessToken`: copies `groups` from the user's claims into the access token claims (`Session.JWTClaims.Extra`). `withoutUngrantedGroups`: drops it when the token has no `groups` scope. `Session.accessTokenGroups` reads it back. |
| `backend/internal/oidc/claims_service.go` | `applyUserClaimsToIDToken` also calls `applyGroupsToAccessToken`. It runs at the authorize and device steps, on every token request (it adds the groups on a refresh, whose scopes are known by then), and for the token preview. |
| `backend/internal/oidc/access_token_scope.go` | The access token strategy wrapper calls `withoutUngrantedGroups` before generating each access token. |
| `backend/internal/oidc/session.go` | `GetExtraClaims` (what introspection adds to its answer) also returns `groups` when the access token has it. |
| `backend/internal/oidc/access_token_groups_test.go` | **New.** Code grant then refresh through the token endpoint: groups in the access token, ID token and introspection, a group added and one removed between refreshes, a user without groups, no claim without the `groups` scope, and a stale claim dropped from a token without that scope. |

No database schema change. Access tokens issued before this change have no `groups` claim until they are refreshed.

## Upgrading Pocket ID

1. Fetch the new upstream release: `git fetch upstream --tags`.
2. On a new branch from `main`, merge the new tag (`git merge v<upstream version>`) and resolve the conflicts. The
   changes above are what has to survive; to see them exactly: `git diff v2.19.3 main -- . ':!documents' ':!build-scripts'`
   (use the upstream tag the fork is currently based on).
3. Check whether upstream now does any of it itself. Pocket ID's next major version (v3, unreleased in
   November 2026) already has its own resend button on the code page, so change 2 may no longer be needed.
4. Update the upstream version at the top of this file, bump `VERSION`, then build and test.
