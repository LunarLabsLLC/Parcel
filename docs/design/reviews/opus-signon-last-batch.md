# Review of the last sign-on batch

- Date: 2026-12-28 (UTC)
- Reviewer: Claude Opus 5.6, independent of the implementation
- Reviewed: `feat/sign-on`, `1ec1b5a..d61627a`: the fixes of S8 and N25 to N30, and `DELETE /me/sessions`
- Compared with: [final delta review](opus-signon-final-delta.md), [ADR 0009](../../adr/0009-sign-on.md), the [threat model](../../security/threat-model.md)

**Verdict: GO for merging. No must-fix, 1 should-fix, 5 notes. Take S9 before the merge.**

- **"0 deadlocks and no 500" is not true yet.** S8 is closed. N27 is closed only for people who already use two-step sign-in. When someone adds their first method, turning their provider off still fails (S9). The fix is one statement, and I tried it.
- `DELETE /me/sessions` holds. It touches only the caller's account, the session that asks survives, and no other site can send it.
- N26, N28, N29 and N30 are closed. N25 is closed, but its example in the ADR is wrong (N33).
- With exactly the change shown in S9, I do not need to look again.

**How to read the evidence**

- **Reproduced**: a throwaway Go test ran against the real server on `parcel-build`, from a scratch copy, on PostgreSQL 18.7 and 16.16 unless stated.
- **Fix, tried**: the fix ran in the scratch copy and the error was gone.
- Finding numbers continue those of the last review. Line numbers belong to `d61627a`. Paths start in `backend/internal/`, unless they start with another folder of the repository.

---

## 1. Must fix

None.

---

## 2. Should fix

### S9. Turning a provider off still fails while someone adds their first method

`identity/twostep/twostep.go:84` and `:90`, `MethodAdded`, against `identity/providers/providers.go:337`, `closeProvider` · Reproduced · Older than this batch (since `f337363`), hidden behind N27

**What happens.** For the first method of an account, `MethodAdded` updates the same session row twice in one transaction. At the second update, PostgreSQL checks the foreign keys of the row again and locks the provider. I confirmed that with plain SQL on both versions: the first update passes, the second one waits for the provider.

| Request | First | Then |
| --- | --- | --- |
| Adding the first app or passkey | Locks the account | Locks the provider, through the second update |
| Turning the provider off, or removing it | Locks the provider | Locks the account |

The new test `TestTurningAProviderOffWhileASessionConfirmsAnApp` uses an account that already has an app. That path has only one update, so the test passes.

**Failure scenario.** An administrator turns off a provider that was taken over. At that moment, someone who came in through it turns on two-step sign-in. The administrator reads `500`, the provider stays on and all its sessions go on. Trying again works.

**How often.** Four people add an app while the provider is turned off, without any artificial lock:

| | Closings | Failed with `500` | Deadlocks |
| --- | --- | --- | --- |
| `d61627a`, first app, PostgreSQL 18 | 40 | 36 | 47 |
| `d61627a`, first app, PostgreSQL 16 | 40 | 38 | 47 |
| `d61627a`, replaced app, both versions | 80 | 0 | 0 |
| With the fix, first app, both versions | 80 | 0 | 0 |

In normal use the two rarely meet. Someone can cause it on purpose, but only for a while: attackers who kept adding and removing passkeys from many addresses held a provider on for up to 6 attempts and 8 seconds. From one address each, the limit of 10 calls a minute leaves them five tries, and my first attempt worked. Nobody gets access through it.

**Fix, tried.** One update instead of two:

```go
if _, err := tx.Exec(ctx, `
	UPDATE sessions SET second_step_method_ids = array_append(second_step_method_ids, $2), second_step = CASE WHEN $3 THEN second_step ELSE $4 END
	WHERE id = $1`, principal.SessionID, methodID, a.UsesIt, method); err != nil {
	return Added{}, fmt.Errorf("tie session to the method: %w", err)
}
if a.UsesIt {
	return Added{}, nil
}
```

With only this change and the test below on `d61627a`, the full suite passed on PostgreSQL 18 with the race detector: 415 passed, 0 failed, 0 skipped.

This test fails at `d61627a` on both versions and passes with the fix:

```go
func TestTurningAProviderOffWhileASessionAddsItsFirstMethod(t *testing.T) {
	t.Parallel()
	in, admin, idp := startWithProvider(t)
	mira := idp.registers("mira")
	code := codeAt(t, mira.want(200, "POST", authenticatorApp, nil).str("key"), time.Now())
	release := in.holds(`sign_in_method_setups`)
	var running sync.WaitGroup
	var confirmed, closed response
	running.Go(func() { confirmed = mira.send("POST", authenticatorApp+"/confirm", object{"code": code}) })
	in.wantWaiting(1)
	running.Go(func() { closed = admin.send("PATCH", identityProviders+"/"+idp.id, object{"enabled": false}) })
	in.wantWaiting(2)
	release()
	running.Wait()
	confirmed.is(200, "")
	closed.is(200, "")
	if n := in.sessionsAt(idp); n != 0 {
		t.Errorf("%d sessions of the provider are left", n)
	}
}
```

Until this is in, `docs/readiness.md:7` ("S8 and N25 to N30 are fixed") is not right for N27.

---

## 3. Notes

### N31. Connecting a provider takes its locks in another order than a sign-in

`identity/attempts.go:314`, `connect` · Reproduced by holding one row · New with the fix of S8

`connect` now locks the session and then adds the connection. A sign-in adds the connection first and then ends the session that it replaces. Both lock the account only `FOR SHARE`, so they do not wait for each other there.

**Failure scenario.** One session finishes connecting a provider. At the same moment, a sign-in with the same session cookie connects the same provider account. The sign-in reads `500`: 3 of 3 with the held row, and 0 of 3 at `1ec1b5a`. A browser holds only one running sign-in at a time, so in practice this needs a client made for it, and it only hurts whoever sends it.

**Fix, tried.** `FOR NO KEY UPDATE` instead of `FOR SHARE` in that line. The sign-in then reads `409` `provider_connected_elsewhere`.

### N32. The cleanup job and "end all" can block each other

`identity/sessions.go:135`, `DeleteExpired` · Reproduced by holding one row · Older than this batch, `DELETE /me/sessions` is one more way into it

The job deletes old sessions in the order in which they are stored. `EndSessions` deletes them by account, newest first. If an account has several old sessions and both run at once, one of them stops.

**Failure scenario.** Mira ends all other sessions in the second in which the job runs, and reads `500`. The same happened with a password change at `1ec1b5a`, where the job lost. Without the held row I got 0 deadlocks in 120 rounds, and the job runs once a minute. So this is very rare.

**Fix, tried.** Let the job skip what someone else holds: `DELETE FROM sessions WHERE id IN (SELECT id FROM sessions WHERE expires_at < now() OR last_seen_at < $1 FOR UPDATE SKIP LOCKED)`.

### N33. The example in the ADR ends differently

`docs/adr/0009-sign-on.md:132` · Reproduced

The ADR describes two sessions that each add a passkey, and says that removing the second passkey ends no session and answers `0`. It ends the second session and answers `1`. The `0` belongs to another chain, the one in N25: the second session must have **signed in with** the first passkey.

The advice is right in both cases: the first session goes on until the owner ends all others. With `1`, the owner is even more likely to think that it is over.

**Fix.** For example: "Someone can add a passkey in one session, sign in with it elsewhere, add a second passkey there, and remove the first one in the first session. Removing the second passkey then ends no session, and `ended_sessions` is `0`."

### N34. A sign-in that waits for its second step survives "end all"

`identity/sessions.go:120`, `EndOtherSessions` · Reproduced

Someone who has given the password and still has to enter a code can finish after `DELETE /me/sessions` and gets a new session, for up to 10 minutes. A new password, disconnecting the provider and a reset stop such a sign-in.

This gives nobody more than they had: they still need the second step, and could start again with the same password. But ADR 0009 (line 152) says that a sign-in which overlaps with a change either loses its session or stops, and here it does neither.

**Fix, optional.** Delete the running sign-ins of the account in the same transaction, like `ChangePassword` does. Or say in the contract that ending sessions does not stop a sign-in that is running, and that the password has to change too.

### N35. An old stolen session can keep the owner out

`httpapi/routes.go:238` and `:239` · Reproduced on PostgreSQL 18 · Older than this batch · Assessment of the decision of the lead

**The decision is right.** The thief had a session older than an hour and ended all others in a loop, within the normal rate limit. The owner signed in with the password up to 25 times and tried to end the thief's session:

| Time between the owner's sign-in and click | Thief uses `DELETE /me/sessions` | Thief lists and ends each |
| --- | --- | --- |
| 1 second | Never got the thief out | Never got the thief out |
| 0.2 seconds | Never got the thief out | Never got the thief out |
| None, by script | After 1, 6, 7 and 10 sign-ins | After 1, 1, 2 and 3 sign-ins |

- For a person who clicks, both ways lock the owner out completely. Asking for a recent sign-in only at the new endpoint would not have changed that.
- The new endpoint makes it a little harder only for an owner with a script.
- The thief's session lasts up to 14 days by default. Until then, the owner cannot change the password either, because that needs a session. An administrator has no direct way to end someone's sessions. Resetting two-step sign-in does it, if the account uses that.

**Suggestion, not tried.** Let a sign-in end all other sessions in its own transaction, as a choice on the sign-in page. A password or passkey proves more than a copied cookie, and the thief's loop cannot get in between. Until then, name this under **Gaps** in `docs/security/threat-model.md:177`. It is not a reason to hold the merge.

---

## 4. The findings of the last review, one by one

| Finding | Result | What I checked beyond the tests |
| --- | --- | --- |
| S8 | Closed | Deadlock probes in section 5. A session that is ending saves no passkey: 80 rounds against `DELETE /me/sessions` on each version |
| N25 | Closed, but see N33 | Both chains, step by step |
| N26 | Closed | By the tests and two mutations |
| N27 | In part, see S9 | Deadlock probes in section 5 |
| N28 | Closed | Read |
| N29 | Closed | Section 7 |
| N30 | Closed | The mutation of the last review now fails three tests |

---

## 5. Deadlock probes

Both sides start at the same moment, with a random pause of up to 2.5 ms and no artificial lock. "Failed" means answered `500`.

| Probe | `1ec1b5a`, PostgreSQL 18 | `d61627a`, PostgreSQL 18 | `d61627a`, PostgreSQL 16 |
| --- | --- | --- | --- |
| Confirming an app against ending that session, and against signing out | 14 deadlocks in 180 rounds | 0 in 360 | 0 in 300 |
| Provider off against replacing an app | 23 deadlocks, 17 of 30 closings failed | 0 in 40 | 0 in 40 |
| **Provider off against the first app** | 58 deadlocks, 25 of 40 closings failed | **47 deadlocks, 36 of 40 failed** | **47 deadlocks, 38 of 40 failed** |
| Suspending and lifting two organizations with the same 10 owners, against provider off and new apps | 33 deadlocks, 15 of 40 closings and 8 of 40 suspensions failed | 0 in 60 closings, 60 suspensions, 60 lifts | 0 in the same number |

In the last row every owner already had an app, so that it measures the order of the accounts and not S9.

**Everything at once**: ending all, ending one, signing out, signing in, changing the password, adding and removing apps, resets, notices, and a provider that goes off and on, for 26 to 40 seconds per version. No deadlock and no `500`, at `d61627a` and with the fixes. In this mix, most changes of a password or an app came too late, because their session had just ended. So it says little about those, and S9 did not show.

One deadlock that I saw in an early run came from my own probe, which inserted a session without locking its provider first. The server always locks it.

---

## 6. Attacks on `DELETE /me/sessions`

| Question | Result |
| --- | --- |
| Other accounts | Never touched. 4 accounts with 6 sessions each called it at once, 40 times, while a fifth looked on. IDs of an administrator in the body are ignored |
| The current session | Survives. If all sessions of an account call at once, exactly one gets `200` and goes on. The others get `401` |
| A sign-in with a password at the same moment | One order after the other: if the sign-in comes first, its session ends. If it comes second, it goes on |
| Half a sign-in | Survives, see N34 |
| Connecting a provider at the same moment | Stops. The ended session connects nothing |
| Order of locks | Account, own session, other sessions, then their set-ups. It fits the ADR. See N32 for the cleanup job |
| From another site | `403` for `cross-site`, `same-site`, the content host, `null`, another port and a look-alike host. No CORS headers, and `POST` with a method override gives `405` |
| Without a session of one's own | Signed out, before the second step, expired, idle and disabled: `401`. API key: `403` `session_required` |
| A client that forgets the ID | `DELETE /me/sessions/` and `/me/sessions/undefined` give `404` and end nothing |
| Leaks | The answer holds only the number. The log and the audit entry hold no token |
| Denial of service | N35 |

---

## 7. `through` in N29

- **In the past**, back to the year 0: stored, or ignored if a later time is there. Everything newer stays pending.
- **In the future**, up to the year 9999: counts as now. A notice that came right after it was pending.
- **Malformed**: 17 kinds, among them an empty text, a null character, 100,000 digits, `infinity`, February 30 and other types, all give `422`. A list, an unknown field or a second document gives `400`. None gives `500`.
- Go accepts a little more than the contract: `10:00:00,5`, a one-digit hour, and the last of two equal fields. That is harmless.
- **Several tabs**: 300 calls at once in random order. The stored time never went back, and ended at the newest. The exact time of a notice marks it.

---

## 8. Other checks

**Full test suite** at `d61627a`, with the race detector and without cached results:

| PostgreSQL 18.7 | PostgreSQL 16.16 |
| --- | --- |
| 414 passed, 0 failed, 0 skipped | 414 passed, 0 failed, 0 skipped |

S3, ClamAV, Dex and the S3 clients were running. `go vet` and `gofmt` are clean. `web/src/api/schema.ts` is identical to a newly generated one.

**Mutations.** 22 changes to the new rules, one at a time: the lock and check of the session (2), the accounts of a provider (3), suspending and lifting (3), ending all sessions (7), the notices (7). A test failed for each.

---

## 9. What I did not check

- `golangci-lint`: not installed in the sandbox.
- The web app: it does not use the new endpoint or `through` yet.
- A real provider, security key or browser.
- Two servers at once, or an upgrade under traffic. This batch has no migration.
- The suggestion in N35.

## 10. For the lead

1. Take S9 with its test before the merge.
2. N31 and N32 are one line each and can go along with it.
3. Correct the example in the ADR (N33).
4. Decide on N34, and whether a sign-in may end all other sessions (N35).
