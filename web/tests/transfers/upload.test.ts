import { expect, test } from "bun:test";
import { MiB, content, multipart, partSize, verify } from "../../src/transfers/upload";

test("content requests round-trip literal object names", () => {
  for (const key of ["2024", "a//b/", "notes ?#%+東京.txt", "one\ntwo"]) {
    const url = new URL(content(key), "https://parcel.example");
    expect(url.pathname).toBe("/objects/content");
    expect(url.searchParams.get("key")).toBe(key);
  }
});

test("simple uploads respect the smaller of the instance and client limits", () => {
  const file = new File([new Uint8Array(16 * MiB)], "image");
  expect(multipart({ file, maxBody: 16 * MiB })).toBe(false);
  expect(multipart({ file, maxBody: 15 * MiB })).toBe(true);
  expect(multipart({ file, maxBody: 20 * MiB, upload: "existing" })).toBe(true);
});

test("multipart respects the request ceiling and the 10,000 part cap", () => {
  expect(partSize({ size: 17 * MiB }, 20 * MiB)).toBe(8 * MiB);
  expect(partSize({ size: 17 * MiB }, 6 * MiB)).toBe(6 * MiB);
  expect(partSize({ size: 80001 * MiB }, 64 * MiB)).toBe(9 * MiB);
  expect(() => partSize({ size: 80001 * MiB }, 8 * MiB)).toThrow("upload limit");
  expect(() => partSize({ size: 17 * MiB }, 4 * MiB)).toThrow("upload limit");
});

test("resume rejects changed bytes or truncated parts before sending more data", async () => {
  const original = new File(["catalog"], "source");
  const checksum_sha256 = new Bun.CryptoHasher("sha256").update("catalog").digest("hex");
  const parts = [{ number: 1, size: 7, checksum_sha256, uploaded_at: "2026-01-01T00:00:00Z" }];
  await verify(original, parts, 8 * MiB);
  for (const text of ["Catalog", "cat"])
    await expect(verify(new File([text], "source"), parts, 8 * MiB)).rejects.toThrow("different file");
});

test("resume uses the part size already stored by another client", async () => {
  const first = new Uint8Array(6 * MiB);
  const source = new File([first, "remaining"], "archive");
  const checksum_sha256 = new Bun.CryptoHasher("sha256").update(first).digest("hex");
  const parts = [{ number: 1, size: first.length, checksum_sha256, uploaded_at: "2026-01-01T00:00:00Z" }];
  expect(await verify(source, parts, 16 * MiB)).toBe(first.length);
});
