import { Field } from "@parcel/ui/core";

export function Code({
  recovery,
  error,
  busy,
  clear,
  setup,
}: {
  recovery?: boolean;
  error?: string;
  busy: boolean;
  clear: () => void;
  setup?: boolean;
}) {
  return (
    <Field
      label={
        setup
          ? "2. Enter the code the app shows"
          : recovery
            ? "Recovery code"
            : "Code from your authenticator app"
      }
      mono
      name="code"
      autoFocus
      isRequired
      isReadOnly={busy}
      autoComplete="one-time-code"
      inputMode={recovery ? "text" : "numeric"}
      spellCheck="false"
      hint={recovery ? "Each code works once." : undefined}
      placeholder={recovery ? "xxxx-xxxx-xxxx-xxxx" : "123 456"}
      pattern={recovery ? undefined : "(?:\\s*[0-9]){6}\\s*"}
      error={error}
      onChange={clear}
    />
  );
}

export function codeValue(form: HTMLFormElement) {
  return String(new FormData(form).get("code")).replace(/\s/g, "");
}

export function selectInput(form: HTMLFormElement | null, name: string) {
  requestAnimationFrame(() => {
    const input = form?.elements.namedItem(name);
    if (input instanceof HTMLInputElement) {
      input.focus();
      input.select();
    }
  });
}

export function waitMessage(until: number) {
  return (
    "Too many attempts. Try again at " +
    new Date(until).toLocaleTimeString([], { hour: "2-digit", minute: "2-digit", hourCycle: "h23" }) +
    "."
  );
}
