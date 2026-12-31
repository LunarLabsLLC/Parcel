import { useState } from "react";
import { Link } from "@tanstack/react-router";
import { useQuery } from "@tanstack/react-query";
import { Button, Notice, Tag, Time, date, useMedia } from "@parcel/ui";
import { api, ApiError, useOnline, useSingleMutation, type Schema } from "../../api/client";
import { Result } from "../../api/Feedback";
import { signIn } from "../../auth/steps/Terms";
import { toast } from "../../organization/Actions";
import { Header } from "../../shell/Header";
import { deviceName } from "../security/device";
import { EndOthers, path, removeSessions, useEndOthers } from "./EndOthers";
import s from "./Sessions.module.css";

function SessionRow({
  session,
  phone,
  compact,
  busy,
}: {
  session: Schema["Session"];
  phone: boolean;
  compact: boolean;
  busy: boolean;
}) {
  const online = useOnline();
  const [expanded, expand] = useState(false);
  const { id, ip, user_agent, created_at, expires_at, last_seen_at, current } = session;
  const name = deviceName(user_agent, "an unknown browser");
  const label = name + (ip ? ", " + ip : "") + ", signed in " + date(created_at, true);
  const address = ip ? <code>{ip}</code> : "–";
  const signedIn = <Time absolute value={created_at} />;
  const expires = <Time day value={expires_at} />;
  const revoke = useSingleMutation({
    mutationFn: async () => {
      try {
        await api.DELETE("/me/sessions/{session_id}", { params: { path: { session_id: id } } });
      } catch (error) {
        if (!(error instanceof ApiError && error.problem.status === 404)) throw error;
        return false;
      }
      return true;
    },
    onSuccess: (ended) => {
      if (ended) toast("Signed out " + name + ".");
      return removeSessions(id);
    },
  });
  const details = compact && expanded;
  return (
    <tbody>
      <tr>
        <th scope="row">
          <div className="row tight">
            {compact && (
              <Button
                size="sm"
                variant="quiet"
                aria-expanded={expanded}
                icon={expanded ? "arrow-up3" : "arrow-down4"}
                tip={"Details for " + label}
                onPress={() => expand(!expanded)}
              />
            )}
            {name[0].toUpperCase() + name.slice(1)}
          </div>
        </th>
        {!phone && <td>{address}</td>}
        {!phone && <td>{signedIn}</td>}
        <td>
          <Time value={last_seen_at} />
        </td>
        {!compact && <td>{expires}</td>}
        <td>
          {current ? (
            <Tag>This browser</Tag>
          ) : (
            <Button
              size="sm"
              variant="quiet"
              aria-label={"Sign out " + label}
              tip={!online ? "Connection lost." : undefined}
              isDisabled={!online || busy}
              pending={revoke.isPending}
              onPress={() => revoke.mutate()}
            >
              Sign out
            </Button>
          )}
        </td>
      </tr>
      {(details || revoke.isError) && (
        <tr>
          <td colSpan={phone ? 3 : compact ? 5 : 6}>
            {details && (
              <dl className={s.details}>
                {phone && (
                  <>
                    <dt>Address</dt>
                    <dd>{address}</dd>
                    <dt>Signed in</dt>
                    <dd>{signedIn}</dd>
                  </>
                )}
                <dt>Expires</dt>
                <dd>{expires}</dd>
              </dl>
            )}
            {revoke.isError && (
              <p className="error" role="alert">
                This session was not signed out. Try again.
              </p>
            )}
          </td>
        </tr>
      )}
    </tbody>
  );
}

export default function Sessions({ email }: { email: string }) {
  const list = useQuery({
    queryKey: [path],
    queryFn: async ({ signal }) => (await api.GET(path, { signal })).data!,
    gcTime: 0,
  });
  const end = useEndOthers();
  const phone = useMedia("(max-width: 47.9375rem)");
  const compact = useMedia("(max-width: 63.9375rem)");
  const denied = list.error instanceof ApiError && list.error.problem.status === 403;
  const action = <EndOthers action={end} primary disabled={denied} />;
  return (
    <div className={"scroll " + s.page}>
      {phone ? (
        <div className="content">{action}</div>
      ) : (
        <Header>
          <div className={s.action}>{action}</div>
        </Header>
      )}
      {end.isSuccess && (
        <div className={s.result}>
          <Notice tone="success">
            <strong>{end.data}</strong> API keys and S3 access keys still work.
          </Notice>
        </div>
      )}
      <Result query={list} layout="table" failure="The sessions could not be read.">
        {({ data }) => (
          <>
            {data.length > 0 && (
              <table className={s.sessions}>
                <caption className="sr">Sessions of {email}</caption>
                <thead>
                  <tr>
                    <th>Browser</th>
                    {!phone && <th>Address</th>}
                    {!phone && <th>Signed in</th>}
                    <th>Last active</th>
                    {!compact && <th>Expires</th>}
                    <th>
                      <span className="sr">Actions</span>
                    </th>
                  </tr>
                </thead>
                {data.map((session) => (
                  <SessionRow
                    key={session.id}
                    session={session}
                    phone={phone}
                    compact={compact}
                    busy={end.isPending}
                  />
                ))}
              </table>
            )}
            <div className="status">
              {data.length === 0 ? (
                "No sessions to show."
              ) : data.length === 1 && data[0].current ? (
                <span className="small">No other session is signed in.</span>
              ) : (
                data.length + (data.length === 1 ? " session" : " sessions")
              )}
            </div>
          </>
        )}
      </Result>
      <section className={"content " + s.steps}>
        <h2>If someone else may be signed in as you</h2>
        <ol className="stack">
          <li>Sign out all other sessions, with the button above.</li>
          <li>
            In <Link to="/account/security">Sign-in and security</Link>, change your password. Remove any
            passkey, authenticator app or {signIn} provider that you did not add.
          </li>
          <li>Revoke any API key and S3 access key that you did not create. Signing out ends no key.</li>
          <li>
            If you are signed out again right away, sign in again and tick “Sign out all other sessions” on
            the {signIn} screen. That signs everyone else out in the moment you are signed in. If you still
            cannot stay signed in, ask the operator of {location.host} to sign you out everywhere.
          </li>
        </ol>
      </section>
    </div>
  );
}
