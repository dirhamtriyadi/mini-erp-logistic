// Runtime, server-side configuration. Browser requests use the same-origin proxy.
export function backendOrigin(value: string): string {
  const raw = value.trim().replace(/\/+$/, "");
  const url = new URL(raw);
  if (
    !["http:", "https:"].includes(url.protocol) ||
    url.username ||
    url.password ||
    url.pathname !== "/" ||
    url.search ||
    url.hash
  ) {
    throw new Error(
      "API_BASE_URL harus berupa origin HTTP(S), tanpa path /api/v1, query, atau credential.",
    );
  }
  return url.origin;
}
