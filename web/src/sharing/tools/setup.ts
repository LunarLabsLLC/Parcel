import { uploadQuery, type UploadOptions } from "../model";
export function setupFile(
  origin: string,
  base: string,
  options: UploadOptions,
  token?: string,
  password = false,
) {
  const query = uploadQuery(options);
  const target = origin + "/api/v1" + base + "/shares" + (query.size ? "?" + query : "");
  const command = `curl -fsS -H @- -H 'Accept: text/plain' -F 'file=@report.pdf' '${target}'`;
  const authorization = token ? "'" + token + "'" : '"$PARCEL_UPLOAD_KEY"';
  const header = password
    ? "printf 'Authorization: Bearer %s\\nX-Share-Password: %s\\n' " +
      authorization +
      ' "$PARCEL_SHARE_PASSWORD"'
    : "printf 'Authorization: Bearer %s\\n' " + authorization;
  if (!token) return header + " | " + command;
  return `#!/bin/sh
set -eu
umask 077
shot=$(mktemp)
trap 'rm -f "$shot"' EXIT
flameshot gui --raw > "$shot"
[ -s "$shot" ] || exit 0
${header} | ${command.replace("'file=@report.pdf'", '"file=@$shot;filename=screenshot.png;type=image/png"')}
`;
}
