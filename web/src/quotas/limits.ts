import { bytes } from "@parcel/ui/core";
import type { Schema } from "../api/client";
export type Limits = Schema["DefaultQuota"];
export type Total = Schema["StorageUse"];
export type Project = Schema["ProjectUse"];
export type Instance = Schema["InstanceOrganization"];
export type Use = Pick<
  Project,
  | keyof Limits
  | "used_bytes"
  | "reserved_bytes"
  | "deleting_bytes"
  | "reserved_objects"
  | "object_count"
  | "bytes_notice_percent"
  | "objects_notice_percent"
> &
  Partial<Pick<Total, "limit_bytes" | "limit_objects">>;
export const deletionTime =
  "A deleted object frees its room after about five minutes, or up to an hour if someone is downloading it.";
export const kinds = ["bytes", "objects"] as const;
export type Kind = (typeof kinds)[number];
export const noun = (kind: Kind) => (kind === "bytes" ? "storage" : "object");
export const format = (kind: Kind, n: number) => (kind === "bytes" ? bytes(n) : n.toLocaleString("en-US"));
export const value = (kind: Kind, n: number) =>
  format(kind, n) + (kind === "objects" ? (n === 1 ? " object" : " objects") : "");
export const limit = (use: Use, kind: Kind) =>
  "limit_bytes" in use ? (use[`limit_${kind}`] ?? null) : use[`quota_${kind}`];
export function facts(use: Use, kind: Kind) {
  const stored = kind === "bytes" ? use.used_bytes : use.object_count;
  const held = use[`reserved_${kind}`];
  const deleting = kind === "bytes" ? (use.deleting_bytes ?? 0) : 0;
  const count = stored + held + deleting;
  const max = limit(use, kind);
  const mark = use[`${kind}_notice_percent`];
  const share = max ? Math.floor((count * 100) / max) : 0;
  return {
    stored,
    held,
    deleting,
    count,
    max,
    mark,
    share,
    room: max === null ? Infinity : Math.max(0, max - count),
  };
}
export function comparison(use: Use, kind: Kind) {
  const { count, max } = facts(use, kind);
  const supplied = format(kind, count);
  if (!max) return supplied;
  const cap = format(kind, max);
  const unit = kind === "bytes" && cap.split(" ")[1];
  return (unit && supplied.endsWith(" " + unit) ? supplied.split(" ")[0] : supplied) + " of " + cap;
}
export function reached(u?: Pick<Use, "bytes_notice_percent" | "objects_notice_percent">) {
  return kinds.find((k) => u?.[`${k}_notice_percent`] === 100);
}
export function lastMark(marks: number[]) {
  return Math.max(...marks.filter((n) => n < 100), 0) || 100;
}
export function lessRoom(use: Use, kind: Kind, parents: { name: string; use: Use }[]) {
  const room = facts(use, kind).room;
  if (!Number.isFinite(room)) return;
  let least = room;
  let where: string | undefined;
  for (const parent of parents) {
    const left = facts(parent.use, kind).room;
    if (left < least) {
      least = left;
      where = parent.name;
    }
  }
  return where && where + " has less room: " + value(kind, least);
}
export function changes(before: Limits, after: Limits) {
  return {
    ...(before.quota_bytes !== after.quota_bytes && {
      quota_bytes: after.quota_bytes,
      expected_quota_bytes: before.quota_bytes,
    }),
    ...(before.quota_objects !== after.quota_objects && {
      quota_objects: after.quota_objects,
      expected_quota_objects: before.quota_objects,
    }),
  };
}
export function parseLimit(input: string, factor = 1) {
  if (!input.trim()) return null;
  const n = Number(input) * factor;
  return /^\d+(?:\.\d+)?$/.test(input.trim()) && Number.isSafeInteger(n) && n > 0 ? n : NaN;
}
