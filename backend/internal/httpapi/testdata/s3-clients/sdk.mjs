import assert from "node:assert/strict";
import { createHash, randomBytes } from "node:crypto";
import { Readable } from "node:stream";
import {
  CopyObjectCommand,
  DeleteObjectsCommand,
  GetObjectCommand,
  HeadObjectCommand,
  ListObjectsV2Command,
  paginateListObjectsV2,
  PutObjectCommand,
  S3Client,
} from "@aws-sdk/client-s3";
import { Upload } from "@aws-sdk/lib-storage";
import { getSignedUrl } from "@aws-sdk/s3-request-presigner";

const Bucket = "files";
const big = randomBytes(12 * 1024 * 1024 + 5);

for (const forcePathStyle of [true, false]) {
  const client = new S3Client({ endpoint: process.env.ENDPOINT, region: "us-east-1", forcePathStyle });
  const prefix = forcePathStyle ? "js-path/" : "js-host/";
  const Key = `${prefix}ä b+c&d=%2F (1).txt`;
  const read = async (key, more) => {
    const out = await client.send(new GetObjectCommand({ Bucket, Key: key, ...more }));
    return Buffer.from(await out.Body.transformToByteArray());
  };

  const stored = await client.send(new PutObjectCommand({ Bucket, Key, Body: "hello", ContentType: "text/plain", Metadata: { origin: "js" } }));
  assert.equal(stored.ETag, `"${createHash("md5").update("hello").digest("hex")}"`);
  assert.equal((await read(Key)).toString(), "hello");
  assert.equal((await read(Key, { Range: "bytes=1-2" })).toString(), "el");
  const head = await client.send(new HeadObjectCommand({ Bucket, Key }));
  assert.equal(head.Metadata.origin, "js");
  assert.equal(head.ContentType, "text/plain");
  await assert.rejects(read(`${prefix}missing`), { name: "NoSuchKey" });
  await assert.rejects(client.send(new PutObjectCommand({ Bucket, Key, Body: "x", IfNoneMatch: "*" })), { name: "PreconditionFailed" });

  for (const Body of [big, Readable.from([big.subarray(0, 7_000_000), big.subarray(7_000_000)])]) {
    await new Upload({ client, params: { Bucket, Key: `${prefix}big.bin`, Body } }).done();
    assert.ok((await read(`${prefix}big.bin`)).equals(big));
  }
  await client.send(new CopyObjectCommand({ Bucket, Key: `${prefix}copy.txt`, CopySource: `${Bucket}/${encodeURIComponent(Key)}` }));
  assert.equal((await read(`${prefix}copy.txt`)).toString(), "hello");

  const download = await fetch(await getSignedUrl(client, new GetObjectCommand({ Bucket, Key }), { expiresIn: 60 }));
  assert.equal(await download.text(), "hello");
  const upload = (signer) =>
    getSignedUrl(signer, new PutObjectCommand({ Bucket, Key: `${prefix}signed.txt` }), { expiresIn: 60 }).then((url) =>
      fetch(url, { method: "PUT", body: "signed" }),
    );
  const refused = await upload(client);
  assert.equal(refused.status, 400);
  assert.match(await refused.text(), /BadDigest/);
  const signer = new S3Client({ endpoint: process.env.ENDPOINT, region: "us-east-1", forcePathStyle, requestChecksumCalculation: "WHEN_REQUIRED" });
  assert.equal((await upload(signer)).status, 200);
  assert.equal((await read(`${prefix}signed.txt`)).toString(), "signed");

  const keys = [];
  for await (const page of paginateListObjectsV2({ client, pageSize: 1 }, { Bucket, Prefix: prefix })) {
    keys.push(...(page.Contents ?? []).map((o) => o.Key));
  }
  assert.deepEqual(keys.sort(), [Key, `${prefix}big.bin`, `${prefix}copy.txt`, `${prefix}signed.txt`].sort());
  await client.send(new DeleteObjectsCommand({ Bucket, Delete: { Objects: keys.map((k) => ({ Key: k })) } }));
  assert.equal((await client.send(new ListObjectsV2Command({ Bucket, Prefix: prefix }))).KeyCount, 0);
}
console.log("@aws-sdk/client-s3 passed on Node", process.version);
