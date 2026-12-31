import { Fragment } from "react";

export const byteUnits = ["B", "KiB", "MiB", "GiB", "TiB"];
export function exactUnit(size: number) {
  return byteUnits.findLastIndex((_, i) => size % 1024 ** i === 0);
}
const units = [...byteUnits, "PiB"];
export function bytes(n: number) {
  const i = n < 1 ? 0 : Math.min(units.length - 1, Math.floor(Math.log(n) / Math.log(1024)));
  return (n / 1024 ** i).toLocaleString("en-US", { maximumFractionDigits: 2 }) + " " + units[i];
}
export function date(value: string, time = false) {
  const stamp = new Date(value);
  const day = stamp.toLocaleDateString("en-GB", {
    timeZone: "UTC",
    day: "numeric",
    month: "short",
    year: "numeric",
  });
  return time ? day + ", " + stamp.toISOString().slice(11, 16) + " UTC" : day;
}
export function iso(value: string) {
  return new Date(value).toISOString().replace(/\.\d+Z$/, "Z");
}
export function Time({
  value,
  absolute = false,
  day = false,
  inline,
}: {
  value: string;
  absolute?: boolean;
  day?: boolean;
  inline?: boolean;
}) {
  const seconds = Math.max(0, Math.floor((Date.now() - Date.parse(value)) / 1000));
  const unit = seconds < 60 ? "s" : seconds < 3600 ? "min" : seconds < 86400 ? "h" : "d";
  const amount = Math.floor(seconds / { s: 1, min: 60, h: 3600, d: 86400 }[unit]);
  return (
    <time dateTime={value} title={value}>
      {day
        ? date(value)
        : absolute
          ? date(value, true)
          : seconds < 10
            ? inline
              ? "just now"
              : "Just now"
            : amount + " " + unit + " ago"}
    </time>
  );
}
export function visibleName(value: string) {
  return value.replace(/\p{Default_Ignorable_Code_Point}/gu, (c, index) => {
    if (c === "\uFE0F" && /\p{Emoji}$/u.test(value.slice(0, index))) return c;
    if (
      c === "\u200D" &&
      /\p{Extended_Pictographic}[\uFE0F\p{Emoji_Modifier}]?$/u.test(value.slice(0, index)) &&
      /^\p{Extended_Pictographic}/u.test(value.slice(index + 1))
    )
      return c;
    return "[U+" + c.codePointAt(0)!.toString(16).toUpperCase().padStart(4, "0") + "]";
  });
}
export function breakable(value: string, parts: RegExp) {
  return Array.from(visibleName(value).matchAll(parts), (part) => (
    <Fragment key={part.index}>
      {part[0]}
      <wbr />
    </Fragment>
  ));
}
export function titleName(value: string) {
  const key = Array.from(visibleName(value));
  return key.length > 48 ? key.slice(0, 23).join("") + "…" + key.slice(-24).join("") : key.join("");
}
export function initials(name: string) {
  const [first, second] = name.trim().split(/\s+/);
  return (second ? first[0] + second[0] : first.slice(0, 2)).toUpperCase();
}
export function Name({
  value,
  code = false,
  title,
  wrap,
}: {
  value: string;
  code?: boolean;
  title?: string;
  wrap?: boolean;
}) {
  const text = visibleName(value);
  if (!code)
    return (
      <span className={wrap ? undefined : "truncate grow"} title={text}>
        {text}
      </span>
    );
  const extension = text.match(/(?:\.tar)?\.[^./]+$/)?.[0] ?? "";
  const stem = text.slice(0, text.length - extension.length);
  const tail = Array.from(stem).slice(-4).join("") + extension;
  return (
    <code className="filename grow" title={title ? visibleName(title) : text}>
      <span>
        <span className="truncate">
          {title && title !== value && (
            <span className="sr">{visibleName(title.slice(0, -value.length))}</span>
          )}
          {text.slice(0, -tail.length)}
        </span>
        <bdi>{tail}</bdi>
      </span>
    </code>
  );
}
