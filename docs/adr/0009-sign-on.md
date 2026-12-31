# ADR 0009: Sign-on

- Status: accepted. Sign-in with OpenID Connect providers and two-step sign-in are implemented on the server and in the web app. The [recovery link](#a-recovery-link-for-a-lost-way-in) is implemented on the server and in the web app.
- Date: 2026-12-27. Added on 2026-12-29: the recovery link. Added on 2026-12-30: [ending a stolen session](#ending-a-stolen-session) and [known devices](#known-devices). Added on 2026-12-31: [changes that need a fresh sign-in](#changes-that-need-a-fresh-sign-in).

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

- **Connecting an account needs its password**, or a signed-in session with a sign-in from the last hour, for an administrator from the [last five minutes](#changes-that-need-a-fresh-sign-in). An equal email address changes nothing: the person sees the same question, and the answer does not say that an account exists.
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
- If the provider still lets the person through, and its last check is more than an hour ago, the sign-in is refused with `sign_in_not_recent` and the session stays as it is. For an administrator, the same goes for a check that is more than five minutes ago and not after the sign-in of the session: such a sign-in brings nothing, and without a reason the person would try again and again. Nobody else ever needs the five minutes, so their sign-in goes on. A newer check is accepted, because it can bring back the hour.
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
- A running sign-in lasts 10 minutes. A new password, a reset, ending all other sessions ([with one exception](#ending-a-stolen-session)), disconnecting the provider and turning the provider off end it. So does every other sign-in or registration in the same browser.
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

**Changing the methods** needs a recent sign-in, and for an administrator who adds a passkey a [fresh one](#changes-that-need-a-fresh-sign-in). Turning two-step sign-in on ends all other sessions, because they had no second step. The only way to sign in cannot be removed.

A session remembers the passkey or app that finished it, and every one that it adds. Removing one of them ends the session, like disconnecting a provider does. So someone who signed in with a stolen recovery code and added a method of their own loses that session when the owner removes that method. Confirming a new app removes the old one. Sessions of other methods and the session that makes the change go on.

**Removing an unknown method does not prove that its owner is out.** The session that makes a change goes on, even if it removes the method that it began with or added. Someone can add a passkey in one session, sign in with it elsewhere, add a second passkey there, and remove the first one in the first session. Removing the second passkey then ends no session, and `ended_sessions` is `0`. Whoever finds a method that they do not know should therefore end all their other sessions too (`DELETE /me/sessions`).

### Requiring it in an organization

An owner can require two-step sign-in. No other role can, and no key. Changing it needs a recent sign-in, because turning it off opens the organization to members without a second step.

- From then on, a session of a member without it gets `403` `two_step_required` for everything in this organization, except for leaving it. The check is in the authorizer, so it covers every route, and it reads the state at each request.
- **API keys, S3 access keys and signed links keep working**, also those of members without it. They have their own limits, and builds must not stop because of a setting for people.
- The owner must use it too, and confirms the list of members that would be shut out. If the list changed meanwhile, nothing is saved.
- Who is a member of such an organization cannot turn off their last method.
- Those who may manage members see whether each member uses it. No one in the organization sees which method.

### Locked out

An instance administrator can reset the two-step sign-in of an account: `DELETE /admin/accounts/{account_id}/two-step`. That removes every method, ends every session and is in the audit log, like the look-up of the account by its address. It needs a sign-in from the [last five minutes](#changes-that-need-a-fresh-sign-in). The password stays, so an administrator cannot enter the account that way. Administrators cannot reset their own account (`403` `self_reset`): they change their methods in their own settings. Someone with access to the database can do the same with `reset_two_step`.

The person sees the reset in their own settings for 30 days. The notice hides only while two-step sign-in is on, and comes back when it is turned off: otherwise someone who knows the password could remove it by adding a method and removing it again. The web app opens that page by itself only for a notice that is newer than the last one it showed (`notice_pending`). For this it sends the time of the newest notice that it drew (`POST /me/two-step/notices/seen`), so one that arrives meanwhile is not lost. This removes no notice from the page.

### Changes that need a fresh sign-in

Added on 2026-12-31. Someone who copied the session cookie of an administrator could make their own account an administrator during the hour after the sign-in, and then take the right away from the owner. A new password did not undo that. So these need a sign-in from the last **five minutes**:

| Change | Who |
| --- | --- |
| Making an account an [administrator](0004-tenancy-and-authz.md#invitations-to-the-instance-and-its-administrators), and stopping that | Administrators |
| Creating a [recovery link](#a-recovery-link-for-a-lost-way-in) | Administrators |
| Adding, changing or removing a sign-in provider of the instance | Administrators |
| Resetting the [two-step sign-in](#locked-out) of a person | Administrators |
| Changing [how long the log of the instance is kept](0004-tenancy-and-authz.md#how-long-events-are-kept) | Administrators |
| Releasing a [legal hold](0007-content-moderation.md#cases-and-decisions) | Administrators |
| How to sign in to the own account: beginning to add a passkey or an authenticator app, removing one, new recovery codes, connecting and disconnecting a provider, setting a password without the current one | Administrators. For everyone else the hour counts |

- **The recovery link and the new ways to sign in are there because they lead around the first rule.** With a link, a thief enters the account of a second administrator. With a passkey of their own on the stolen account, they sign in themselves, and that sign-in is fresh. Both worked in a test before they had the limit.
- **A sign-in provider leads around it too.** Whoever controls a provider can sign in to every account that is connected to it. A thief could replace the provider of the instance with their own under the same name, and wait until the owner connects it. Removing a provider also locks out the administrators who sign in only there.
- **Two-step sign-in is there because it protects against somebody who knows the password.** With the hour, an old cookie and the password were enough to remove the app and then sign in without a second step. With the cookie alone, a thief could add their own app and lock the owner out.
- **How long the log is kept is there for another reason:** a shorter time deletes evidence, and nothing brings it back.
- **So does releasing a legal hold.** If the retention time of the file is over, Parcel deletes the file within a minute. A hold is often there because of a legal duty, and it is released rarely, so signing in again costs little. The other decisions about a case keep the hour. Dismissing is daily work in the queue, a case on hold cannot be dismissed, and its history stays for 30 days. Dismissing a case whose file the owner has already deleted does delete the kept file, so evidence that must stay needs a hold.
- **Stopping an administrator needs it too.** Otherwise a thief could first remove everyone who can stop them. Another administrator can still end the stolen session at once: `DELETE /admin/accounts/{account_id}/sessions` needs the hour only, and so does cancelling a recovery link.
- **Why five minutes.** That is enough to sign in with a second step, go back to the page, read the confirmation and press the button. One minute is not, and it would also refuse people whose provider has a clock that is a little behind, because `auth_time` comes from that clock. With 15 minutes, a cookie could be used three times as long, and nobody needs that time.
- The rest under `/admin/` keeps the hour. Asking every five minutes for reading would teach people to sign in without looking.
- The answer is `403` `recent_sign_in_required`, as for the hour. `sign_in_max_age_minutes` in it is 60 or 5, so a client can say which limit counts. The limit is checked before the `Idempotency-Key`, so the same request works after signing in again.
- Adding a passkey or an app is checked when it begins. The end of it needs the challenge or the key that only this session got, so a person who takes their time at the prompt is not refused.
- **The server and the database need the same time.** For a password or a passkey, the database writes when the sign-in was, and the server compares that with its own clock. A database that is some minutes ahead makes the five minutes longer, and one that is more than five minutes behind makes every sign-in too old. This matters only when the two run on different machines, and the [guide](../self-hosting/single-node.md#when-a-sign-in-does-not-count) says so.

**A provider that does not ask again gives no fresh sign-in.** The person gets `sign_in_not_recent`, and the web app names the provider and what to do: sign out there and try again, or use the password or a passkey, if the account has one. An administrator without both has to sign out at the provider. If that does not help either, another administrator can make the change.

### A recovery link for a lost way in

Added on 2026-12-29. The reset refuses an account whose only way in is a passkey (`409` `last_sign_in_method`), because it would leave no way in at all. If that passkey is lost, the account needs a new way in. The same goes for a forgotten password.

An instance administrator with a sign-in from the last five minutes creates a link for the account: `POST /admin/accounts/{account_id}/recovery-link`. The answer has the link once, and the administrator hands it over. Parcel sends no email.

| Rule | Detail |
| --- | --- |
| Works once | Of several requests at the same moment, one succeeds |
| Ends after 24 hours | Or before: with a new link, with `DELETE` on the same path, and when the person changes the password. `expires_at` in the answer has the time, and no other field gives the 24 hours as a number |
| Works only while its creator is an administrator | A creator who is disabled stops the link. When the creator stops being an administrator, it [ends for good](0004-tenancy-and-authz.md#invitations-to-the-instance-and-its-administrators) |
| Ends with a new password of its creator | Also when a recovery link sets that password. Otherwise links that somebody made with a stolen session would outlive the new password, and nothing lists open links. A link created at the same moment as the password change can survive it, a gap that the [threat model](../security/threat-model.md) records |
| Not for yourself | `403` `self_recovery`. The database refuses it too |
| Not for a disabled account | `409` `account_disabled`. A link from before does not work while the account is disabled |
| Not for an account that only a provider opens | `409` `provider_sign_in`, see below |

**Using the link** sets a new password. It also does what a reset does, because the lost passkey may have been the second step: every method, every session and every running sign-in of the account ends. It opens no session. The person signs in with the new password and sees a notice for 30 days, as after a reset: `reset_at`, with `recovery_link` in `reset_by`. An account without two-step sign-in gets it too, so the notice must not say that methods were removed. API keys, S3 keys and connected providers stay, as after a new password.

**An account that signs in with a provider only gets no link.** It has no password, and at least one connected provider that is on. The provider decides who the person is, so it also gives a lost sign-in back. A password would be a second way in that the provider does not know about. If such a person lost the second step, the reset is enough. When every connected provider is off, nothing else opens the account, and a link is allowed. It stops working while one of them is on again. A password that a link set before that stays.

**The token** has 256 random bits and stands in the fragment of the address, so no server and no proxy logs it. Its first 16 characters find the row. The database has those and a SHA-256 hash of the whole token, which is compared in constant time. Both public requests are limited for each client address, together with sign-in.

**The recovery page does not know whose link it is.** `POST /auth/recovery-links/check` says only whether a link works. It names no account, and every link that does not work gets the same `404` `recovery_link_invalid`, whatever the reason. Otherwise a link that was found or guessed would tell whose account it opens.

**The administrator sees only a link that works.** `recovery_link_expires_at` of the account is null when there is no link, and also while a link cannot work, because the account is disabled, because of its creator, or because only a provider opens the account now. `DELETE` cancels such a link too, so it does not come back when the account is enabled again. What became of a link is in the [audit log of the instance](0004-tenancy-and-authz.md#the-log-of-the-instance):

| Event | When |
| --- | --- |
| `account.recovery_link_create` | Created. `replaced` says whether it cancelled another link |
| `account.recovery_link_use` | Used, with the administrator who created it and the methods that were removed |
| `account.recovery_link_revoke` | Cancelled by an administrator, or by the person with a new password |
| `account.recovery_link_expire` | Not used in time. Recorded by the cleanup, or earlier by a new link or a new password |

**The owner can replace a password that a link set.** An account with a password and a provider can get a link. If somebody else uses it, the owner still gets in with the provider, but does not know the new password. So `POST /me/password` takes a new password without the current one, as for an account without a password: it needs a sign-in during the last hour, for an administrator during the [last five minutes](#changes-that-need-a-fresh-sign-in), ends every other session, and is in the audit log with `replaced_recovery_link_password`. This ends with the first sign-in with the password, or after 7 days. `password_from_recovery_link` in `GET /me` says whether it applies.

There is no check of how the session signed in, because none is needed. Using a link ends every session, and the first sign-in with the password ends this rule in the same transaction. So a session that exists while the rule applies signed in another way. The password can be replaced and not removed, as everywhere else in Parcel. If somebody has already signed in with the password, the owner needs a new link.

**With a link, an administrator can enter the account.** With a reset they cannot. This is the price of a way back that needs no email. The audit log names the administrator who created a link that was used, and the address it was used from. The owner of the account notices too: their password and their sessions stop working.

### Ending a stolen session

Added on 2026-12-30. Someone with an old stolen session could end every other session in a loop, and with them each session that the owner opened. The owner needs a session to end the stolen one or to change the password, so a person who clicks never got the thief out. There are now two ways.

**At sign-in.** With `end_other_sessions`, a sign-in ends every other session of the account in the transaction that opens the new one. No request of the thief can get between the two. The thief cannot do the same, because a sign-in needs more than a copied cookie.

| Way in | Where the choice is made |
| --- | --- |
| Password | `POST /auth/login` |
| Passkey alone | `POST /auth/attempt/passkey`, with the answer of the device |
| Provider | `POST /auth/providers/{provider_id}/start` |
| Connecting a provider with the password | There, or in `POST /auth/attempt/connect` |
| Second step | The choice of the first step holds. A passkey as the second step can also bring it |

- It is off unless the request has it. People use several devices, so a sign-in must not sign them out elsewhere unasked.
- **Only a complete sign-in ends sessions.** The server keeps the choice with the running sign-in until the second step is done. So with two-step sign-in, someone who knows only the password cannot sign the owner out.
- **`DELETE /me/sessions` leaves a running sign-in with this choice alone.** Otherwise the loop of the thief would stop every sign-in between the password and the second step. The exemption is limited: such a sign-in still needs the second step, it ends 10 minutes after it began, and a complete sign-in of the owner with the choice stops it. A new password, a reset and an administrator who ends the sessions stop it too.
- Such a sign-in ends every other running sign-in that waits for its second step. One of two at the same moment stays signed in: the later one, or with a second step the one that finishes first.
- The audit log has `account.sessions_end` with `at_sign_in` and the number of sessions, next to `account.login`.

**By an administrator.** `DELETE /admin/accounts/{account_id}/sessions` ends every session of a person and every sign-in that waits for its second step.

- It needs a sign-in from the last hour, and not from the last five minutes, so that an administrator can stop a thief at once.
- Administrators cannot use it for their own account (`403` `self_sessions`). They have `DELETE /me/sessions`, and the choice at sign-in.
- The audit log has `account.sessions_revoke` with the administrator and the number of sessions.
- The person sees it for 30 days: `sessions_ended_at` in `GET /me/two-step`, which also counts for `notice_pending`. It is not part of `reset_at`, because no way to sign in changed, and it shows while two-step sign-in is on.

**Both end sessions only, and no keys.** API keys, S3 keys, keys of service accounts and signed URLs go on working, because a build must not stop when a browser is signed out. A key is revoked by itself. A service account has no sessions, so its ID answers `404`. The password, passkeys, authenticator app, connected providers and an open recovery link stay too. Whoever added one of them with the stolen session still has it, so the owner should look at them after the sign-in.

### Known devices

Added on 2026-12-30. Sign-in with a password was limited to 10 tries a minute for each account, no matter who tried. Someone who knew the email address of an owner could use up these tries from many addresses, and the right password got `429`. Parcel now uses [device cookies](https://owasp.org/www-community/Slow_Down_Online_Guessing_Attacks_with_Device_Cookies), a pattern of OWASP.

A complete sign-in, in any way, gives the browser a cookie that makes it a known device of this account. When it signs in with a password, also in the connect step, its tries count on their own.

| Tries with a password | Limit |
| --- | --- |
| With the cookie of this account | 10 for each cookie, and one more every 6 minutes. 60 a minute for all known devices at one client address. 30 a minute for all known devices of the account together |
| Without it, or above one of these limits | 10 a minute for each client address, and 10 a minute for each account |

- **The cookie is no way in.** The password and the second step are needed as before. Someone who copies it can try 10 passwords, and then 10 an hour.
- **What is in it:** a random ID, the time when the password was set, the time when the cookie ends, and a signature over these and the email address. It does not show the address. It is `HttpOnly` and `SameSite=Lax`, has the `__Host-` prefix on HTTPS, and lasts a year from the last sign-in.
- **Every sign-in gives a new cookie with new tries.** The limit for all known devices together exists because of that: otherwise people could sign in to their own account without end, and each time costs a password hash. It is higher than the limit of one cookie, so one copied cookie cannot use it up.
- **A known device above its limit counts like any other browser.** It is not refused for that alone.
- **The strict limit of the client address does not count for a known device.** Someone in the same network who only sends wrong passwords cannot keep it out.
- **Known devices at one address have a higher limit together.** Every check of a password costs a hash, and only a few run at the same time. Without this limit, one address with many accounts could make everyone else wait. Two or more accounts of a neighbour can use it up. Above it, a known device counts like any other browser there.
- **The second step does not count the address either.** The two routes for a passkey and the one for a code allow 10 tries a minute for each sign-in that waits, by the hash of its cookie. Such a sign-in needs the right password or provider first, and wrong codes of an authenticator app make the account wait. Requests without this cookie count for the address.
- **A new password ends every device cookie of the account.** The browser that set it gets a new one, also after a recovery link, because the person signs in there next.
- An account without a password gets no cookie, because there is nothing to guess.

**Ending sessions does not end device cookies**, neither with `DELETE /me/sessions`, nor at sign-in, nor by an administrator. Someone with a stolen session can end all others. If that also made every device unknown, a flood of wrong passwords would keep the owner out again. The same goes for an administrator: the owner has to sign in right after that. A device cookie that was copied with the session opens nothing, and a new password ends it.

### Two things at the same moment

Every change locks the provider first, then the account, then connections, running sign-ins and sessions, and last the set-ups of new methods. A recovery link belongs to its account and comes after it. Several accounts are locked in the order of their IDs. A sign-in checks again under this lock what it checked before: the provider is on and connected, the password is the same, the passkey is still there. A change of the methods locks its own session, and stops if that has ended. So it either ends before a change and loses its session with the others, or it sees the change and stops.

A sign-in that ends other sessions takes the account for itself, so other sign-ins and changes of this account wait for it. It locks all sessions that it ends in the order of their IDs. One of them can belong to another account: the session that the browser had before.

## Alternatives

| Option | Why not |
| --- | --- |
| Join accounts with the same verified email address | Any provider, or anyone who controls a mailbox for a moment, could open existing accounts. The administrator of an instance could add a provider and enter every account |
| Keep `state` and `nonce` in the database | Works, but then a copy of the database is enough to use a running sign-in |
| Keep them only in a signed cookie | An answer could be used more than once |
| Read the email address from the UserInfo endpoint | One more request with an access token that Parcel does not need otherwise. See the consequences |
| Accept a provider as the second step | Few providers say reliably how they checked a person. An organization that requires two steps would depend on the settings of someone else |
| Codes by SMS or email | Parcel sends no messages, and phone numbers can be taken over |
| Send the recovery link by email | Parcel sends no messages. Whoever reads the mailbox could take the account |
| Never let a passkey be the only way in | It would force a password or a provider on people who chose neither, and a forgotten password would still need a way back |
| Ask for a recent sign-in before a session can end others | A session stolen within the last hour could still do it, and someone who lost a phone would have to sign in again before they can sign it out |
| End all other sessions at every sign-in | People use several devices at once |
| Ask for a fresh sign-in only before making an administrator | A recovery link, a passkey or a sign-in provider of the thief leads around it, see [above](#changes-that-need-a-fresh-sign-in) |
| Tell the server at the start of a sign-in which limit it is for | One more value to keep with every running sign-in. Comparing with the session gives the same answer |
| "Remember this device" | A second secret in the browser that skips the second step. Not needed yet. The [device cookie](#known-devices) skips nothing |
| Limit wrong passwords for each address only | Someone with many addresses could guess the password of one account without a limit |
| Slow down instead of refusing | Every waiting request holds a connection, and the owner waits behind the wrong passwords |
| Let a browser through that still has a session | People sign in because their session ended |
| Keep device cookies in the database | They could be listed and ended one by one. But it is one more table that holds nothing except extra tries |
| Stop the API keys of members without two-step sign-in | It would break builds without protecting the account. Owners can revoke the keys |
| SAML | Much larger attack surface. Most providers that speak SAML also speak OpenID Connect |

## Consequences

- A stranger with the same email address gets nowhere, and people who have both a password and a provider answer one question once.
- **Some providers cannot be used yet:** those that leave `email_verified` out of the ID token, or put the email address only in the UserInfo answer. A connected account would work, but nobody can connect one. An option for each provider could solve this later.
- Where registration is open, someone can create a password account with an address that is not theirs. The real owner of the address can then not register with a provider. They are not at risk, but they need the operator.
- With a provider that keeps people signed in and has never sent `auth_time`, "a recent sign-in" says less than with a password: someone at an unlocked computer gets it with one click.
- A provider that stops sending `auth_time` gives no recent sign-in any more. People who have no password then cannot manage the instance until it sends the time again.
- Google sends `auth_time` only for [verified apps that turn it on](https://developers.google.com/identity/siwg/security-bundle), and does not check a person again on request. With the claim on, someone who signed in to Google more than an hour ago has to sign out there first, or use the password or a passkey. For the [changes that need a fresh sign-in](#changes-that-need-a-fresh-sign-in), that begins after five minutes.
- With a provider that has never sent `auth_time`, every sign-in counts as fresh. Someone who has only the cookie of Parcel still cannot sign in there.
- Passwords cannot be turned off yet.
- A browser that is new to the account, or was not used for a year, is still refused while wrong passwords for this account arrive from many addresses. The person needs a known device, a passkey, a provider or a recovery link.
- A browser that signed in before the update to this version is known only after its next sign-in. An open session gives it no device cookie.
- A browser remembers one account: the last one that signed in. Someone with two accounts in one browser is protected for that one only.
- Another host name in `PARCEL_PUBLIC_URL` makes every passkey useless. People then need their password or provider with a code of the app or a recovery code. Who had only a passkey cannot sign in until the old name is back, or needs a recovery link.
- Without the old `PARCEL_SECRET_KEY`, authenticator apps stop working. Passkeys and recovery codes do not depend on it. Device cookies end too, and the next sign-in gives a new one.
- When the provider is down, people without a password cannot sign in. The page of a provider says how many that are.

## Evidence

`identity/openid` checks the protocol against a provider that lies on purpose, and Google's settings. `httpapi` checks the rules above through the API, and `TestSignInWithDex` a complete sign-in with [Dex](https://dexidp.io), a provider that other people wrote. Passkeys were tested with a device in software that lies on purpose, and by hand in Chromium 154 with its virtual authenticator. No real key or phone was used. The [threat model](../security/threat-model.md#3-credential-compromise) lists the tests. No real Google account was used.
