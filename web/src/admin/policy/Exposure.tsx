import { Icon, Notice, Status } from "@parcel/ui";
import { usePage } from "../../shell/location";
import { Link } from "@tanstack/react-router";
import type { Schema } from "../../api/client";
import { moderation } from "../access";
import { closesLinks, type DryRun, attested, hasScanner, type Policy, type Scanners } from "./model";
import s from "./Policy.module.css";
import admin from "../Admin.module.css";
const reasons = {
  allowed_by_policy: "Files are shared without a check against known hashes.",
  disabled_by_policy: "Public sharing is off.",
  hash_scanner_ready: "Every file is compared with known hashes before it is shared.",
  hash_scanner_missing: "No scanner compares files with known hashes. ClamAV does not count.",
  public_scans_off:
    "A hash scanner is configured, but public objects are not scanned, so nothing is compared.",
  hash_scanner_unavailable: "A hash scanner does not work.",
  attested:
    "Public buckets are open on an attestation, which Parcel cannot verify. Signed links stay closed.",
};
export function AreaNotice({
  policy: p,
  scanners,
  summary,
}: {
  policy: Policy;
  scanners: Scanners;
  summary?: Schema["ModerationSummary"];
}) {
  const { path } = usePage();
  const { public_links, signed_links, reasons: why } = p.exposure;
  const reason = why[0]?.code;
  const alert = (tone: "danger" | "caution" | "info", text: string, policy = false) => (
    <div className={admin.inset}>
      <Notice tone={tone}>
        <div className="row between wrap">
          {text}
          {path !== moderation + (policy ? "/policy" : "/scanners") && (
            <Link to={moderation + (policy ? "/policy" : "/scanners")}>
              {policy ? "Open policy" : "Open scanners"}
            </Link>
          )}
        </div>
      </Notice>
    </div>
  );
  if (why.some((r) => r.code === "hash_scanner_unavailable"))
    return alert(
      "danger",
      attested(p)
        ? "A hash scanner is unavailable. Signed links are closed until it works again. Public buckets stay open on the attestation."
        : "A hash scanner is unavailable. Public sharing is closed until it works again.",
    );
  const unavailable = scanners.find((row) => row.status === "unavailable");
  if (unavailable) {
    const name = unavailable.name === "clamav" ? "ClamAV" : "A scanner";
    if (public_links && p.public_exposure === "allowed" && p.public_without_scan === "allow")
      return alert("danger", name + " is unavailable. Objects are served without a scan.", true);
    return alert(
      "danger",
      name +
        " is unavailable. " +
        (public_links || signed_links
          ? "Objects without a scan result answer 503 on public and signed links until it returns."
          : "Scans wait until it returns."),
    );
  }
  if (p.public_exposure === "requires_hash_scanner" && !public_links && reason)
    return alert(
      reason === "hash_scanner_missing" ? "info" : "caution",
      "Public sharing is closed. " + (reasons[reason] ?? why[0].detail),
      true,
    );
  if (!hasScanner(scanners) && public_links && !attested(p))
    return alert(
      "caution",
      "No scanner is configured. Public objects are not checked before they are served.",
    );
  const failing = summary?.failing_scans;
  return failing
    ? alert(
        "caution",
        failing +
          (failing === 1
            ? " scan failed. Parcel tries it again on its own."
            : " scans failed. Parcel tries them again on its own."),
      )
    : null;
}
export function SharingNow({ policy, summary }: { policy: Policy; summary?: Schema["ModerationSummary"] }) {
  return (
    <dl className={s.facts}>
      <dt>Public buckets</dt>
      <dd className="stack tight">
        {state(policy.exposure.public_links ? "open" : "closed")}
        {summary && (
          <small>
            <BucketCount summary={summary} setting />
          </small>
        )}
      </dd>
      <dt>Signed links</dt>
      <dd>{state(policy.exposure.signed_links ? "open" : "closed")}</dd>
      <dt>Why</dt>
      <dd>
        {policy.exposure.reasons.map((r) => (
          <p key={r.code}>
            {reasons[r.code] ?? r.detail}
            {r.code === "hash_scanner_unavailable" && <code> {r.detail}</code>}
          </p>
        ))}
      </dd>
    </dl>
  );
}
export function BucketCount({
  summary,
  setting,
}: {
  setting?: boolean;
  summary?: Pick<Schema["ModerationSummary"], "public_buckets" | "public_bucket_organizations">;
}) {
  if (summary?.public_buckets == null || summary.public_bucket_organizations == null) return null;
  const { public_buckets: count, public_bucket_organizations: owners } = summary;
  if (!count) return <>No bucket is set to public.</>;
  return (
    <>
      {count.toLocaleString()}
      {setting ? "" : " public"} {count === 1 ? "bucket" : "buckets"} of {owners.toLocaleString()}{" "}
      {owners === 1 ? "organization" : "organizations"}
      {setting && (count === 1 ? " is set to public" : " are set to public")}.
    </>
  );
}
const states = {
  open: "Open",
  after_check: "Open after a check",
  closed: "Closed",
  in_effect: "In effect",
  none: "None",
  no_effect: "No effect",
};
function state(value: keyof typeof states) {
  if (!Object.hasOwn(states, value)) return <code>{value}</code>;
  return (
    <span className="row tight">
      {["open", "after_check", "closed"].includes(value) && (
        <Icon name={value === "closed" ? "close" : "tick"} />
      )}
      {states[value]}
    </span>
  );
}
function change({ before, after }: DryRun["signed_links"] | DryRun["attestation"]) {
  return (
    <span className="row wrap">
      {state(before)}
      {before === after ? (
        <small>No change</small>
      ) : (
        <>
          <Icon name="arrow-right3" />
          <span className="sr">, then </span>
          {state(after)}
        </>
      )}
    </span>
  );
}
export function SharingAfter({ effect, purge }: { effect: DryRun; purge: boolean }) {
  const b = effect.public_buckets;
  const closes = closesLinks(effect);
  return (
    <section className="stack small">
      <div className="row between wrap">
        <h3>Sharing after this change</h3>
        {closes && <Status tone="caution">Closes links</Status>}
      </div>
      <dl className={s.facts}>
        <dt>Public buckets</dt>
        <dd>
          {change(b)}
          <p>
            <BucketCount
              summary={{ public_buckets: b.buckets, public_bucket_organizations: b.organizations }}
            />{" "}
            {b.buckets > 0 && (
              <>
                {b.files_closing > 0 && (
                  <>
                    {b.files_closing.toLocaleString()} {b.files_closing === 1 ? "file closes" : "files close"}
                    {b.after === "after_check" && " until each has passed its check"}.{" "}
                  </>
                )}
                {b.files_opening > 0 && (
                  <>
                    {b.files_opening.toLocaleString()} {b.files_opening === 1 ? "file opens" : "files open"}.
                  </>
                )}
                {!b.files_closing && !b.files_opening && "No file opens or closes."}
              </>
            )}
          </p>
        </dd>
        <dt>Signed download links</dt>
        <dd>
          {change(effect.signed_links)}
          <p>Parcel keeps no list of signed links, so there is no number.</p>
        </dd>
        {(effect.attestation.before !== "none" || effect.attestation.after !== "none") && (
          <>
            <dt>Attestation</dt>
            <dd>{change(effect.attestation)}</dd>
          </>
        )}
        {effect.previews.after !== "open" && (
          <>
            <dt>Previews for members</dt>
            <dd>{change(effect.previews)}</dd>
          </>
        )}
        <dt>Keeps working</dt>
        <dd>
          Reading, uploads and downloads in the app and with API keys.{" "}
          {effect.previews.after === "open" && "Previews in the app. "}Signed upload links.
        </dd>
      </dl>
      {[b, effect.signed_links, effect.previews].some(
        (r) => r.before !== "closed" && r.after === "closed",
      ) && (
        <small>
          Closed links answer 403 with the next request, also links that were already sent. Buckets keep their
          setting. When sharing opens again, the same buckets and the links that have not expired work as
          before.
        </small>
      )}
      {closes && (
        <small>
          Copies already in browsers and caches are not affected.{" "}
          {purge &&
            "Purge the CDN in front of Parcel after you save. It may hold public files for as long as their owners set."}
        </small>
      )}
    </section>
  );
}
