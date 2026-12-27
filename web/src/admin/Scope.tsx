import { Icon, Panel, Notice, Button, Field } from "@parcel/ui";
import type { ComponentProps, ReactNode } from "react";
import { ApiError, NotSent } from "../api/client";
import s from "./Admin.module.css";
import { Failure } from "../api/Feedback";

export function ScopedPanel(props: ComponentProps<typeof Panel>) {
  return (
    <Panel
      {...props}
      eyebrow={
        <small className="row">
          <Icon name="shield-security" />
          Instance administration · {location.host}
        </small>
      }
    />
  );
}
export function NoteField({ value = "", hint, ...props }: ComponentProps<typeof Field>) {
  return (
    <Field
      {...props}
      value={value}
      rows={4}
      maxLength={2000}
      hint={hint + (value.length >= 1800 ? " " + value.length.toLocaleString() + " / 2,000" : "")}
    />
  );
}
export function Refusal({
  error,
  reload,
  label,
  subject = "decision",
  children,
}: {
  error?: Error | null;
  reload?: () => void;
  label?: string;
  subject?: "decision" | "change" | "suspension";
  children?: ReactNode;
}) {
  if (!error && !children) return null;
  const p = error instanceof ApiError ? error.problem : undefined;
  if (p && p.status !== 409 && !children && !p.code?.includes("attestation"))
    return <Failure error={error ?? null} />;
  const locked = p?.code === "public_exposure_locked" || p?.code === "attestation_forbidden";
  const message =
    subject === "suspension"
      ? "The suspension may have been lifted."
      : "The " + subject + " may have been saved.";
  return (
    <Notice tone={children || p?.status === 409 ? "caution" : "danger"}>
      <div className={"stack " + s.refusal}>
        <div>
          {children ||
            (locked ? (
              <>
                {error!.message
                  .split(/(PARCEL_CLOUDFLARE_ATTESTATION|PARCEL_PUBLIC_EXPOSURE)/)
                  .map((part, i) => (i % 2 ? <code key={part}>{part}</code> : part))}{" "}
                The configuration changed since this page was loaded.
              </>
            ) : p || error instanceof NotSent ? (
              error?.message
            ) : (
              "Parcel got no answer. " + message
            ))}
        </div>
        {reload && (
          <Button size="sm" onPress={reload}>
            {label}
          </Button>
        )}
      </div>
    </Notice>
  );
}
