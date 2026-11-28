import { NextRequest, NextResponse } from 'next/server';
import type { Session } from 'next-auth';

import { auth } from '@/auth';
import {
  handleMustChangePassword,
  handleUnauthenticated,
} from '@/lib/framework/auth/proxy-handler';
import { STATIC_SECURITY_HEADERS } from '@/lib/framework/security-headers';

function applySecurityHeaders(response: NextResponse): NextResponse {
  const trackingOrigins = process.env.TRACKING_ORIGINS ?? '';

  const csp = [
    `default-src 'self'`,
    `script-src 'self' 'unsafe-inline' 'wasm-unsafe-eval' https://challenges.cloudflare.com${process.env.NODE_ENV === 'development' ? " 'unsafe-eval'" : ''}${trackingOrigins ? ` ${trackingOrigins}` : ''}`,
    `style-src 'self' 'unsafe-inline'`,
    `img-src 'self' data: blob: https:`,
    `font-src 'self'`,
    `connect-src 'self' data: https://challenges.cloudflare.com${trackingOrigins ? ` ${trackingOrigins}` : ''}`,
    `frame-src 'self' https://challenges.cloudflare.com`,
    `frame-ancestors 'none'`,
    `base-uri 'self'`,
    `form-action 'self'`,
  ].join('; ');

  response.headers.set('Content-Security-Policy', csp);
  response.headers.set(
    'Strict-Transport-Security',
    'max-age=63072000; includeSubDomains; preload'
  );
  for (const { key, value } of STATIC_SECURITY_HEADERS) {
    response.headers.set(key, value);
  }

  return response;
}

export const proxy = auth(function middleware(
  request: NextRequest & { auth: Session | null }
) {
  const redirect =
    handleMustChangePassword(request) ?? handleUnauthenticated(request);
  if (redirect) {
    applySecurityHeaders(redirect);
    return redirect;
  }

  const response = NextResponse.next();
  applySecurityHeaders(response);
  return response;
});

export const config = {
  matcher: [
    '/((?!_next/static|_next/image|favicon.ico|.*\\.(?:png|jpg|jpeg|gif|svg|ico|webp)).*)',
  ],
};
