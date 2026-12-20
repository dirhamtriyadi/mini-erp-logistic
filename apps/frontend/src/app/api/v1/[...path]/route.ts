import { backendOrigin } from "@/lib/backend-origin";
import { NextRequest } from "next/server";
export const dynamic = "force-dynamic";
async function proxy(
  request: NextRequest,
  { params }: { params: Promise<{ path: string[] }> },
) {
  const { path } = await params;
  const headers = new Headers();
  for (const key of ["content-type", "cookie", "origin", "authorization"]) {
    const value = request.headers.get(key);
    if (value) headers.set(key, value);
  }
  try {
    const base = backendOrigin(
      process.env.API_BASE_URL ??
        process.env.API_INTERNAL_URL ??
        "http://localhost:8080",
    );
    const url = new URL(
      `/api/v1/${path.map(encodeURIComponent).join("/")}`,
      base,
    );
    url.search = request.nextUrl.search;
    const response = await fetch(url, {
      method: request.method,
      headers,
      body: ["GET", "HEAD"].includes(request.method)
        ? undefined
        : await request.arrayBuffer(),
      redirect: "manual",
      cache: "no-store",
      signal: AbortSignal.timeout(30000),
    });
    const out = new Headers();
    for (const key of [
      "content-type",
      "content-disposition",
      "set-cookie",
      "retry-after",
      "location",
      "x-request-id",
    ]) {
      const value = response.headers.get(key);
      if (value) out.set(key, value);
    }
    out.set("Cache-Control", "no-store");
    return new Response(response.body, {
      status: response.status,
      headers: out,
    });
  } catch {
    const requestID = crypto.randomUUID();
    return Response.json(
      {
        success: false,
        message: "API tidak dapat dihubungi",
        error: { code: "SERVICE_UNAVAILABLE" },
        request_id: requestID,
      },
      {
        status: 503,
        headers: { "X-Request-ID": requestID, "Cache-Control": "no-store" },
      },
    );
  }
}
export {
  proxy as GET,
  proxy as POST,
  proxy as PATCH,
  proxy as PUT,
  proxy as DELETE,
};
