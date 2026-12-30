import { Link, useBlocker } from "@tanstack/react-router";
import { useMutation, useQuery } from "@tanstack/react-query";
import { useEffect, useRef, useState } from "react";
import { Button, Choose, Field, Icon, Notice, Panel, Status, initials } from "@parcel/ui";
import {
  api,
  ApiError,
  buckets,
  client,
  refresh,
  useCollection,
  useOnline,
  type Bucket,
  type Membership,
} from "../../api/client";
import { Denied, Failure, Owners, Result } from "../../api/Feedback";
import { Header } from "../../shell/Header";
import { policyPath, type Workspace } from "../../shell/location";
import { projectPath } from "../model";
import { settingsQuery } from "../rules";
import {
  choices,
  delta,
  display,
  groups,
  inheritance,
  labels,
  locked,
  review,
  type Patch,
  type Rule,
  type Value,
  type View,
} from "./model";
import shared from "../Sharing.module.css";
import s from "./Settings.module.css";

const manage = "shares.settings.manage";
type Scope = { member: Membership; w?: Workspace };
export default function Settings({ member, w }: Scope) {
  const edit = member.permissions.includes(manage);
  const read = edit || !!w?.can("shares.create");
  const org = member.organization.id;
  const current = useQuery({ ...settingsQuery(org, w), enabled: read });
  const above = useQuery({ ...settingsQuery(org), enabled: !!w && edit });
  const list = useCollection(buckets(org, w?.project.id ?? ""), !!w?.can("bucket:read") && read);
  if (!read) return <Denied permission={manage} />;
  return (
    <div className={"scroll " + s.page}>
      <Result
        query={current}
        inline
        layout="rules"
        permission={manage}
        failure={w ? "The sharing settings could not be loaded." : "The sharing policy could not be loaded."}
      >
        {(view) => (
          <>
            {w && edit && (
              <Failure
                error={above.error}
                failure="The sharing policy could not be loaded."
                retry={above.refetch}
                permission={manage}
              />
            )}
            <Editor
              member={member}
              w={w}
              view={view}
              parent={w ? above.data : undefined}
              edit={edit}
              items={list.data ?? []}
              fetching={list.isPending && !!w?.can("bucket:read")}
              bucketError={list.error}
              retry={list.refetch}
            />
          </>
        )}
      </Result>
    </div>
  );
}
type Props = Scope & {
  view: View;
  parent?: View;
  items: Bucket[];
  edit: boolean;
  fetching: boolean;
  bucketError: Error | null;
  retry: () => void;
};
function Editor({ member, w, edit, view, parent, items, fetching, bucketError, retry }: Props) {
  const org = member.organization;
  const project = w?.project;
  const name = project?.name ?? org.name;
  const kind = w ? "settings" : "policy";
  const [draft, set] = useState<Patch>({});
  const [base, start] = useState<string | null>();
  const [changed, warn] = useState(false);
  const [confirm, show] = useState(false);
  const [saved, toast] = useState(false);
  const feedback = useRef<HTMLDivElement>(null);
  const table = useRef<HTMLTableElement>(null);
  const online = useOnline();
  const patch = delta(view.settings, draft);
  const dirty = !!Object.keys(patch).length;
  const job = useMutation({
    onMutate: () => {
      toast(false);
      warn(false);
    },
    mutationFn: async (save: boolean) => {
      const path = { org: org.id };
      if (!save) {
        const [current, above] = await Promise.all([
          client.fetchQuery(settingsQuery(org.id, w)),
          w ? client.fetchQuery(settingsQuery(org.id)) : undefined,
        ]);
        const stale =
          current.updated_at !== (base === undefined ? view.updated_at : base) ||
          current.updated_at !== view.updated_at ||
          above?.updated_at !== parent?.updated_at ||
          JSON.stringify(current.effective) !== JSON.stringify(view.effective);
        start(current.updated_at);
        warn(stale);
        show(!stale);
        return;
      }
      return w
        ? (
            await api.PATCH("/orgs/{org}/projects/{project}/share-settings", {
              params: { path: projectPath(w) },
              body: patch,
            })
          ).data!
        : (await api.PATCH("/orgs/{org}/share-settings", { params: { path }, body: patch })).data!;
    },
    onSuccess: (result) => {
      if (!result) return;
      client.setQueryData(settingsQuery(org.id, w).queryKey, result);
      void refresh(w?.base ?? "/orgs/" + org.id);
      set({});
      start(undefined);
      warn(false);
      show(false);
      toast(true);
    },
    onError: () => show(false),
  });
  useEffect(() => {
    if (saved) {
      const timer = setTimeout(() => toast(false), 3500);
      return () => clearTimeout(timer);
    }
  }, [saved]);
  useBlocker({
    disabled: !dirty,
    shouldBlockFn: () => !window.confirm("Discard your unsaved sharing changes?"),
    enableBeforeUnload: dirty,
  });
  const disabled = !online || job.isPending || !!(w && edit && !parent);
  const issue = job.error instanceof ApiError ? job.error.problem : undefined;
  useEffect(() => {
    if (job.isPending || (!changed && !job.error)) return;
    const frame = requestAnimationFrame(() => {
      const target =
        feedback.current ?? table.current?.querySelector<HTMLElement>("[data-invalid] :is(input,button)");
      target?.focus({ preventScroll: true });
      target?.scrollIntoView({ block: "center" });
    });
    return () => cancelAnimationFrame(frame);
  }, [changed, job.error, job.isPending]);
  const itemsChanged = review(view, patch, parent);
  const setValue = (key: Rule, value: Value) => {
    toast(false);
    if (!dirty) start(view.updated_at);
    set(delta(view.settings, { ...draft, [key]: value }));
    job.reset();
  };
  function control(key: Rule) {
    const label = labels[key];
    const value = key in draft ? draft[key] : view.settings[key];
    const savedValue = view.settings[key];
    const applied = view.effective[key];
    const restrictive = locked(key, parent?.effective, org.name);
    const ignored = savedValue !== null && savedValue !== applied;
    const { first, reason } = inheritance(key, view, w ? org.name : undefined, parent);
    const problem = issue?.errors?.find((e) => e.field === key)?.detail;
    const list = choices(key, view, parent, draft, items);
    const longest = parent?.effective.max_expires_in_seconds;
    const off = disabled || !!restrictive;
    const hint = list.some((o) => o.disabled)
      ? key === "default_expires_in_seconds"
        ? "Longer than the longest lifetime."
        : key === "visibility"
          ? "A password is required."
          : undefined
      : undefined;
    return (
      <div
        className={
          key === "date_pattern" && value && value !== "none" ? "stack tight " + s.pattern : "stack tight"
        }
      >
        {restrictive ? (
          <span className={"row " + s.lock}>
            <Icon name="lock" />
            {restrictive}
          </span>
        ) : key === "folder" ? (
          <Field
            mono
            hiddenLabel
            label={label}
            isDisabled={off}
            placeholder={first}
            value={String(value ?? "")}
            onChange={(v) => setValue(key, v || null)}
            error={problem}
          />
        ) : key === "default_bucket_id" && bucketError ? (
          <Failure error={bucketError} retry={retry} permission="bucket:read" />
        ) : key === "default_bucket_id" && fetching ? (
          <small role="status">Loading buckets…</small>
        ) : key === "default_bucket_id" && !items.length ? (
          <div className={"row wrap " + s.lock}>
            This project has no bucket.{" "}
            {w?.can("bucket:create") && (
              <Link to={w.root + "/storage"} search={{ create: "1" }}>
                Create bucket
              </Link>
            )}
          </div>
        ) : (
          <Choose
            hint={hint}
            hiddenLabel
            label={label}
            disabled={off}
            error={problem}
            value={value == null ? "inherit" : String(value)}
            options={[{ id: "inherit", label: first }, ...list]}
            onChange={(id) => setValue(key, list.find((o) => o.id === id)?.value ?? null)}
          />
        )}
        {reason && <small>{reason}</small>}
        {ignored && w && (
          <small>This project’s own value, {display(key, savedValue, items)}, is not used.</small>
        )}
        {key === "max_expires_in_seconds" &&
          (!w ? (
            <small>
              {org.kind === "personal"
                ? "No link of yours can live longer."
                : "Nobody in " + org.name + " can make a link that lives longer."}{" "}
              Public buckets and CDN zones are not share links and do not expire.
            </small>
          ) : (
            !!longest && (
              <small>
                {parent?.sources[key] === "organization" ? org.name : "This instance"} allows at most{" "}
                {display(key, longest)}.
              </small>
            )
          ))}
        {key === "visibility" && !reason && !restrictive && hint && (
          <small>
            {parent?.effective.require_password
              ? org.name + " requires a password."
              : "A password is required."}
          </small>
        )}
        {key === "date_pattern" && <small>Dates are in UTC.</small>}
        {key === "require_revocable_links" && !restrictive && (!w || !(value ?? applied)) && (
          <small>
            A signed URL cannot be revoked one by one. It lives as long as a share link may, and seven days at
            most.
          </small>
        )}
        {key === "share_attached_files" && (
          <small>Counts for attached buckets. A bucket can choose for itself.</small>
        )}
      </div>
    );
  }
  const sections = groups(!!w, org.kind === "personal");
  const scope = project ? "in " + name : "in every project of " + name;
  return (
    <>
      {edit && (
        <Header>
          <Button
            variant="primary"
            isDisabled={!dirty || disabled}
            pending={job.isPending && !confirm}
            onPress={() => job.mutate(false)}
          >
            Save changes
          </Button>
        </Header>
      )}
      {(changed || (job.error && !issue?.errors?.length)) && (
        <div ref={feedback} tabIndex={-1}>
          {changed ? (
            <Notice tone="caution">These settings changed while this page was open.</Notice>
          ) : (
            <Failure
              error={job.error}
              permission={manage}
              failure={
                issue && issue.status >= 500
                  ? w
                    ? "The sharing settings were not saved. Your choices are kept."
                    : "The sharing policy was not saved. Your choices are kept."
                  : undefined
              }
            />
          )}
        </div>
      )}
      {!online && edit && (
        <p className="small muted">
          Your choices are kept. You can save them when Parcel is connected again.
        </p>
      )}
      <table ref={table} className={s.rules} data-project={!!w || undefined} aria-label={"Sharing " + kind}>
        <thead>
          <tr>
            <th scope="col">Rule</th>
            {w && (
              <>
                <th scope="col">Applies here</th>
                <th scope="col">From</th>
              </>
            )}
            {edit && <th scope="col">{w ? "In this project" : "Value"}</th>}
          </tr>
        </thead>
        {sections.map(([group, keys]) => (
          <tbody key={group}>
            <tr className={s.group}>
              <th scope="rowgroup" colSpan={w ? (edit ? 4 : 3) : 2}>
                {group}
              </th>
            </tr>
            {keys.map((key) => {
              const from = view.sources[key];
              return (
                <tr key={key} data-rule={key}>
                  <th scope="row">{labels[key]}</th>
                  {w && (
                    <>
                      <td
                        className={
                          key === "date_pattern" && view.effective[key] !== "none" ? s.pattern : undefined
                        }
                      >
                        {display(key, view.effective[key], items)}
                      </td>
                      <td className={s.source}>
                        {key in patch ? (
                          <span className="muted">Not saved</span>
                        ) : from === "organization" ? (
                          <span className="row">
                            <span className="tile">{initials(org.name)}</span>
                            {org.name}
                          </span>
                        ) : from === "project" ? (
                          <span className={s.project}>This project</span>
                        ) : (
                          "Parcel’s default"
                        )}
                      </td>
                    </>
                  )}
                  {edit && <td>{control(key)}</td>}
                </tr>
              );
            })}
          </tbody>
        ))}
      </table>
      <footer className="stack tight small">
        {w ? (
          edit ? (
            <Link to={policyPath(org)}>Sharing policy of {org.name}</Link>
          ) : (
            <Owners permission={manage} />
          )
        ) : (
          <>
            {org.kind !== "personal" && (
              <p>
                A project can always be stricter: a shorter longest lifetime, a required password, no signed
                URLs, or no choice for members.
              </p>
            )}
            <p>Where quick shares go is set in each project.</p>
            <p>Whether files of attached storage may be shared is set in each project, or for one bucket.</p>
          </>
        )}
      </footer>
      {saved && (
        <div role="status" className={shared.toast}>
          Sharing {kind} saved
        </div>
      )}
      {confirm && (
        <Panel
          title={"Save the sharing " + kind + " of “" + name + "”?"}
          close={() => {
            show(false);
            job.reset();
          }}
          locked={job.isPending}
        >
          <table aria-label="Changes" className={s.review}>
            <thead>
              <tr>
                <th scope="col">Rule</th>
                <th scope="col">Now</th>
                <th scope="col">After</th>
              </tr>
            </thead>
            <tbody>
              {itemsChanged.map(({ key, now, looser, stops }) => (
                <tr key={key}>
                  <th scope="row">{labels[key]}</th>
                  <td>{display(key, now, items)}</td>
                  <td>
                    {patch[key] === null && key !== "default_bucket_id"
                      ? w && key !== "share_attached_files"
                        ? org.name + "’s value"
                        : "Parcel’s default"
                      : display(key, patch[key]!, items)}
                    {(looser || stops) && (
                      <Status tone="caution" icon="warning">
                        {looser ? "Looser" : "Stops links"}
                      </Status>
                    )}
                  </td>
                </tr>
              ))}
            </tbody>
          </table>
          {itemsChanged.map(({ key, stops }) => stops && <p key={key}>{stops}</p>)}
          <div className="stack tight small">
            <p>Counts for links created from now on, {scope}.</p>
            <p>
              Links that exist stay as they are. A later expiry or a removed password on one of them must fit
              the new rules.
            </p>
            <p>A key that asks for a longer lifetime gets the longest one instead.</p>
            <p>
              An upload tool that asks for more than the new rules allow is refused and shows Parcel’s
              message.
            </p>
          </div>
          <div className="actions">
            <Button
              isDisabled={job.isPending}
              onPress={() => {
                show(false);
                job.reset();
              }}
            >
              Cancel
            </Button>
            <Button
              variant="primary"
              pending={job.isPending}
              isDisabled={disabled || !dirty}
              onPress={() => job.mutate(true)}
            >
              Save {kind}
            </Button>
          </div>
        </Panel>
      )}
    </>
  );
}
