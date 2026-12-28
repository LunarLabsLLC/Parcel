# ADR 0009: Sign-on

- Status: accepted. Sign-in with OpenID Connect providers and two-step sign-in are implemented on the server. The pages of the web app are not built yet.
- Date: 2026-12-27

## Context

Teams already have accounts at Google, Keycloak, Authentik or another provider, and want to use them for Parcel. The [product requirements](../architecture/prd.md) ask for OIDC with PKCE against two different providers, and that accounts are never joined by email address alone. They also ask for a second factor and passkeys, which an organization can require.

A provider is trusted to say who someone is. A mistake here gives a stranger a whole account, so the rules below are stricter than the protocol asks for.

## Decision

Parcel signs people in with OpenID Connect: the authorization code flow with PKCE (`S256`), and a client secret. Other flows are not offered.

### Providers belong to the instance

An instance administrator adds providers under `/admin/authentication`. An organization cannot, because an account can belong to several organizations.

| Kind | Issuer |
| --- | --- |
| `oidc` | Any provider with a discovery document |
| `google` | Always `https://accounts.google.com` |

- GitHub is not a kind. It has no OpenID Connect for signing people in, only OAuth without an ID token.
- A new provider is off. A test reads its discovery document and its keys and checks the client secret. Nobody signs in for that.
- The issuer cannot change later, and exists only once. Accounts are connected to people at that issuer.
- Turning a provider off or removing it ends the sessions that began there, and stops sign-ins that are running. They stay stopped when it is turned on again. It is refused while the administrator who asks has no other way to sign in.
- The client secret is encrypted like the [secrets of S3 keys](../security/threat-model.md#3-credential-compromise) and never returned.
- Every provider has its own redirect address with its ID in it. The ID is given out before the provider is saved, so an administrator can enter the address at the provider first.

### Who is who

**The provider's own identifier of a person, `sub`, decides. The email address never does.**

| The provider reports | Parcel |
| --- | --- |
| A person who is connected to an account | Signs in to that account |
| Someone new with a verified email address | Asks: connect an account, or create one |
| Someone new without a verified address | Refuses |

- **Connecting an account needs its password**, or a signed-in session with a sign-in from the last hour. An equal email address changes nothing: the person sees the same question, and the answer does not say that an account exists.
- **Creating an account** follows the registration rules. With `invite_only`, the person needs an invitation for the address that the provider reports. If an account with this address exists, creating is refused and the person can connect it with its password.
- "Verified" means that `email_verified` in the ID token is `true`. Everything else counts as not verified, also a missing value and the text `"true"`. An account that is connected keeps working when the value changes later, because `sub` decides.
- **An address with look-alike letters is refused** where Parcel saves one: at registration, for invitations and from a provider. It must be in the Unicode form [NFKC](https://www.unicode.org/reports/tr15/), and no letter may turn into an ASCII one in lower case. Otherwise an address with the Kelvin sign (U+212A) in place of the `k` would become the address of another person. Replacing such letters would cause exactly that collision, so Parcel refuses them. Letters that stay different, such as a Cyrillic а, are allowed and make a different address. Characters that nobody can see, such as a soft hyphen or a zero-width space, are refused too. That includes the zero-width joiner and non-joiner (U+200D and U+200C), although Persian and Indian scripts use them in spelling: an address with one before the `@` cannot be used, while a domain works in its `xn--` form.
- An account has at most one connection to each provider, and a person at a provider belongs to at most one account.
- An account made this way has no password. Its owner can set the first one after a recent sign-in.
- The only way to sign in cannot be disconnected.
- A new password leaves the providers connected. `GET /me/providers` has every connected one, also while it is off, so the web app can show them next to the password.

### One sign-in, one browser

```text
Browser               Parcel                          Provider
  │ start ──────────▶ │ stores hash of a secret          │
  │ ◀── cookie ────── │                                  │
  │ ── state, nonce, challenge ────────────────────────▶ │
  │ ◀── code, state ──────────────────────────────────── │
  │ callback ───────▶ │ checks state against the cookie  │
  │                   │ ── code, verifier, secret ─────▶ │
  │                   │ ◀── ID token ─────────────────── │
  │ ◀── session ───── │ checks the token, finds the account
```

- Starting a sign-in creates one random secret. The browser keeps it in a cookie that scripts cannot read, and the database keeps its hash. `state`, `nonce` and the PKCE verifier are derived from it with HMAC. So all three fail in another browser, and someone who reads the database cannot finish a sign-in.
- It works once, at the provider it began at, for 10 minutes. When the person has to connect an account, the secret changes.
- The answer of the provider is checked with `iss` too ([RFC 9207](https://www.rfc-editor.org/rfc/rfc9207)), so one provider cannot pass on an answer of another.
- The ID token must have a signature by a published key, and this issuer, this client, this nonce and an expiry in the future. Only signatures with a public key are accepted, never `HS256` or `none`.
- The names of claims are read exactly. A token with `SUB` next to `sub` is refused, because some readers would take the second one.
- Discovery documents are kept for 10 minutes. Keys are read again when a token names an unknown one, so a provider can change its keys at any time. A key that a provider withdraws stops working after 10 minutes at the latest.
- Whatever the provider answers, the callback redirects to one of two fixed pages of the web app, which asks the server for the outcome. No code, token or reason stands in that address.

### Addresses

Discovery, keys and tokens are read with the [client for outside addresses](../security/threat-model.md#7-server-side-request-forgery): public addresses with HTTPS only, no redirects. A provider in your own network needs an entry in `PARCEL_OIDC_PRIVATE_ORIGINS`. Only the operator can set it, not an instance administrator.

### Sessions

A sign-in at a provider opens the same session as a password does. The session remembers its provider, so that turning the provider off ends it.

**A recent sign-in** is one where the provider checked the person during the last hour, not one where it let a remembered person through:

- Parcel sends `max_age` with every sign-in, and asks for `auth_time` as an essential claim, because Google [needs that](https://developers.google.com/identity/openid-connect/reference). [The standard](https://openid.net/specs/openid-connect-core-1_0.html#IDToken) then requires `auth_time` in the ID token: when the provider last checked the person. That time counts, not the start of the session.
- It asks every time, not only when a recent sign-in is needed: every sign-in opens a session that may count as recent, also the first one, and a provider can only be held to a time that Parcel always asks for.
- A browser that has a session already asks for a check during the last minute. A first sign-in accepts any age, so nobody types a password more often than their provider wants.
- If the provider still lets the person through, the sign-in is refused with `sign_in_not_recent` and the session stays as it is.
- Someone who creates an account keeps this time, so a remembered person cannot set its first password. Connecting an account with its password counts as checked at that moment.
- A second step does not make a sign-in recent. The time of the provider goes with the person through that step.
- A time that cannot be right, such as one in the future, counts as long ago.
- **A provider that has sent `auth_time` once must always send it.** Both requests go through the browser, where the person can delete them. So a sign-in without the time then counts as long ago.
- If a provider has never sent it, the moment of the sign-in counts. Otherwise people who only have such a provider could never set a password or manage the instance.

Parcel does not sign people out at the provider, and does not notice when an account is disabled there. The session ends at the latest after `PARCEL_SESSION_TTL`, or after a week without use.

### Two-step sign-in

A person can add an authenticator app and passkeys. The first one turns two-step sign-in on and brings ten recovery codes.

| First step | Second step |
| --- | --- |
| Password | Authenticator app, passkey or recovery code |
| Provider | The same. Parcel does not rely on a second step at the provider, because it cannot check that there was one |
| Passkey | None. The device holds the key and checks the person, so a passkey alone is a complete sign-in |

- **One place decides.** Every way in ends in the same function. It locks the account, and opens no session while the second step is missing. An invitation and a new connection to a provider wait for it too.
- `POST /auth/login` then answers `401` `second_step_required` and sets the cookie of a running sign-in, as for a provider. `GET /auth/attempt` names the methods. The web app shows the step at `/login/continue`.
- A running sign-in lasts 10 minutes. A new password, a reset, ending all other sessions, disconnecting the provider and turning the provider off end it. So does every other sign-in or registration in the same browser.
- Whether an account is disabled is told only after the second step.

**Authenticator apps** use [TOTP](https://www.rfc-editor.org/rfc/rfc6238) with six digits and 30 seconds. An account has one app, and confirming a new one replaces it.

- A code works once, also the one that finished the set-up. A code of the period before or after is accepted, because clocks differ.
- After five wrong codes in a row the account waits for 30 seconds. Every further wrong code doubles that, up to a day. This counts for the account, whatever the address. Only a right code of the app ends it.
- Each wait is in the audit log and in the log of the server, and the owner sees the last one of 30 days with its address. Whoever enters wrong codes already knows the password.
- Recovery codes and passkeys work meanwhile. So someone who knows only the password cannot lock the owner out.
- The key is encrypted like the client secrets of providers.

**Recovery codes** have 80 random bits, such as `4f7k-29pd-x8m2-qq41`. Each works once. The database has only their hashes. New codes end the old ones.

**Passkeys** follow [WebAuthn](https://www.w3.org/TR/webauthn-3/).

- The device must check the person, with a fingerprint, a face or a PIN. Parcel does not ask which device it is.
- A passkey belongs to the host name in `PARCEL_PUBLIC_URL`. It needs `https` or `localhost`, and a name that is not an IP address. Elsewhere passkeys are not offered.
- Parcel stores that host name with each passkey. One of another host name is no way to sign in and no second step, but it still counts as two-step sign-in. So a new host name neither turns the second step off nor lets a person remove their last way in that works.
- A challenge works once, for five minutes, and in one browser.
- Some devices count how often a passkey was used. If the count does not go up, someone may have copied the passkey: it is refused, and the log says so.

**Changing the methods** needs a recent sign-in. Turning two-step sign-in on ends all other sessions, because they had no second step. The only way to sign in cannot be removed.

A session remembers the passkey or app that finished it, and every one that it adds. Removing one of them ends the session, like disconnecting a provider does. So someone who signed in with a stolen recovery code and added a method of their own loses that session when the owner removes that method. Confirming a new app removes the old one. Sessions of other methods and the session that makes the change go on.

**Removing an unknown method does not prove that its owner is out.** The session that makes a change goes on, even if it removes the method that it began with or added. Someone with two sessions can add a passkey in each, and remove the first passkey in the session that added it. No method of the account points to that session any more: removing the second passkey ends no session, and `ended_sessions` is `0`. Whoever finds a method that they do not know should therefore end all their other sessions too (`DELETE /me/sessions`).

### Requiring it in an organization

An owner can require two-step sign-in. No other role can, and no key. Changing it needs a recent sign-in, because turning it off opens the organization to members without a second step.

- From then on, a session of a member without it gets `403` `two_step_required` for everything in this organization, except for leaving it. The check is in the authorizer, so it covers every route, and it reads the state at each request.
- **API keys, S3 access keys and signed links keep working**, also those of members without it. They have their own limits, and builds must not stop because of a setting for people.
- The owner must use it too, and confirms the list of members that would be shut out. If the list changed meanwhile, nothing is saved.
- Who is a member of such an organization cannot turn off their last method.
- Those who may manage members see whether each member uses it. No one in the organization sees which method.

### Locked out

An instance administrator can reset the two-step sign-in of an account: `DELETE /admin/accounts/{account_id}/two-step`. That removes every method, ends every session and is in the audit log, like the look-up of the account by its address. The password stays, so an administrator cannot enter the account that way. Administrators cannot reset their own account (`403` `self_reset`): they change their methods in their own settings. Someone with access to the database can do the same with `reset_two_step`.

The person sees the reset in their own settings for 30 days. The notice hides only while two-step sign-in is on, and comes back when it is turned off: otherwise someone who knows the password could remove it by adding a method and removing it again. The web app opens that page by itself only for a notice that is newer than the last one it showed (`notice_pending`). For this it sends the time of the newest notice that it drew (`POST /me/two-step/notices/seen`), so one that arrives meanwhile is not lost. This removes no notice from the page.

### Two things at the same moment

Every change locks the provider first, then the account, then connections, running sign-ins and sessions, and last the set-ups of new methods. Several accounts are locked in the order of their IDs. A sign-in checks again under this lock what it checked before: the provider is on and connected, the password is the same, the passkey is still there. A change of the methods locks its own session, and stops if that has ended. So it either ends before a change and loses its session with the others, or it sees the change and stops.

## Alternatives

| Option | Why not |
| --- | --- |
| Join accounts with the same verified email address | Any provider, or anyone who controls a mailbox for a moment, could open existing accounts. The administrator of an instance could add a provider and enter every account |
| Keep `state` and `nonce` in the database | Works, but then a copy of the database is enough to use a running sign-in |
| Keep them only in a signed cookie | An answer could be used more than once |
| Read the email address from the UserInfo endpoint | One more request with an access token that Parcel does not need otherwise. See the consequences |
| Accept a provider as the second step | Few providers say reliably how they checked a person. An organization that requires two steps would depend on the settings of someone else |
| Codes by SMS or email | Parcel sends no messages, and phone numbers can be taken over |
| "Remember this device" | A second secret in the browser that skips the second step. Not needed yet |
| Stop the API keys of members without two-step sign-in | It would break builds without protecting the account. Owners can revoke the keys |
| SAML | Much larger attack surface. Most providers that speak SAML also speak OpenID Connect |

## Consequences

- A stranger with the same email address gets nowhere, and people who have both a password and a provider answer one question once.
- **Some providers cannot be used yet:** those that leave `email_verified` out of the ID token, or put the email address only in the UserInfo answer. A connected account would work, but nobody can connect one. An option for each provider could solve this later.
- Where registration is open, someone can create a password account with an address that is not theirs. The real owner of the address can then not register with a provider. They are not at risk, but they need the operator.
- With a provider that keeps people signed in and has never sent `auth_time`, "a recent sign-in" says less than with a password: someone at an unlocked computer gets it with one click.
- A provider that stops sending `auth_time` gives no recent sign-in any more. People who have no password then cannot manage the instance until it sends the time again.
- Google sends `auth_time` only for [verified apps that turn it on](https://developers.google.com/identity/siwg/security-bundle), and does not check a person again on request. With the claim on, someone who signed in to Google more than an hour ago has to sign out there first.
- Passwords cannot be turned off yet.
- Another host name in `PARCEL_PUBLIC_URL` makes every passkey useless. People then need their password or provider with a code of the app or a recovery code. Who had only a passkey cannot sign in until the old name is back.
- Without the old `PARCEL_SECRET_KEY`, authenticator apps stop working. Passkeys and recovery codes do not depend on it.
- When the provider is down, people without a password cannot sign in. The page of a provider says how many that are.

## Evidence

`identity/openid` checks the protocol against a provider that lies on purpose, and Google's settings. `httpapi` checks the rules above through the API, and `TestSignInWithDex` a complete sign-in with [Dex](https://dexidp.io), a provider that other people wrote. Passkeys were tested with a device in software that lies on purpose, and by hand in Chromium 154 with its virtual authenticator. No real key or phone was used. The [threat model](../security/threat-model.md#3-credential-compromise) lists the tests. No real Google account was used.
