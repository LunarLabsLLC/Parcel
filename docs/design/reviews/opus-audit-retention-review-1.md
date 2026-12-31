# How long the audit log is kept: security review 1

Reviewer: Claude Opus 5.6. Issue #75, branch `feat/audit-retention` at `523f8b0`, changes since `b1cd6f4`. Read against ADR 0004, the threat model and the reviews of the [instance audit log](opus-instance-audit-review-1.md) and of [fresh sign-ins](opus-fresh-sign-in-review-1.md). One finding, F1, is fixed on the branch in `5a770ea`. Nothing else in the code was changed.

## Verdict: GO

**There is no must-fix.** The cleanup deletes only events of the instance that are older than the setting. No event of an organization was deleted, and nobody can push newer events out by writing many. Changing the setting needs an administrator with a sign-in from the last five minutes. No limit, sign-in, link or quota reads the log.

Three findings are open, best closed before the merge. Each is a few lines, and I tested all of them on PG18 and PG16:

- **S1:** a shorter time deletes the older evidence within a minute. **I recommend seven days in which a shorter time deletes nothing.** This changes what the setting does, so the owner or the lead decides.
- **S2:** ending a moderation case deletes its old history within a minute, and a sign-in from the last hour is enough.
- **S3:** the record of who suspended an organization is deleted while the suspension still holds.

| # | Rank | Finding | Evidence |
| --- | --- | --- | --- |
| F1 | Should fix, **fixed** | The record of who shortened the time was deleted after 30 days | Reproduced on PG18. The new test passes on both versions |
| S1 | Should fix | Nobody has time to stop a shorter setting | Test on both versions. Fix tested on both |
| S2 | Should fix | Ending a case deletes its old history with the hour | Test on both versions. Fix tested on both |
| S3 | Should fix | An active suspension loses its history | Test on both versions. Fix tested on both |
| N1 | Nit | In a database with a time zone, 30 days can be one hour short | Calculated in SQL |
| N2 | Nit | Four places in the documents | Read |

Paths are relative to `backend/internal/` unless they begin with `docs/`.

## Fixed on the branch

### F1. The record of the change disappeared first

`audit/retention.go:63`

ADR 0004 says that somebody who shortens the time leaves the change and their name. With 30 days, that event was itself deleted after 30 days. The threat model said so: "that record expires too".

**Reproduced:** an administrator sets 365 days to 30. The older events are gone after a minute. 30 days later the change is gone as well. The setting says 30, and nothing says who set it.

**Fixed:** the change stays for as many days as were set before it, so for 365 days here. That is as long as the events that it deleted would have stayed. Setting other values later does not shorten this. It has the IP address and the browser of the administrator, and it still ends after 3,650 days at most.

- The new test is `TestTheRecordOfAShorterTimeStaysAsLongAsWhatItDeleted`. It fails without the rule, and also when the rule reads the new value instead of the old one.
- ADR 0004, the threat model, the guide and the contract say it.

## Should fix

### S1. Nobody has time to stop a shorter setting

`audit/retention.go:47`, `:62`

The threat model lists as a gap that an administrator can delete evidence that is older than 30 days. In practice it is more than that:

- **It takes one request and at most a minute.** A copied session is enough if the owner signed in during the last five minutes.
- **It hides how somebody came in.** A thief who made an account an administrator 40 days ago deletes exactly that event.
- **It can look as if nothing happened.** I set 30 days, let the cleanup run and set 365 again. The log then says `retention_days: 365`, and the events between 30 and 365 days are gone. Only the two changes in the log show it.
- **A typing mistake does the same.** 30 instead of 300 cannot be undone.

**Recommendation:** a shorter time counts for deleting only after seven days. Until then the cleanup deletes nothing. Whoever sees the change can set the old value again and loses nothing. A longer time counts at once, as now.

- Seven days cover a weekend and a holiday. The cost is that personal data stays up to a week longer, once for each shortening.
- Somebody who shortens it again each week stops the cleanup for as long as they do that. Each time is in the log.
- It helps only if somebody looks. The page for this setting should show the last change with the name and the day on which it begins to delete.

**Fix**, tested: after the change the old events stay, setting 365 again keeps them, they are still there after 6 days, and they are gone after 8.

```diff
--- a/backend/internal/audit/retention.go
-		UPDATE audit_settings SET retention_days = $1
+		UPDATE audit_settings SET retention_days = $1, shortened_at = CASE WHEN $1 < retention_days THEN now() ELSE shortened_at END
...
 				WHERE e.organization_id IS NULL AND e.created_at < now() - make_interval(days => (SELECT retention_days FROM audit_settings))
+					AND (SELECT coalesce(shortened_at < now() - interval '7 days', true) FROM audit_settings)
--- a/backend/internal/platform/database/migrations/0037_audit_retention.sql
     retention_days integer NOT NULL DEFAULT 365,
+    shortened_at timestamptz,
```

I did not put it on the branch. It changes the answer to "how fast is it deleted" in the ADR, the guide and the contract. Three tests expect the deletion within a minute and have to change: `TestChangingHowLongEventsAreKept`, `TestALargeCleanupLeavesRoomForEveryoneElse` and the test of F1. The column belongs in `0037` only while that migration is not released.

**Without it,** the branch can be merged with the gap as it is documented.

### S2. Ending a case deletes its old history

`audit/retention.go:66`

The events of a case stay while it is open, quarantined, on legal hold or has a kept file. When that ends, everything that is older than the setting is deleted by the next cleanup. Dismissing a case and releasing a hold need a sign-in from the last hour, not from the last five minutes.

**Reproduced** with a sign-in that was 50 minutes old and events that were 366 days old:

| Case | History before | After the next cleanup |
| --- | --- | --- |
| Open, then `dismiss` | `case_open`, `report` | Only `dismiss` |
| Removed and on hold, then `release_hold` | `case_open`, `report`, `remove`, `place_hold` | Only `release_hold` |

- **This happens in normal work.** ADR 0007 advises a hold for reports to an authority, which have to be kept for one year. The default for events is also one year. Whoever releases such a hold after a year loses at once who removed the file and who placed the hold.
- **It is against the rule of this branch.** ADR 0004 says about the setting that an old copied cookie must not be enough to delete evidence.
- **A wrong click cannot be undone.** A dismissed case has no way back to its history.

**Why it is not a must-fix:** the last decision stays, with the name. Releasing a hold also deletes the kept file when its time is over, which is older than this branch.

**Fix**, tested together with S3: the history stays for 30 days after the last change of the case.

```diff
-							AND (c.status IN ('open', 'quarantined') OR c.legal_hold OR (c.detached_at IS NOT NULL AND c.content_deleted_at IS NULL)))
+							AND (c.status IN ('open', 'quarantined') OR c.legal_hold OR (c.detached_at IS NOT NULL AND c.content_deleted_at IS NULL)
+								OR c.updated_at > now() - interval '30 days' OR EXISTS (SELECT 1 FROM organization_suspensions s WHERE s.case_id = c.id)))
```

`TestTheHistoryOfARunningCaseStays` ends cases and expects their events to go at once, so it has to change. It has to turn off the trigger that sets `updated_at` to make a case older.

### S3. An active suspension loses its history

`audit/retention.go:66`, `moderation/cases/suspensions.go:30`

A suspension belongs to a case but does not count as a reason to keep its events.

**Reproduced:** an administrator suspends an organization with its owner's account and removes the file. The retention time of the file ends, and the events are 366 days old. After the cleanup the case says `suspended: true` and has no events. `GET /admin/moderation/suspensions` still has the reason, but **nothing says who suspended the organization**. `account.disable` is gone too, and the account is still disabled. The organization reads "Instance operator", as intended.

With 30 days for events and a short retention time for files, this can happen after a month.

**Fix**, tested: the second condition in the diff of S2. The four events of the case then stay until the suspension is lifted. `account.disable` still goes, but `moderation.suspend_owner` has the administrator, the note and that accounts were disabled.

## Nits

**N1. One hour short.** `audit/retention.go:62`. `make_interval(days => 30)` counts calendar days in the time zone of the database session. In `Europe/Berlin`, 30 days before 10 April 2027 are 29 days and 23 hours. The notices about ended sessions and two-step sign-in last exactly 30 times 24 hours (`identity/twostep/twostep.go:33`). With the shortest setting, a notice can end an hour early. Databases in UTC, as in the official container image, are not affected. **Fix:** `make_interval(hours => 24 * …)`.

**N2. The documents.**

- `docs/security/threat-model.md:585` still says that the web app has no page for the log of the instance. It has one since issue #59.
- `docs/self-hosting/single-node.md:366` says that Parcel deletes old events within a minute after a backup is restored. Somebody who restores one to find deleted evidence needs one more sentence: read the restored database before you start Parcel with it.
- `docs/adr/0007-content-moderation.md:341` and ADR 0004 need the rules of S2 and S3 when they are fixed.
- For the next version of the brief: `docs/design/DESIGN.md:6698`, `:7458` and `:7754` say that events never expire.

Everything else that I compared with the code is right, also the numbers of CNIL: its recommendation says "entre six mois et un an".

## The questions of the task

### 1. Other ways to destroy evidence

| Way | Answer |
| --- | --- |
| A stolen session, sign-in older than five minutes | `403` for the setting. **Open for the history of old cases**, see S2 |
| A stolen session, sign-in from the last five minutes | Works, down to 30 days. See S1 |
| Less than 30 days | Refused by the API with `422` and by a rule of the database |
| Writing many events to push out others | **No way.** Only the age counts |
| An event with an old date | **No way.** The database sets the time, and no request can |
| Changing the setting while a cleanup runs | The next batch uses the new value. At most 1,000 more events are deleted with the old one |
| Placing a hold while a cleanup runs | Read, not tried: at most one batch, and only events that were already due |
| Two changes at the same moment | Both are recorded, each with the right value before it |
| The change without its event | **No way.** Both are in one transaction |
| The change deleted early | Closed with F1 |

### 2. Who reads the log

I searched the server, the web app, the scripts, all migrations and the functions, views, triggers and foreign keys of a database after the upgrade.

| Reader | What it needs | Result |
| --- | --- | --- |
| Notices: sessions ended, two-step sign-in reset, recovery link used, wrong codes. `identity/twostep/twostep.go:277` | 30 days | Safe with the shortest setting, except for N1 |
| History of a case. `moderation/cases/cases.go:355` | The whole case | S2 and S3 |
| Uploader of a reported file. `moderation/cases/cases.go:362` | An event of the organization | Safe, never deleted |
| Activity of an organization, view `default_quota_events` | Changes of the default quotas | Goes with the event, as documented |
| Migrations 0012, 0018, 0020 and 0037 | Old events | Safe. They run before the first cleanup |

Rate limits, known devices, recovery links, invitations, notices of quotas and keys, the default quotas and the moderation policy have their own tables. **The trusted endpoints were the only state that lived in the log.**

### 3. Locks and speed

930,000 events with 404,000 too old, 50,000 cases, and 20,000 old events of open cases that the cleanup has to pass over. The database was on a disk with its normal settings, and one connection wrote events all the time.

| | PG18.7 | PG16.16 |
| --- | --- | --- |
| One batch of 1,000 | 32 ms | 44 ms |
| The same before the database has statistics | 505 ms | 362 ms |
| The whole cleanup | 13.0 s | 13.7 s |
| New events alone: median, 99th percentile | 0.14 ms, 0.46 ms | 0.43 ms, 5.9 ms |
| New events during the cleanup: median, 99th percentile, longest | 0.14 ms, 0.82 ms, 26 ms | 0.14 ms, 1.1 ms, 220 ms |
| A run with nothing to delete | 27 to 30 ms | 25 to 27 ms |

- **Both versions use the index** in the order of the query, so they read only events that are old enough.
- **Nobody waits for the cleanup.** It locks only the rows that it deletes, and nothing else locks or changes those.
- Each batch passes over the old events of open cases again. That is why this took longer than the 2.1 seconds in ADR 0004. At this size it does not matter.
- Four cleanups at once, with 60 changes of the setting and 60 reads, deleted 20,000 events and nothing else.
- Other tasks of the loop wait while the first cleanup of a large log runs. That happens once.

I measured each version once. The one insert that took 220 ms is a single value, and I did not look for its cause.

### 4. The migration on a live database

- **It waits for nobody and nobody waits for it.** It only reads the log and creates two tables. With 600,000 events and a transaction that had written an event and was still open, it took 0.13 s on PG18 and 0.12 s on PG16.
- **It cannot fail on old events.** Every version that wrote `attachments.endpoints_update` wrote a list, never `null`.
- **The protection does not depend on it.** Each start sets which attached buckets are trusted from the configuration. The new table only decides whether a change is recorded.
- An older server refuses to start on the new database, so it cannot write a change that the table does not have. An older server that still runs does not write one either, because it does that only at its start.

### 5. The guards

| Request | `GET` | `PUT` |
| --- | --- | --- |
| Nobody | `401` | `401` |
| Owner of an organization, former administrator | `403` | `403` |
| Key of an organization, key of an administrator | `403` | `403` |
| Sign-in 10 minutes old | `200` | `403`, 5 minutes |
| Sign-in 61 minutes old | `403`, 60 minutes | Not tried, the row above is stricter |
| `Sec-Fetch-Site: cross-site` or `same-site` | `403` | `403` |
| Foreign `Origin` without that header | `200`, changes nothing | `403` |
| Disabled administrator | Not tried | `401` |

- **Idempotency:** the same `PUT` twice changes nothing the second time and writes no event. The operation takes no `Idempotency-Key`, like the other `PUT` requests, and ignores one.
- `90.5`, `"90"`, `true`, `null`, `[]`, an empty body, a huge number, unknown fields and a second JSON value give `400` or `422`. None gives `500`.

## What ran

Everything ran on `parcel-build` with F1 on the branch, one version of PostgreSQL at a time.

| Check | PG18.7 | PG16.16 |
| --- | --- | --- |
| `httpapi` with `-race` | 531 pass, 1 skipped, no data race | 531 pass, 1 skipped, no data race |
| The 30 other packages with `-race` | Pass | Pass |
| My 6 tests of the findings, the migration and the speed | Results above | Results above |
| The fixes of S1, and of S2 with S3 | Work. Only the tests named above fail | Work. Only the tests named above fail |

- **I broke 11 rules, one at a time,** on PG18: the two of F1, organizations, holds, kept files, deleted files, waiting for other servers, five minutes, the lock of the setting, the shortest time and the remembered endpoints. A test failed each time.
- `gofmt`, `go vet` and `golangci-lint` are clean. The generated types match the contract, `tsc` has no errors, and the 56 tests of the administration in the web app pass.
- The skipped test is `TestAFinishedFileHidesNoParts`, which needs `PARCEL_TEST_S3_DISK`.
- **Not checked:** two real servers on one database, a cleanup of millions of events, and a page in the browser, because there is none for this setting yet.
- My tests are not on the branch. The test services are down, and the sandbox is suspended.

## Fixes

Added on 2026-12-31 by the implementer. Nobody has reviewed these changes.

| # | Result | What changed |
| --- | --- | --- |
| S1 | Fixed, the lead decided yes | A shorter time deletes nothing for seven days. `deletion_starts_at` in the setting and on each page of the log has the date, and is null when nothing waits. `TestAShorterTimeWaitsSevenDays` |
| S2 | Fixed | As proposed: the history stays for 30 days after the last change of the case. Releasing a legal hold also needs a sign-in from the last five minutes, see below. `TestTheHistoryOfARunningCaseStays`, `TestAStolenSessionReleasesNoLegalHold` |
| S3 | Fixed | As proposed: the history stays while an organization is suspended from the case. `TestTheHistoryOfASuspensionStays` |
| N1 | Fixed | As proposed, for the setting and for the record of a change. The seven and the 30 days are hours too. `TestDaysAreAlwaysTwentyFourHours` runs in Berlin and Sydney, so one of them always has the clock change that matters |
| N2 | Fixed | The threat model, the guide, ADR 0004 and ADR 0007, and DESIGN.md as version 0.45. The guide also said that the web app has no page for the log |

**Where the fix of S1 differs from the proposal.** The proposal remembered only when the time was shortened. The setting now also remembers the days from before, so:

- Setting the old time again, or more, ends the wait at once. The cleanup goes on as before, and no date is shown any more.
- After two shorter times in a row, the days from before the first one count as the old time.
- A value between the old and the new time keeps the date. Otherwise 30 and then 31 days would delete at once.
- An even shorter time begins the seven days again.

**The sign-in for S2.** Only `release_hold` needs the five minutes, the other actions keep the hour:

- When the retention time of the file is over, releasing the hold deletes the file within a minute. The 30 days protect the history and not the file, so an old copied cookie could still destroy evidence for good.
- A hold is often there because of a legal duty, and it is released rarely. The web app already asks for the new sign-in for every action under `/admin/`.
- Dismissing is daily work in the queue. A case on hold cannot be dismissed, and its history now stays for 30 days. **What stays open:** dismissing a case whose file the owner deleted also deletes the kept file, with the hour. The threat model lists it.

**One gap of S3 that the review did not name:** lifting a suspension did not change a case that was already closed, so its history would have gone at the next cleanup. It changes the case now, and the history stays for 30 more days.

The full suite ran with these changes and `-race`, one version after the other:

| | PG18.7 | PG16.16 |
| --- | --- | --- |
| `httpapi`, 536 tests | Passed | 535 passed, 1 skipped |
| The 29 other packages with tests | Passed | Passed |
| Race reports | 0 | 0 |

- The skipped test is `TestAFinishedFileHidesNoParts`, as before. `golangci-lint`, `go vet` and `gofmt` report nothing.
- In the web app, the generated types match the contract, and `lint`, all 121 tests, the build with `tsc` and the size budget pass.
- Each of 20 rules of these changes was removed or changed, one at a time, on PG18 and without the race detector. A test failed each time, and all passed without a change.
- **Not checked:** the speed of the cleanup with the new conditions, several servers on one database, and the new sign-in for a legal hold in the browser.
