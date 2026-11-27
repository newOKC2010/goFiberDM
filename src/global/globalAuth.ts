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
  if (role === USER_ROLES.ADMIN || role === USER_ROLES.STAFF) return '/manager';
  return '/record';
}
