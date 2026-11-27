import { NextResponse } from 'next/server';
import type { NextRequest } from 'next/server';

// routes ที่ต้อง login ก่อนเข้า
const PROTECTED = ['/manager', '/record'];

export function proxy(request: NextRequest) {
  const token    = request.cookies.get('auth_token')?.value;
  const { pathname } = request.nextUrl;

  const isProtected = PROTECTED.some(p => pathname.startsWith(p));

  // ไม่มี token พยายามเข้าหน้า protected → redirect /auth
  if (isProtected && !token) {
    const url = new URL('/auth', request.url);
    url.searchParams.set('error', 'no_token');
    return NextResponse.redirect(url);
  }

  // มี token อยู่หน้า /auth → redirect /record (default)
  if (pathname === '/auth' && token) {
    return NextResponse.redirect(new URL('/record', request.url));
  }

  // ป้องกัน cache หน้า protected
  if (isProtected) {
    const res = NextResponse.next();
    res.headers.set('Cache-Control', 'private, no-cache, no-store, max-age=0, must-revalidate');
    res.headers.set('Pragma', 'no-cache');
    res.headers.set('Expires', '-1');
    return res;
  }

  return NextResponse.next();
}

export const config = {
  matcher: ['/manager/:path*', '/record/:path*', '/auth'],
};
