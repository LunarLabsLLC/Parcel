import { useQuery } from "@tanstack/react-query";
import { useState } from "react";
import { Button, Field, Form, Icon } from "@parcel/ui";
import { api, useOnline, type Membership, type Schema } from "../../api/client";
import { Result } from "../../api/Feedback";
import Recent from "../../auth/steps/Recent";
import { problem, refused, toast, useChange } from "../Actions";
import { lifetime } from "../data";
export function KeyLifetime({ member, user }: { member: Membership; user: Schema["User"] }) {
  const { id: org, name } = member.organization;
  const query = useQuery(lifetime(org));
  const online = useOnline();
  const [draft, set] = useState<string>();
  const value = draft ?? String(query.data?.max_key_lifetime_days ?? "");
  const days = Number(value);
  const invalid = !/^\d+$/.test(value) || days < 1 || days > 366;
  const save = useChange(
    org,
    async () =>
      api.PUT("/orgs/{org}/service-account-settings", {
        params: { path: { org } },
        body: { max_key_lifetime_days: days },
      }),
    () => toast("Saved"),
  );
  return (
    <section
      className="stack"
      style={{
        borderBlockStart: "var(--pc-border-hairline) solid var(--pc-border-subtle)",
        paddingBlockStart: "var(--pc-space-4)",
      }}
    >
      <h2>Keys of service accounts</h2>
      <Result query={query} inline>
        {(settings) =>
          member.permissions.includes("org.security.manage") ? (
            <Form
              className="stack"
              onSubmit={(e) => {
                e.preventDefault();
                if (!invalid) save.mutate();
              }}
            >
              <p>Every key of a service account expires. Whoever makes one chooses when, up to this limit.</p>
              <div className="row wrap">
                <div style={{ inlineSize: "10rem" }}>
                  <Field
                    label="Longest life"
                    inputMode="numeric"
                    value={value}
                    onChange={set}
                    isInvalid={invalid}
                    aria-describedby={invalid ? "life-error" : undefined}
                  />
                </div>
                days
                <div className="grow" />
                <Button
                  type="submit"
                  isDisabled={invalid || days === settings.max_key_lifetime_days || !online}
                  pending={save.isPending}
                >
                  Save
                </Button>
              </div>
              {invalid && (
                <span id="life-error" className="error" role="alert">
                  <Icon name="danger" variant="bold" /> Between 1 and 366 days.
                </span>
              )}
              <small>
                Between 1 and 366. Counts for keys that are made or rotated from now on. Keys that exist keep
                their date.
              </small>
              {problem(save.error)?.code === "recent_sign_in_required" ? (
                <Recent user={user} exit={save.reset} done={save.reset} />
              ) : (
                refused(save.error, "limit")
              )}
            </Form>
          ) : (
            <>
              <p>
                A key of a service account in {name} lives {settings.max_key_lifetime_days} days at most.
              </p>
              <small>Organization owners decide this limit.</small>
            </>
          )
        }
      </Result>
    </section>
  );
}
