import { API_BASE_URL, API_ENDPOINTS } from '@/global/globalApi';

export const USER_ROLES = {
  PATIENT: 'patient',
  STAFF:   'staff',
  ADMIN:   'admin',
} as const;

export type UserRole = typeof USER_ROLES[keyof typeof USER_ROLES];

// ตรง GET /status response: { success, user: { id, email, role } }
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

export class AuthToken {
  private static key = 'auth_token';
  private static getMaxAge = () => parseTimeToSeconds(process.env.NEXT_PUBLIC_TOKEN_EXPIRE || '1d');

  static storeToken = (token: string) => {
    document.cookie = `${this.key}=${token}; path=/; max-age=${this.getMaxAge()}`;
  };

  static getToken = () => {
    return document.cookie
      .split('; ')
      .find(row => row.startsWith(`${this.key}=`))
      ?.split('=')[1];
  };

  static removeToken = () => {
    document.cookie = `${this.key}=; path=/; max-age=0`;
  };
}

export async function checkAuth(): Promise<{ success: boolean; user?: UserInfo; message?: string }> {
  const token = AuthToken.getToken();
  if (!token) return { success: false, message: 'ไม่พบ token' };

  try {
    const res = await fetch(`${API_BASE_URL}${API_ENDPOINTS.AUTH.STATUS}`, {
      headers: { 'Authorization': `Bearer ${token}` }
    });

    if (!res.ok) {
      AuthToken.removeToken();
      const data = await res.json();
      return { success: false, message: data.message || 'ไม่ได้รับอนุญาต' };
    }

    const data = await res.json();
    return { success: true, user: data.user };
  } catch {
    return { success: false, message: 'ไม่สามารถเชื่อมต่อเซิร์ฟเวอร์' };
  }
}

// ผู้ใช้ redirect ไปหน้าไหนหลัง login
export function getHomePath(role: UserRole): string {
  if (role === USER_ROLES.ADMIN || role === USER_ROLES.STAFF) return '/manager';
  return '/user';
}
