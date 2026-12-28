import { Button as AriaButton, Tooltip, TooltipTrigger, type ButtonProps } from "react-aria-components";
import { useEffect, useState, type ReactNode } from "react";
import { Icon, type Glyph } from "../icons";
import s from "./Button.module.css";

type Props = Omit<ButtonProps, "children" | "className"> & {
  children?: ReactNode;
  icon?: Glyph;
  tip?: string;
  tipCloseDelay?: number;
  variant?: "primary" | "quiet" | "danger" | "confirm" | "link" | "muted-link" | "secondary" | "stage";
  size?: "sm" | "md" | "lg";
  className?: string;
  pending?: boolean;
};
export function Button({
  children,
  icon,
  tip,
  tipCloseDelay,
  variant = "secondary",
  size = "md",
  className = "",
  pending,
  ...props
}: Props) {
  const body = (
    <AriaButton
      {...props}
      isPending={pending}
      aria-label={props["aria-label"] ?? (!children ? tip : undefined)}
      data-variant={variant}
      data-size={size}
      data-square={!children || undefined}
      className={s.button + " " + className}
    >
      {pending && variant !== "stage" ? (
        <span className={s.spinner} role="status" aria-label="Working" />
      ) : (
        icon && <Icon name={icon} size={size === "lg" ? "md" : "sm"} />
      )}
      {children}
      {variant === "stage" && (
        <span className={s.seam}>
          <svg width="44" height="100%" viewBox="0 0 44 40" preserveAspectRatio="none" aria-hidden="true">
            <path
              d="M2 42C6 27 12 21 21 20C31 19 38 13 42 -2"
              vectorEffect="non-scaling-stroke"
              fill="none"
              stroke="var(--pc-bg-canvas)"
              strokeWidth="2"
            />
          </svg>
          {pending ? (
            <span className={s.spinner} role="status" aria-label="Working" />
          ) : (
            <Icon name="arrow-right3" size="md" />
          )}
        </span>
      )}
    </AriaButton>
  );
  return tip ? (
    <TooltipTrigger delay={600} closeDelay={tipCloseDelay}>
      {body}
      <Tooltip className={s.tip}>{tip}</Tooltip>
    </TooltipTrigger>
  ) : (
    body
  );
}

export async function copyText(value: string) {
  if (navigator.clipboard) return navigator.clipboard.writeText(value);
  const input = document.createElement("textarea");
  input.value = value;
  input.className = "sr";
  const focus = document.activeElement as HTMLElement | null;
  const parent = focus?.closest('[role="dialog"]') ?? document.body;
  parent.append(input);
  input.select();
  try {
    if (!document.execCommand("copy")) throw new Error("Clipboard unavailable");
  } finally {
    input.remove();
    focus?.focus();
  }
}

export function Copy({
  value,
  label = "Copy",
  text = false,
  primary,
  autoFocus,
}: {
  value: string | null;
  label?: string;
  text?: boolean;
  primary?: boolean;
  autoFocus?: boolean;
}) {
  const [state, set] = useState("");
  useEffect(() => {
    if (!state) return;
    const timer = setTimeout(() => set(""), state === "Copied" ? 1500 : 5000);
    return () => clearTimeout(timer);
  }, [state]);
  return (
    <>
      <Button
        size={primary ? "md" : "sm"}
        variant={primary ? "primary" : "quiet"}
        tip={label}
        autoFocus={autoFocus}
        isDisabled={value === null}
        icon={state === "Copied" ? "copy-success" : "copy"}
        onPress={async () => {
          if (value === null) return;
          try {
            await copyText(value);
            set("Copied");
          } catch {
            set("Copy failed. Select the text and copy it manually.");
          }
        }}
      >
        {text ? label : undefined}
      </Button>
      <span role="status" className={state.length > 6 ? "error" : "sr"}>
        {state}
      </span>
    </>
  );
}
