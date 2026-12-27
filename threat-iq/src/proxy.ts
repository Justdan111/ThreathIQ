import { NextResponse, type NextRequest } from "next/server";

// Saves signed-out visitors a flash of the app. The API does the real checking.
export function proxy(request: NextRequest) {
  if (request.cookies.has("threatiq_session")) return NextResponse.next();
  const url = new URL("/login", request.url);
  url.searchParams.set("next", request.nextUrl.pathname + request.nextUrl.search);
  return NextResponse.redirect(url);
}

export const config = {
  matcher: ["/dashboard/:path*", "/threat/:path*", "/map/:path*", "/community/:path*", "/notifications/:path*", "/analytics/:path*", "/admin/:path*", "/settings/:path*"],
};
