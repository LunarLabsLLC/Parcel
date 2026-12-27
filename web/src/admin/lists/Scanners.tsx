import { Button, Icon, Status } from "@parcel/ui";
import { useOnline, type Schema, type useGet } from "../../api/client";
import { Result } from "../../api/Feedback";
import overview from "../../shell/Overview.module.css";
import s from "./Scanners.module.css";
const labels = {
  clamav: ["ClamAV", "Malware"],
  hash_list: ["SHA-256 hash list", "Identical copies of files on your list"],
  photodna: ["PhotoDNA", "Altered copies of known images"],
  cloudflare_csam: ["Cloudflare CSAM Scanning Tool", "Files served through Cloudflare’s cache"],
};
const states = {
  ready: ["success", "Ready"],
  unavailable: ["danger", "Unavailable"],
  not_configured: ["neutral", "Not configured"],
  enrollment_required: ["neutral", "Not in Parcel"],
} as const;
export default function Scanners({
  query,
  summary,
}: {
  query: ReturnType<typeof useGet<Schema["ScannerList"]>>;
  summary?: Schema["ModerationSummary"];
}) {
  const online = useOnline();
  return (
    <div className="content">
      <div className={s.figures}>
        <dl className={overview.totals}>
          {(
            [
              ["Awaiting scan", summary?.waiting_for_scan],
              ["Failing scans", summary?.failing_scans],
              ["Quarantined objects", summary?.quarantined_objects],
            ] as const
          ).map(([label, value]) => (
            <div key={label}>
              <dt>{label}</dt>
              <dd className="row">
                {value?.toLocaleString() ?? "–"}
                {label === "Failing scans" && !!value && <Icon name="warning" variant="bold" />}
              </dd>
            </div>
          ))}
        </dl>
        <div className="row">
          {!!query.dataUpdatedAt && (
            <small>
              Checked{" "}
              {new Date(query.dataUpdatedAt).toLocaleTimeString([], {
                hour: "2-digit",
                minute: "2-digit",
                hour12: false,
              })}
            </small>
          )}
          <Button
            icon="refresh-arrow"
            isDisabled={!online}
            pending={query.isFetching}
            onPress={() => query.refetch()}
          >
            Check again
          </Button>
        </div>
      </div>
      <Result query={query} inline>
        {(list) =>
          list.data.length ? (
            <table className={s.scanners}>
              <thead>
                <tr>
                  <th>Scanner</th>
                  <th>Finds</th>
                  <th>Status</th>
                  <th>Detail</th>
                </tr>
              </thead>
              <tbody>
                {list.data.map((row) => (
                  <tr key={row.name}>
                    <th scope="row">{labels[row.name][0]}</th>
                    <td>{labels[row.name][1]}</td>
                    <td>
                      <Status tone={states[row.status][0]}>{states[row.status][1]}</Status>
                    </td>
                    <td>
                      {row.detail}
                      {row.url && /^https:\/\//i.test(row.url) && (
                        <>
                          {" "}
                          <a href={row.url} rel="noreferrer" target="_blank">
                            Provider’s page
                          </a>
                        </>
                      )}
                    </td>
                  </tr>
                ))}
              </tbody>
            </table>
          ) : (
            <p>No scanners.</p>
          )
        }
      </Result>
      <section className="stack tight small muted">
        <h3>What these scanners do not find</h3>
        <p>
          The hash list finds identical files only. A resized or re-saved copy of a known image is not found.
        </p>
        <p>
          ClamAV reports a zip as clean when it holds one file above the scan limit, and nothing can look
          inside an encrypted archive.
        </p>
        <p>“Nothing found” means that nothing was found. It does not mean that an object is safe.</p>
        <a
          href="https://github.com/LunarLabsLLC/Parcel/blob/main/docs/adr/0007-content-moderation.md"
          rel="noreferrer"
          target="_blank"
        >
          How Parcel moderates content
        </a>
      </section>
    </div>
  );
}
