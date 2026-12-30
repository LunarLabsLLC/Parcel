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
    deleting_bytes: 0,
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
    ...(who !== "Mira Okafor" && { ip: null, project_id: null, user_agent: "" }),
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
      view.live ||
      req.method() !== "GET" ||
      !/(?:\/usage|\/buckets(?:\/release-artifacts)?|\/audit-events|\/me|\/admin\/organizations|\/admin\/authentication|\/auth\/config)$/.test(
        path,
      )
    )
      return route.fallback();
    const url = new URL(req.url());
    const more = view.paged && url.searchParams.get("cursor") === "next";
    if (more) url.searchParams.delete("cursor");
    const response = await route.fetch({ url: url.href });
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
    const project = use(Math.min(288.8, view.used ?? 288.8), old ? 600 : 300, 112348, 120000);
    const bucket = use(96, old ? 550 : 125, 42100, 50000);
    update(project, "project");
    update(bucket, "bucket");
    if (full === "bucket" || full === "all") {
      bucket.quota_bytes = bucket.used_bytes + bucket.reserved_bytes;
      if (kind === "both") bucket.quota_objects = bucket.object_count;
    }
    if (path === "/me") {
      if (view.owner || reader) data.user.instance_admin = false;
      const m = data.organizations.find((m) => m.organization.slug === "acme");
      if (m) {
        update(m.organization, "organization");
        if (view.suspended) {
          m.organization.suspended = true;
          m.organization.suspension_notice = "Contact the operator to review your storage agreement.";
        }
        if (view.setup) m.two_step_setup_needed = m.organization.requires_two_step = true;
        if (view.restricted) m.permissions = m.permissions.filter((k) => k !== "project:read");
        if (reader) m.permissions = m.permissions.filter((k) => k !== "quota:manage");
      }
    } else if (path === "/admin/organizations" && (view.held || view.used)) {
      const org = data.data.find((row) => row.slug === "acme");
      if (org) {
        Object.assign(org, total({ ...view, own: 450, capacity: held ? null : 2000000 }), {
          quota_bytes: size(450),
          project_count: 5,
        });
        data.data.push(
          ...[
            ["Eastwind", use(500, 500)],
            ["Lighthouse", use(12, null, 1140, null, 0)],
            ["Northstar Publishing", use(35, 250, 2200, 50000, 0)],
            ["Workshop", use(25, 500, 807, 2000000, 0)],
          ].map(([name, u]) => ({
            ...org,
            ...u,
            id: randomUUID(),
            name,
            slug: name.toLowerCase().replaceAll(" ", "-"),
            suspended: name === "Workshop",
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
        if (view.empty || !data.data.length) {
          data.data = [];
          data.project_count = 0;
          if (view.restricted) data.total = total(view);
          return route.fulfill({ response, json: data });
        }
        data.total = total(view);
        if (view.deleting) {
          data.total.deleting_bytes = size(2);
          data.total.used_bytes -= size(2);
        }
        const first = data.data[0];
        Object.assign(first, project, { bucket_count: view.attached ? 5 : 1 });
        if (view.paged) {
          const rows = [
            ["Android builds", use(70, 70, 64000, 80000, 0)],
            ["Image processing", use(41, 50, 57108, 60000, 0)],
            ["Customer onboarding documentation and translations", use(9, 64, 2942, null, 0)],
            ["Product design", use(40, null, 18850, null, 0)],
          ].map(([name, usage]) => ({
            ...first,
            ...usage,
            id: randomUUID(),
            bucket_count: 2,
            name,
            slug: name.toLowerCase().replaceAll(" ", "-"),
          }));
          data.project_count = rows.length + 1;
          data.data = more ? rows.slice(2) : [first, ...rows.slice(0, 2)];
          data.next_cursor = more ? null : "next";
        }
      } else Object.assign(data, project);
    } else if (path.endsWith("/buckets")) {
      if (view.failed)
        return route.fulfill({
          status: 503,
          json: { status: 503, title: "Buckets unavailable", code: "unavailable" },
        });
      if (data.data[0]) {
        const first = data.data[0];
        Object.assign(first, bucket);
        if (view.attached || view.list) {
          const additional = (name, used, objects, visibility = "private") => ({
            ...first,
            ...use(used, null, objects, null, 0),
            name,
            visibility,
            id: randomUUID(),
          });
          data.data.push(
            additional("site-images", 112, 50200, "public"),
            additional("preview-builds", 73, 12841),
            additional("public-documentation-downloads", 7.8, 7207, "public"),
            {
              ...additional("archive", 18, 314),
              attachment: {
                endpoint: "https://s3.example.org",
                region: "us-east-1",
                bucket: "archive",
                prefix: "",
                path_style: false,
                access_key_hint: "",
                trusted: true,
                shareable: false,
                sync_state: "ready",
                last_error: null,
                synced_at: first.created_at,
                last_attempt_at: first.created_at,
                found_objects: 314,
                skipped_objects: 0,
              },
            },
          );
        }
      }
    } else if (path.endsWith("/release-artifacts")) Object.assign(data, bucket);
    return route.fulfill({ response, json: data });
  });
  return configure;
}
