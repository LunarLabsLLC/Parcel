export function parseQuery(query: string | URLSearchParams) {
  const params = new URLSearchParams(query);
  const values: Record<string, string | string[]> = Object.fromEntries(params);
  const categories = params.getAll("category");
  if (categories.length > 1) values.category = categories;
  return values;
}
export function encodeQuery(values: Record<string, unknown>) {
  const params = new URLSearchParams();
  for (const [key, value] of Object.entries(values)) {
    if (Array.isArray(value)) for (const item of value) params.append(key, String(item));
    else if (value != null) params.set(key, String(value));
  }
  return params.toString();
}
