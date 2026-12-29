import { randomUUID } from "node:crypto";

const GiB = 1024 ** 3;
const size = (n) => (n === null ? null : Math.round(n * GiB));
const mark = (used, max) => [100, 90, 75].find((n) => max && used * 100 >= n * max) ?? null;
function use(used, quota, objects = 1284031, count = 2000000, held = 3.1) {
  const bytes_notice_percent = mark(used, quota);
  const objects_notice_percent = mark(objects, count);
  const highest = Math.max(bytes_notice_percent, objects_notice_percent);
  return {
    used_bytes: size(used) - size(held),
    reserved_bytes: size(held),
    object_count: objects,
    reserved_objects: 0,
    quota_bytes: size(quota),
    quota_objects: count,
    bytes_notice_percent,
    objects_notice_percent,
    quota_state: highest === 100 ? "reached" : highest ? "near_limit" : quota || count ? "ok" : "no_limit",
  };
}
function total({ own = null, allowed = 500, used = 412.6, objects = 1284031, capacity = 2000000 } = {}) {
  const limit = own && allowed ? Math.min(own, allowed) : (own ?? allowed);
  return {
    ...use(used, limit, objects, capacity),
    limit_bytes: size(limit),
    limit_objects: capacity,
    quota_bytes: size(own),
    quota_objects: null,
    instance_quota_bytes: size(allowed),
    instance_quota_objects: capacity,
  };
}

function events(sample) {
  const item = (action, name, metadata, who = "Parcel") => ({
    ...sample,
    id: randomUUID(),
    action,
    metadata,
    actor: who === "Mira Okafor" ? sample.actor : { type: "system", name: who },
    resource: { name, type: action.split(".")[0], id: null },
  });
  const changed = {
    from: { quota_bytes: size(500), quota_objects: null },
    to: { quota_bytes: size(400), quota_objects: 1500000 },
  };
  return [
    item("instance.quota_update", "Default quotas", { ...changed, kind: "organization" }),
    item("organization.quota_update", "Acme", changed, "Instance operator"),
    item("organization.own_quota_update", "Acme", changed, "Mira Okafor"),
    item("project.quota_update", "Web assets", changed, "Mira Okafor"),
    item("bucket.quota_update", "release-artifacts", changed, "Mira Okafor"),
    item("bucket.quota_notice", "release-artifacts", {
      kind: "objects",
      percent: 100,
      counted: 50000,
      quota: 50000,
    }),
    item("project.quota_notice", "Web assets", {
      kind: "bytes",
      percent: 90,
      counted: size(270),
      quota: size(300),
    }),
    item("organization.quota_notice", "Acme", {
      kind: "bytes",
      percent: 75,
      counted: size(375),
      quota: size(500),
    }),
    item(
      "bucket.recount",
      "release-artifacts",
      { before: { object_count: 45000 }, after: { object_count: 50000 } },
      "Instance operator",
    ),
  ];
}
export async function fixture(p) {
  const view = {};
  const configure = (values) => {
    for (const k of Object.keys(view)) delete view[k];
    Object.assign(view, values);
  };
  await p.route("**/api/v1/**", async (route) => {
    const req = route.request();
    const path = new URL(req.url()).pathname.slice(7);
    if (
      req.method() !== "GET" ||
      !/(?:\/usage|\/buckets(?:\/release-artifacts)?|\/audit-events|\/me|\/admin\/organizations|\/admin\/authentication|\/auth\/config)$/.test(
        path,
      )
    )
      return route.fallback();
    const response = await route.fetch();
    if (!response.ok()) return route.fulfill({ response });
    const data = await response.json();
    const { full, kind = "bytes", old, held, reader } = view;
    const update = (row, level) => {
      if (full === level || full === "all") {
        row.quota_state = "reached";
        if (kind !== "objects") row.bytes_notice_percent = 100;
        if (kind !== "bytes") row.objects_notice_percent = 100;
      }
    };
    const project = use(288.8, old ? 600 : 300, 112348, 120000);
    const bucket = use(96, old ? 550 : 125, 42100, 50000);
    update(project, "project");
    update(bucket, "bucket");
    if (path === "/me") {
      const m = data.organizations.find((m) => m.organization.slug === "acme");
      if (m) {
        update(m.organization, "organization");
        if (reader) m.permissions = m.permissions.filter((k) => k !== "quota:manage");
      }
    } else if (path === "/admin/organizations" && (view.held || view.used)) {
      const org = data.data.find((row) => row.slug === "acme");
      if (org) {
        Object.assign(org, total(view), { quota_bytes: size(450), limit_bytes: size(450) });
        data.data.push(
          ...[
            ["Eastwind", use(500, 500)],
            ["Lighthouse", use(12, null, 1140, null, 0)],
            ["Workshop", use(25, 500, 807, 2000000, 0)],
          ].map(([name, u]) => ({
            ...org,
            ...u,
            id: randomUUID(),
            name,
            slug: name.toLowerCase(),
            limit_bytes: u.quota_bytes,
            limit_objects: u.quota_objects,
          })),
        );
      }
      if (held) data.defaults.organization.quota_objects = null;
    } else if (path === "/admin/authentication" && (held || view.invite)) {
      data.registration = {
        configured: held ? "open" : "invite_only",
        effective: "invite_only",
        missing: held ? ["PARCEL_ORGANIZATION_QUOTA_OBJECTS"] : [],
      };
    } else if (path === "/auth/config" && held) data.registration = "invite_only";
    else if (path.endsWith("/audit-events") && view.activity) data.data = events(data.data[0]);
    else if (path.endsWith("/usage")) {
      if (data.total) {
        data.total = total(view);
        if (view.empty) data.data = [];
        else if (data.data[0]) Object.assign(data.data[0], project);
      } else Object.assign(data, project);
    } else if (path.endsWith("/buckets")) {
      if (view.failed)
        return route.fulfill({
          status: 503,
          json: { status: 503, title: "Buckets unavailable", code: "unavailable" },
        });
      if (data.data[0]) {
        Object.assign(data.data[0], bucket);
        if (view.attached)
          data.data.push({
            ...data.data[0],
            name: "archive",
            id: randomUUID(),
            attachment: {},
            used_bytes: size(18),
          });
      }
    } else if (path.endsWith("/release-artifacts")) Object.assign(data, bucket);
    return route.fulfill({ response, json: data });
  });
  return configure;
}
