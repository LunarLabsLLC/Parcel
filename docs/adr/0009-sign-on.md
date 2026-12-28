# ADR 0009: Sign-on

- Status: accepted. Sign-in with OpenID Connect providers is implemented on the server. The pages of the web app and two-step sign-in are not built yet.
- Date: 2026-12-27

## Context

Teams already have accounts at Google, Keycloak, Authentik or another provider, and want to use them for Parcel. The [product requirements](../architecture/prd.md) ask for OIDC with PKCE against two different providers, and that accounts are never joined by email address alone.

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
- **An address with look-alike letters is refused** where Parcel saves one: at registration, for invitations and from a provider. It must be in the Unicode form [NFKC](https://www.unicode.org/reports/tr15/), and no letter may turn into an ASCII one in lower case. Otherwise an address with the Kelvin sign (U+212A) in place of the `k` would become the address of another person. Replacing such letters would cause exactly that collision, so Parcel refuses them. Letters that stay different, such as a Cyrillic а, are allowed and make a different address. Characters that nobody can see, such as a soft hyphen or a zero-width space, are refused too.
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
- A browser that has a session already asks for a check during the last minute. A first sign-in accepts any age, so nobody types a password more often than their provider wants.
- If the provider still lets the person through, the sign-in is refused with `sign_in_not_recent` and the session stays as it is.
- A time that cannot be right, such as one in the future, counts as long ago.
- **A provider that has sent `auth_time` once must always send it.** Both requests go through the browser, where the person can delete them. So a sign-in without the time then counts as long ago.
- If a provider has never sent it, the moment of the sign-in counts. Otherwise people who only have such a provider could never set a password or manage the instance.

**Two things at the same moment.** Every change locks the provider first, then the account, then connections and sessions. So a sign-in that is running either ends before a provider is turned off, removed or disconnected, and loses its session with the others, or it sees the change and stops.

Parcel does not sign people out at the provider, and does not notice when an account is disabled there. The session ends at the latest after `PARCEL_SESSION_TTL`, or after a week without use.

## Alternatives

| Option | Why not |
| --- | --- |
| Join accounts with the same verified email address | Any provider, or anyone who controls a mailbox for a moment, could open existing accounts. The administrator of an instance could add a provider and enter every account |
| Keep `state` and `nonce` in the database | Works, but then a copy of the database is enough to use a running sign-in |
| Keep them only in a signed cookie | An answer could be used more than once |
| Read the email address from the UserInfo endpoint | One more request with an access token that Parcel does not need otherwise. See the consequences |
| SAML | Much larger attack surface. Most providers that speak SAML also speak OpenID Connect |

## Consequences

- A stranger with the same email address gets nowhere, and people who have both a password and a provider answer one question once.
- **Some providers cannot be used yet:** those that leave `email_verified` out of the ID token, or put the email address only in the UserInfo answer. A connected account would work, but nobody can connect one. An option for each provider could solve this later.
- Where registration is open, someone can create a password account with an address that is not theirs. The real owner of the address can then not register with a provider. They are not at risk, but they need the operator.
- With a provider that keeps people signed in and has never sent `auth_time`, "a recent sign-in" says less than with a password: someone at an unlocked computer gets it with one click.
- A provider that stops sending `auth_time` gives no recent sign-in any more. People who have no password then cannot manage the instance until it sends the time again.
- Google sends `auth_time` only for [verified apps that turn it on](https://developers.google.com/identity/siwg/security-bundle), and does not check a person again on request. With the claim on, someone who signed in to Google more than an hour ago has to sign out there first.
- Passwords cannot be turned off yet.
- When the provider is down, people without a password cannot sign in. The page of a provider says how many that are.

## Evidence

`identity/openid` checks the protocol against a provider that lies on purpose, and Google's settings. `httpapi` checks the rules above through the API, and `TestSignInWithDex` a complete sign-in with [Dex](https://dexidp.io), a provider that other people wrote. The [threat model](../security/threat-model.md#3-credential-compromise) lists the tests. No real Google account was used.
