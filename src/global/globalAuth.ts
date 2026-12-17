import { API_BASE_URL, API_ENDPOINTS } from './globalApi';

export const USER_ROLES = {
  PATIENT: 'patient',
  STAFF:   'staff',
  ADMIN:   'admin',
} as const;

export type UserRole = typeof USER_ROLES[keyof typeof USER_ROLES];

export interface UserInfo {
  id:    number;
  email: string;
  role:  UserRole;
}

function parseTimeToSeconds(time: string): number {
  const value = parseInt(time);
  const unit = time.slice(-1);
  if (unit === 'm') return value * 60;
  if (unit === 'h') return value * 3600;
  if (unit === 'd') return value * 86400;
  return 86400;
}

// token ใน cookie (อ่านได้ proxy ด้วย)
export class AuthToken {
  private static key = 'auth_token';
  private static getMaxAge = () => parseTimeToSeconds(process.env.NEXT_PUBLIC_TOKEN_EXPIRE || '1d');

  static store = (token: string) => {
    document.cookie = `${this.key}=${token}; path=/; max-age=${this.getMaxAge()}`;
  };

  static get = () =>
    document.cookie.split('; ').find(r => r.startsWith(`${this.key}=`))?.split('=')[1];

  static remove = () => {
    document.cookie = `${this.key}=; path=/; max-age=0`;
  };

  // backward compat
  static storeToken  = AuthToken.store;
  static getToken    = AuthToken.get;
  static removeToken = AuthToken.remove;
}

// role + email ใน localStorage (ไม่ต้องเรียก /status ซ้ำ)
export class AuthUser {
  private static KEY_ROLE  = 'dm_role';
  private static KEY_EMAIL = 'dm_email';

  static store = (role: string, email = '') => {
    localStorage.setItem(AuthUser.KEY_ROLE,  role);
    localStorage.setItem(AuthUser.KEY_EMAIL, email);
  };

  static getRole = (): UserRole | null =>
    (localStorage.getItem(AuthUser.KEY_ROLE) as UserRole) || null;

  static getEmail = (): string =>
    localStorage.getItem(AuthUser.KEY_EMAIL) || '';

  static clear = () => {
    localStorage.removeItem(AuthUser.KEY_ROLE);
    localStorage.removeItem(AuthUser.KEY_EMAIL);
  };
}

// logout — ล้างทั้งคู่
export function logout() {
  AuthToken.remove();
  AuthUser.clear();
}

// redirect หลัง login
export function getHomePath(role: UserRole): string {
  if (role === USER_ROLES.ADMIN) return '/manager/dashboard';
  if (role === USER_ROLES.STAFF) return '/manager/record/mine';
  return '/record';
}

// ─── API fetch + auth guard ───
let redirecting = false;

// token หมดอายุ/ถูกยกเลิก → ล้าง session แล้วเด้งไปหน้า login
function forceLogin() {
  if (redirecting) return;
  redirecting = true;
  logout();
  window.location.replace('/auth?error=auth_failed');
}

// fetch ที่แนบ token อัตโนมัติ — ถ้า 401 หรือบัญชีถูกระงับ → เด้ง login แล้วคืน null
export async function apiFetch(url: string, options: RequestInit = {}): Promise<Response | null> {
  const res = await fetch(url, {
    ...options,
    headers: { ...(options.headers ?? {}), Authorization: `Bearer ${AuthToken.get() ?? ''}` },
  });
  if (res.status === 401) { forceLogin(); return null; }
  if (res.status === 403) {
    const j = await res.clone().json().catch(() => null);
    if (j?.message?.includes('ระงับ')) { forceLogin(); return null; }
  }
  return res;
}

// ยิง /status เช็ค token ก่อนทำ event — false = เด้งไป login แล้ว ห้ามทำต่อ
export async function checkAuth(): Promise<boolean> {
  if (!AuthToken.get()) { forceLogin(); return false; }
  try {
    return (await apiFetch(`${API_BASE_URL}${API_ENDPOINTS.AUTH.STATUS}`)) !== null;
  } catch {
    return true; // server ล่ม → ปล่อยให้ request จริงไปแจ้ง error เอง
  }
}
