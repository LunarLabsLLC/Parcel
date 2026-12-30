import { expect, test } from "bun:test";
import {
  changes,
  comparison,
  facts,
  lastMark,
  lessRoom,
  parseLimit,
  reached,
  type Use,
} from "../../src/quotas/limits";
const sample: Use = {
  quota_bytes: 2048,
  quota_objects: 50,
  used_bytes: 1024,
  reserved_bytes: 512,
  deleting_bytes: 0,
  object_count: 32,
  reserved_objects: 18,
  bytes_notice_percent: 70,
  objects_notice_percent: 100,
};
test("each figure counts reservations and keeps the server mark distinct from the percentage", () => {
  expect(facts(sample, "bytes")).toMatchObject({ share: 75, mark: 70, count: 1536, room: 512 });
  expect(facts(sample, "objects")).toMatchObject({ share: 100, mark: 100, count: 50, room: 0 });
  expect(facts({ ...sample, deleting_bytes: 512 }, "bytes")).toMatchObject({
    count: 2048,
    share: 100,
    room: 0,
  });
  expect(lastMark([60, 85, 100])).toBe(85);
  expect(lastMark([100])).toBe(100);
  expect(reached(sample)).toBe("objects");
  expect(reached({ ...sample, bytes_notice_percent: 100 })).toBe("bytes");
});
test("the effective quota governs the organization even after an operator lowers the limit", () => {
  const over = { ...sample, limit_bytes: 1024, limit_objects: null };
  expect(facts(over, "bytes")).toMatchObject({ max: 1024, share: 150, room: 0 });
  expect(comparison(over, "objects")).toBe("50");
  expect(lessRoom(sample, "bytes", [{ name: "Acme", use: over }])).toBe("Acme has less room: 0 B");
  expect(lessRoom(sample, "bytes", [{ name: "Acme", use: sample }])).toBeUndefined();
  expect(lessRoom({ ...sample, quota_bytes: null }, "bytes", [{ name: "Acme", use: over }])).toBeUndefined();
});
test("a patch preserves an old value above the operator limit and distinguishes clearing it", () => {
  expect(changes(sample, { ...sample, quota_objects: 100 })).toEqual({
    quota_objects: 100,
    expected_quota_objects: 50,
  });
  expect(changes(sample, { ...sample, quota_bytes: null })).toEqual({
    quota_bytes: null,
    expected_quota_bytes: 2048,
  });
  expect(changes(sample, sample)).toEqual({});
});
test("an empty field clears the quota and storage converts to positive whole bytes", () => {
  expect(parseLimit(" ")).toBeNull();
  expect(parseLimit("1.5", 1024)).toBe(1536);
  for (const value of ["0", "-10", "1.5", "1e6", "1_024", "9999999999999999"])
    expect(parseLimit(value)).toBeNaN();
});
