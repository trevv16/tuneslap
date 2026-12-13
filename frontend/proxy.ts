import { NextResponse } from 'next/server';
import type { NextRequest } from 'next/server';
import { isAuthEnabled } from './utils/authEnabled';

export function proxy(request: NextRequest) {
  if (isAuthEnabled()) {
    return NextResponse.next();
  }

  // Auth pages do not exist: rewrite to an unknown path so Next renders its 404
  if (request.nextUrl.pathname.startsWith('/auth')) {
    return NextResponse.rewrite(new URL('/_auth-disabled', request.url));
  }

  // Signed-in pages have no way in, so send visitors to the home page
  return NextResponse.redirect(new URL('/', request.url));
}

export const config = {
  matcher: [
    '/auth/:path*',
    '/dashboard/:path*',
    '/boards/:path*',
    '/library/:path*',
    '/account/:path*',
  ],
};
