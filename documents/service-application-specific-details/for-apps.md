# plora-id: for apps

How apps and backends use Plora ID. Back to the [details index](service-application-specific-details-root.md).

- **OIDC issuer:** `https://id.plora.pro`. Discovery is at `/.well-known/openid-configuration`.
- **Restricting an app to a group:** in the app's OIDC client settings, restrict it to user groups. A user outside
  them gets "You are not allowed to access this service". Removing a user from the group also stops their saved
  sign-in from being renewed.
- **ID token claims:** `groups` (the group names) and `amr` (`otp` for a code sign-in, `phr` for a passkey). With
  the `profile` scope also `name`: the user's name, a single field. `given_name` and `family_name` are empty for
  accounts created by email code. `preferred_username` is their generated 10-letter username.
- **Accounts:** anyone can create one with their email ([CHANGES.md](../../CHANGES.md), change 6), so an account
  alone grants nothing. Restrict each app to its groups.
- **Required consent:** a client listed in `OIDC_REQUIRED_SCOPES` ([configuration.md](configuration.md)) gets all
  its scopes approved or none.
- **API**, with header `X-API-KEY` (`STATIC_API_KEY`):
  - `POST /api/users`: create a user;
  - `GET /api/users?search=`: find users;
  - `PUT /api/users/{id}/user-groups`: set a user's groups. This replaces the whole list, so read the current
    groups first.
  - Backends can't email users login codes: users request their own on the sign-in page (CHANGES.md, change 5).
