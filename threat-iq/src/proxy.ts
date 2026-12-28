import { NextResponse, type NextRequest } from "next/server";

const TILES = "https://tiles.openfreemap.org";
const PRIVATE = /^\/(dashboard|alerts|threat|map|community|notifications|analytics|admin|settings)(\/|$)/;

// Only scripts carrying this response's nonce may run, so text that slips
// through as markup still can't execute.
function contentPolicy(nonce: string) {
  const dev = process.env.NODE_ENV === "development";
  return [
    "default-src 'self'",
    `script-src 'self' 'nonce-${nonce}' 'strict-dynamic'${dev ? " 'unsafe-eval'" : ""}`,
    "style-src 'self' 'unsafe-inline'",
    `img-src 'self' data: blob: ${TILES}`,
    `connect-src 'self' ${TILES}${dev ? " ws:" : ""}`,
    "worker-src 'self' blob:",
    "font-src 'self'",
    "object-src 'none'",
    "base-uri 'self'",
    "form-action 'self'",
    "frame-ancestors 'none'",
  ].join("; ");
}

export function proxy(request: NextRequest) {
  // Saves signed-out visitors a flash of the app. The API does the real checking.
  if (PRIVATE.test(request.nextUrl.pathname) && !request.cookies.has("threatiq_session")) {
    const url = new URL("/login", request.url);
    url.searchParams.set("next", request.nextUrl.pathname + request.nextUrl.search);
    return NextResponse.redirect(url);
  }
  const nonce = btoa(crypto.randomUUID());
  const policy = contentPolicy(nonce);
  const headers = new Headers(request.headers);
  headers.set("x-nonce", nonce);
  headers.set("Content-Security-Policy", policy); // Next.js reads the nonce from here
  const response = NextResponse.next({ request: { headers } });
  response.headers.set("Content-Security-Policy", policy);
  return response;
}

// Pages only: not the API, build output or files.
export const config = { matcher: ["/((?!api/|_next/|.*\\.).*)"] };
