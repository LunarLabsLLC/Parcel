# Instance audit log: security review 1

Reviewer: Claude Opus 5.6. Issue #59, branch `feat/instance-audit` at `b8732e8`, changes since `b19a112`. Read against ADR 0004 and the threat model. Review only; the branch was not changed.

## Verdict: GO

**There is no must-fix.** Only an administrator with a sign-in from the last hour can read the log. No event of an organization appears in it, and no answer came without its record. No secret was found in any event. The full suite passes on PG18 and PG16, except for one test that failed once while I overloaded the sandbox and then passed 3 of 3 times.

Two things should be fixed, best before the merge. Both weaken the record of who read what, and events never expire:

- **S1:** a link on another website makes an administrator's browser read the log. The record names the administrator, with filters that the website chose.
- **S2:** a made-up cursor picks the period that is shown, and the record says that there was no filter.

| # | Rank | Finding | Evidence |
| --- | --- | --- | --- |
| S1 | Should fix | Another website can write `audit.read` events in an administrator's name | Chromium, over HTTP and HTTPS. Fix tested |
| S2 | Should fix | A made-up cursor is a time filter that is not recorded | Test on PG18 and PG16. Fix tested |
| N1 | Nit | `since=…+24:00` gives `500` instead of `422` | Test on both versions. Fix tested |
| N2 | Nit | Two rules of this change have no test | Mutation pass |
| N3 | Nit | "No read without a record" is not true for the details of a case | Test on both versions |
| N4 | Nit | The log does not say who became the first administrator | Test, read |
| N5 | Nit | Nobody can read who deleted an organization | Test on both versions |
| N6 | Nit | A reader who continues with `since` can miss an event | Test |
| N7 | Nit | Four gaps in the documents and the list of events | Read, instrumented run |

Paths are relative to `backend/internal/` unless they begin with `docs/`, `web/` or `packages/`.

## Should fix

### S1. Another website can write reads in an administrator's name

`httpapi/routes.go:134`

The cross-origin check lets every `GET` through, because a `GET` normally changes nothing. This one writes an event. The session cookie is `SameSite=Lax`, so the browser sends it when a link or a script opens the address.

**Reproduced** in Chromium, with an administrator who is signed in:

1. The administrator opens a page on `evil.test`.
2. The page goes to `/api/v1/admin/audit-events?actor_id=…&action=…`.
3. The answer is `200`, and the log has a new `audit.read` with the administrator's name and the filters from the page.

An `<img>` and a `fetch` from the other site recorded nothing. `GET /admin/accounts?email=…` has the same problem with `account.look_up`. That one is older than this branch.

**Why it is not a must-fix:** the website cannot read the answer, and the administrator sees the page open. But the log is there to show which administrator watched whom. With this, an innocent administrator can look guilty, and a guilty one can say that it was a link.

**Fix.** Requests for administrators from another site are refused, also for `GET`:

```diff
--- a/backend/internal/httpapi/routes.go
+++ b/backend/internal/httpapi/routes.go
@@ -134,6 +134,9 @@
 		if err := s.crossOrigin.Check(req); err != nil {
 			return crossOriginRequest()
 		}
+		if site := req.Header.Get("Sec-Fetch-Site"); r.access.audience == administrators && (site == "cross-site" || site == "same-site") {
+			return crossOriginRequest()
+		}
 	}
```

With it, the link over HTTPS gets `403` and records nothing. An address that the administrator opens directly still works.

- **It does not help over plain HTTP.** Browsers send this header only to HTTPS addresses and to `localhost`. In Chromium the link over HTTP was still recorded with the fix. The threat model should say so.
- The rule belongs in `docs/security/threat-model.md:155`, which now speaks only of requests that change something. It needs a test for `audit.read` and `account.look_up` with `cross-site`, `same-site`, `none` and no header.

### S2. A made-up cursor is a filter that is not recorded

`audit/audit.go:200`

The cursor holds a time and an ID, and it is not signed. An administrator can write one for any moment. With `limit=1` this shows exactly the event they want.

**Reproduced** on PG18 and PG16: a cursor for 2026-03-01 08:00:01 with `limit=1` showed the sign-in of that moment. The recorded event says `{"filters": {}}`, the same as for opening the newest page.

**Why it is not a must-fix:** the read itself is recorded, with the name and the time. The contract says that `cursor` and `limit` are left out (`packages/contracts/openapi.yaml:7006`). It does not say that this hides which period was read.

**Fix.** Record where the page starts:

```diff
--- a/backend/internal/audit/audit.go
+++ b/backend/internal/audit/audit.go
@@ ReadInstance
-		return Record(ctx, tx, Entry{
-			Action: "audit.read", Resource: Resource{Type: "audit_log", Name: "Audit log of the instance"}, Metadata: map[string]any{"filters": f},
-		})
+		read := map[string]any{"filters": f}
+		if at, _, err := page.After(); err == nil && at.Valid {
+			read["older_than"] = at.Time
+		}
+		return Record(ctx, tx, Entry{Action: "audit.read", Resource: Resource{Type: "audit_log", Name: "Audit log of the instance"}, Metadata: read})
```

With it, the event has `older_than` with the time from the cursor. This also shows how far somebody paged back.

- `TestReadingTheInstanceAuditLogIsRecorded` compares the exact metadata, so it fails with the fix and needs the new field.
- The field belongs in `packages/contracts/openapi.yaml:7006`, `docs/adr/0004-tenancy-and-authz.md:176` and `docs/self-hosting/single-node.md:272`.

## Nits

**N1. A time zone of 24 hours.** `httpapi/audit.go:67`. `since=2026-01-01T00:00:00%2B24:00` passes the check, but cannot be written into the event. The instance log answers `500` and shows nothing. The log of an organization answers `200`. **Fix**, tested, gives `422` on both:

```diff
 		at, err := time.Parse(time.RFC3339, raw)
+		if err == nil {
+			_, err = at.MarshalText()
+		}
 		if err != nil {
```

`since=…T00:00:00,5Z` with a comma is accepted too, although the contract asks for a normal date and time. That is harmless.

**N2. Rules without a test.** `buckets/recount.go:39`, `identity/providers/providers.go:389`. A recount and a provider test are recorded even if the administrator closes the connection. That is what `context.WithoutCancel` is for. I removed it in each place, and no test failed. The recount rule works: my own test cancelled one, and the event had `finished: false`. I did not test the provider rule separately. **Fix:** one test for each that cancels the request and expects the event.

**N3. The details of a case.** `moderation/cases/cases.go:355`, `:362`. `GET /admin/moderation/cases/{id}` shows up to 200 events of the instance about the case, with the IP addresses of administrators. It also shows the upload of the file, an event of the organization, with the IP address of the uploader. None of this is recorded. It is older than this branch, and `docs/security/threat-model.md:557` lists it as a gap. But line 551 says "there is no read without a record". **Fix:** say there that this is about `GET /admin/audit-events`.

**N4. The first administrator.** `identity/accounts.go:181`. The first account becomes an administrator, but its `account.register` looks like everyone else's: `{"method":"password"}`. All later administrators are made by hand in the database, which is documented as a gap. **Fix:** add `"instance_admin": true` to that event.

**N5. Deleted organizations.** When an organization is deleted, its log answers `404`, and the instance log has nothing about it. The event `organization.delete` with the person who did it is only in the database. I found this in no document. **Fix:** add it to the gaps in the threat model and to the self-hosting guide. An event in the instance log is a product decision.

**N6. Events that arrive late.** `created_at` is the start of the transaction. An event of a long transaction appears with an older time than events that are already there. Paging back is correct, but a reader who asks for `since=<newest known>` misses it. **Fix:** one sentence in the contract: a reader that follows the log should ask again for the last few minutes and skip IDs it knows.

**N7. Documents and the list of events.**

- `project_id` works on the instance log and is recorded as a filter. The contract and the list in `docs/adr/0004-tenancy-and-authz.md:176` do not name it. It never finds anything there.
- The table at `docs/adr/0004-tenancy-and-authz.md:164` says what an organization is told. `instance.quota_update` is missing. Organizations that use the default quota see it in their log, from "Parcel" and without an address. `docs/adr/0011-organization-quotas.md:286` has it.
- `docs/security/threat-model.md:553` says that a new field in an event is noticed. That is true only for the forms in `httpapi/testdata/instance-audit.txt`. It has all 45 actions, but not these forms: `account.login` with a provider or a second step, `account.sessions_end` with `at_sign_in`, `account.password_change` with `replaced_recovery_link_password`, `instance.quota_update` for `notices`, and `moderation.case_open` with findings. **Fix:** add them to the test, or limit the sentence.
- The same line says "every kind of event". "Every action" is right.

**For the web page that is still to be built:** each request writes an event. An endless list that loads all its pages again also writes one event per page. The defaults of the app (`retry: false`, `refetchOnWindowFocus: false`) are fine. Keep them, and do not refresh this list on a timer.

## Answers to the questions of the brief

### 1. Who can read it

| Request | Answer |
| --- | --- |
| Nobody, wrong cookie, wrong key, Basic | `401` |
| Sign-in that waits for its second step | `401` |
| Owner of an organization, key of an organization | `403` |
| Key of an administrator, also together with the administrator's cookie | `403` |
| Administrator, 59:50 after signing in | `200` |
| Administrator, 60:02 after signing in | `403` |
| Disabled administrator | `401` |
| Former administrator, also with a cursor for the next page | `403` |

`HEAD` follows the same rules. None of the refused requests wrote a read. A slash at the end gives `404`, `//` and `/./` give a redirect, and other methods are refused.

### 2. Two separate logs

- **No event of an organization can be read through the instance log.** I compared both logs with a model: 1,500 random events, many with the same time, and 220 random mixes of filters, cursor and limit. All 617 pages on PG18 and 788 pages on PG16 were as expected.
- `organization_id`, `org`, SQL text, `%` and `_` in the query change nothing.
- **One kind of instance event is in the logs of organizations:** `instance.quota_update`. This is intended. It names no administrator and has no address.
- I read every place that writes an event for an organization. Each passes the ID of its organization.

### 3. Reads and their records

- **One event for each read.** 300 reads at the same time by two administrators gave 300 events.
- **No answer without an event.** I cancelled 200 requests at random moments. On one version 154 were answered and 156 recorded, on the other 150 and 150. An event without an answer is possible, the reverse did not happen.
- **A failed record blocks the read.** I let the database refuse the commit; the test of the branch refuses the insert. Both give `500` and no events.
- Broken cursors give `422` and no event. A valid but made-up cursor is S2.

### 4. Secrets in events

**None found.** I ran all 476 tests of `httpapi` once more, half on each version, with a check at the end of each test. It collected every secret that was sent or received and searched for it in all events of that test.

- Collected: passwords, session and sign-in cookies, setup, invitation and recovery tokens with their first characters, keys and addresses of authenticator apps, recovery codes, API keys, S3 secret keys and client secrets.
- No event for an organization from "Instance operator" had an address, a browser, a request ID or the ID of an administrator.
- The address of a provider cannot carry a password: addresses with a user name or password are refused.
- `account.look_up` for an unknown address records only `found: false`, not the address.

### 5. Completeness

**The list is right.** The ADR, the list in the repository and the instrumented run have the same 45 actions.

Every accepted change under `/admin/` left an event with the administrator's name, except for these, which change nothing:

- a repeated request with the same idempotency key
- a trial run of the moderation policy
- "end uploads" when none is running

Reading writes an event only for `/admin/accounts` and `/admin/audit-events`, as documented.

### 6. Filters and pages

- Four writers added events while I paged with 7, 50 and 200 per page. All 900 older events came once and in order.
- **No SQL is built from input.** Every value is a parameter.
- With 600,000 events the newest page takes 0.1 ms in the database on PG18, and 0.1 to 0.3 ms on PG16. Both use the index, as the ADR says.

### 7. The `422` on the log of an organization

**No risk for the web app.** It sends only fixed values of at most 31 characters, and the contract already had a limit of 64. A wrong `actor_id` and characters that the database refuses gave `422` before. Only the length is new. Somebody who types a long value into the address now sees an error instead of an empty list.

## What ran

Everything ran on `parcel-build`, from this worktree.

| Check | Result |
| --- | --- |
| `httpapi` with `-race`, 476 tests, PG18.7 | 474 pass, 1 skipped, 1 failed once (see below). No data race |
| `httpapi` with `-race`, 476 tests, PG16.16 | 475 pass, 1 skipped. No data race |
| 29 other packages with `-race`, PG18 and PG16 | Pass |
| Instrumented run of `httpapi`, half on each version | 475 pass, 1 skipped |
| `httpapi` with the three fixes, half on each version | 474 pass, 1 skipped, 1 fails as expected: `TestReadingTheInstanceAuditLogIsRecorded` (S2) |
| 12 tests for this review, PG18 and PG16 | Results above. They are not in the branch |
| Link from another site in Chromium, with and without the fix, PG18 | S1 |
| Mutation pass, 12 changes | 9 noticed, 2 not (N2), 1 changes nothing that can be seen |
| `gofmt`, `go vet`, `golangci-lint` 2.16.0 | Clean |
| `web/src/api/schema.ts` against the contract, `tsc` | Same, no errors |

- **The failed test:** `TestSuspension` on PG18 got `signature_expired`. It uses a link that is valid for 60 seconds, and the test took 84 seconds because I ran other work beside it. Alone, with `-race`, it passed 3 of 3 times in about 14 seconds. It has nothing to do with this change, but it can fail on a slow machine.
- I split `httpapi` into halves that ran at the same time.
- The skipped test in the `-race` runs is `TestAFinishedFileHidesNoParts`, which needs `PARCEL_TEST_S3_DISK`.
- The instrumented run, the run with the fixes and my own tests ran without `-race`.
- **Not run:** web lint, web tests, web build and the JavaScript budget. The branch changes only the generated types in `web/`.
- The test services are down, my files on the sandbox are deleted, and `parcel-build` is suspended.
