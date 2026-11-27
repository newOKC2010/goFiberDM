import { verifyOtp } from '@/app/auth/verify/service/serviceVerify';
import { showToast } from '@/global/globalSwal';
import { AuthToken } from '@/global/globalAuth';

// backend ส่ง { success, message, token, role }
export const handleVerifyOtp = async (email: string, otp: string) => {
  try {
    const data = await verifyOtp(email, otp);
    if (data.token) {
      AuthToken.storeToken(data.token);
    }
    showToast(data.message || 'ยืนยัน OTP สำเร็จ', 'success');
    return { success: true, role: data.role as string };
  } catch (error) {
    const message = error instanceof Error ? error.message : 'ไม่สามารถยืนยัน OTP ได้';
    showToast(message, 'error');
    return { success: false, role: '' };
  }
};
