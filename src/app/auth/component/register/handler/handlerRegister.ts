import { showAlert, showToast } from '@/global/globalSwal';
import { registerService } from '@/app/auth/component/register/service/serviceRegister';
import { RegisterErrors, RegisterRequest } from '@/app/auth/component/register/utils/types';

const THAI_REGEX  = /^[ก-๙.\s]+$/;
const EMAIL_REGEX = /^[^\s@]+@[^\s@]+\.[^\s@]+$/;
const PHONE_REGEX = /^\d{9,10}$/;
const DATE_REGEX  = /^\d{2}-\d{2}-\d{4}$/;

export const emptyErrors = (): RegisterErrors => ({
  cid: '', first_name: '', last_name: '', gender: '',
  birth_date: '', phone: '', email: '', role: '',
});

export const validate = (
  form: RegisterRequest,
  setErrors: React.Dispatch<React.SetStateAction<RegisterErrors>>
): boolean => {
  const e = emptyErrors();
  if (!form.cid)              e.cid        = 'กรุณากรอกเลขบัตรประชาชน';
  else if (form.cid.length !== 13) e.cid   = 'เลขบัตรประชาชนต้องมี 13 หลัก';
  if (!form.first_name.trim())    e.first_name = 'กรุณากรอกชื่อ';
  else if (!THAI_REGEX.test(form.first_name.trim())) e.first_name = 'ใส่ได้เฉพาะภาษาไทย';
  if (!form.last_name.trim())     e.last_name  = 'กรุณากรอกนามสกุล';
  else if (!THAI_REGEX.test(form.last_name.trim()))  e.last_name  = 'ใส่ได้เฉพาะภาษาไทย';
  if (!form.gender)               e.gender     = 'กรุณาเลือกเพศ';
  if (!form.birth_date)           e.birth_date = 'กรุณากรอกวันเกิด';
  else if (!DATE_REGEX.test(form.birth_date)) e.birth_date = 'รูปแบบ DD-MM-YYYY';
  if (!form.phone)                e.phone      = 'กรุณากรอกเบอร์โทร';
  else if (!PHONE_REGEX.test(form.phone))     e.phone      = 'เบอร์โทร 9-10 หลัก';
  if (!form.email.trim())         e.email      = 'กรุณากรอกอีเมล';
  else if (!EMAIL_REGEX.test(form.email.trim())) e.email   = 'รูปแบบอีเมลไม่ถูกต้อง';
  if (!form.role)                 e.role       = 'กรุณาเลือกประเภทผู้ใช้';
  setErrors(e);
  return Object.values(e).every(v => v === '');
};

export const handleRegisterSubmit = async (
  form: RegisterRequest,
  setErrors: React.Dispatch<React.SetStateAction<RegisterErrors>>,
  setLoading: (v: boolean) => void,
  onSuccess: () => void
) => {
  if (!validate(form, setErrors)) return;
  setLoading(true);
  try {
    const data = await registerService(form);
    showToast(data.message || 'ลงทะเบียนสำเร็จ', 'success');
    onSuccess();
  } catch (error) {
    const message = error instanceof Error ? error.message : 'ไม่สามารถลงทะเบียนได้';
    showAlert('เกิดข้อผิดพลาด', message, 'error');
  } finally {
    setLoading(false);
  }
};
