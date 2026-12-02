'use client';

import { useState } from 'react';
import { useRouter } from 'next/navigation';
import { Button } from '@/components/buttonClick/mainButton';
import { InputText } from '@/components/input/text/mainInputText';
import { OtpModal } from '@/app/auth/component/OTP/otpModal';
import { RegisterModal } from '@/app/auth/component/register/RegisterModal';
import { handleLoginRequest } from '@/app/auth/request/handler/handlerReq';
import { handleVerifyOtp } from '@/app/auth/verify/handler/handlerVerify';
import { useErrorAlert } from '@/hooks/useErrorAlert';
import { getHomePath, USER_ROLES } from '@/global/globalAuth';
import Loading from '@/components/loading/mainLoading';

function ErrorAlertWrapper() {
  useErrorAlert();
  return null;
}


export default function AuthPage() {
  const router = useRouter();
  const [email, setEmail] = useState('');
  const [loading, setLoading] = useState(false);
  const [showOtpModal, setShowOtpModal] = useState(false);
  const [verifiedEmail, setVerifiedEmail] = useState('');
  const [verifyLoading, setVerifyLoading] = useState(false);
  const [showLoginSuccess, setShowLoginSuccess] = useState(false);
  const [showRegisterModal, setShowRegisterModal] = useState(false);

  const handleSubmit = async (e: React.FormEvent) => {
    e.preventDefault();
    setLoading(true);
    const result = await handleLoginRequest(email);
    if (result.success) { setVerifiedEmail(email); setShowOtpModal(true); }
    setLoading(false);
  };

  const handleOtpVerify = async (otp: string) => {
    setVerifyLoading(true);
    const result = await handleVerifyOtp(verifiedEmail, otp);
    if (result.success) {
      // ปิด modal ทันที + ค้าง loading ไว้ กันปุ่มกดซ้ำระหว่าง animation ปิด
      setShowOtpModal(false);
      setShowLoginSuccess(true);
      const role = result.role as typeof USER_ROLES[keyof typeof USER_ROLES];
      setTimeout(() => router.push(getHomePath(role)), 800);
      return;
    }
    setVerifyLoading(false);
  };

  return (
    <>
      <ErrorAlertWrapper />

      {/* ─── Background ─── */}
      <div className="min-h-screen relative flex items-center justify-center overflow-hidden bg-gradient-to-br from-teal-50 via-emerald-50 to-cyan-100 animate-dm-fade-in">

        {/* blob decorations */}
        <div className="absolute -top-32 -left-32 w-96 h-96 bg-emerald-300/25 rounded-full blur-[120px] animate-dm-pulse-ring" />
        <div className="absolute -bottom-32 -right-32 w-96 h-96 bg-teal-300/25 rounded-full blur-[120px] animate-dm-pulse-ring" style={{ animationDelay: '1.5s' }} />
        <div className="absolute top-1/2 left-1/4 w-48 h-48 bg-cyan-200/20 rounded-full blur-[80px] animate-dm-pulse-ring" style={{ animationDelay: '0.8s' }} />

        {/* ECG / pulse decoration */}
        <svg className="absolute bottom-10 left-0 w-full opacity-10 pointer-events-none" height="60" viewBox="0 0 1200 60" preserveAspectRatio="none">
          <polyline
            points="0,30 200,30 240,30 260,5 280,55 300,30 320,30 360,30 380,30 400,10 420,50 440,30 460,30 600,30 620,30 640,8 660,52 680,30 700,30 1200,30"
            fill="none" stroke="#059669" strokeWidth="3" strokeLinecap="round" strokeLinejoin="round"
          />
        </svg>

        {/* floating health icons */}
        <span className="absolute top-16 right-16 material-symbols-outlined text-5xl text-emerald-200 animate-dm-float pointer-events-none select-none"
          style={{ fontVariationSettings: "'wght' 300", animationDelay: '0s' }}>
          glucose
        </span>
        <span className="absolute bottom-24 left-16 material-symbols-outlined text-4xl text-teal-200 animate-dm-float pointer-events-none select-none"
          style={{ fontVariationSettings: "'wght' 300", animationDelay: '1.2s' }}>
          monitor_heart
        </span>
        <span className="absolute top-1/3 left-10 material-symbols-outlined text-3xl text-cyan-200 animate-dm-float pointer-events-none select-none"
          style={{ fontVariationSettings: "'wght' 300", animationDelay: '2s' }}>
          medication
        </span>

        {/* ─── Card ─── */}
        <div className="w-full max-w-sm relative z-10 px-4 animate-dm-slide-up">
          <div className="bg-white/70 backdrop-blur-2xl rounded-3xl shadow-[0_8px_40px_rgba(5,150,105,0.12)] border border-white/60 p-8 sm:p-10">

            {/* Logo */}
            <div className="flex flex-col items-center mb-8">
              <div className="relative mb-5">
                {/* glow ring */}
                <div className="absolute inset-0 rounded-2xl bg-emerald-400/30 blur-xl scale-110" />
                <div className="relative w-20 h-20 rounded-2xl bg-gradient-to-br from-emerald-500 to-teal-600 flex items-center justify-center shadow-lg">
                  <span className="material-symbols-outlined text-white"
                    style={{ fontVariationSettings: "'wght' 600", fontSize: '2.6rem' }}>
                    health_metrics
                  </span>
                </div>
                {/* small badge */}
                <div className="absolute -bottom-2 -right-2 w-7 h-7 rounded-full bg-white shadow flex items-center justify-center">
                  <span className="material-symbols-outlined text-emerald-500 text-base"
                    style={{ fontVariationSettings: "'wght' 700" }}>
                    ecg_heart
                  </span>
                </div>
              </div>

              <h1 className="text-2xl font-bold text-gray-800 tracking-wide">DM Remission</h1>
              <p className="text-xs text-emerald-700 font-bold mt-1 bg-emerald-50 px-3 py-0.5 rounded-full border border-emerald-100">
                ระบบติดตามผู้ป่วยเบาหวาน
              </p>
            </div>

            {/* divider */}
            <div className="flex items-center gap-3 mb-6">
              <div className="flex-1 h-px bg-gradient-to-r from-transparent via-emerald-200 to-transparent" />
              <span className="text-xs text-gray-400 font-bold">เข้าสู่ระบบ</span>
              <div className="flex-1 h-px bg-gradient-to-r from-transparent via-emerald-200 to-transparent" />
            </div>

            {/* Form */}
            <form onSubmit={handleSubmit} className="space-y-5">
              <div className="space-y-1.5">
                <label className="text-xs font-bold text-gray-600 ml-1 flex items-center gap-1">
                  <span className="material-symbols-outlined text-emerald-500 text-base"
                    style={{ fontVariationSettings: "'wght' 600" }}>mail</span>
                  อีเมลที่ลงทะเบียนไว้
                </label>
                <InputText
                  type="text"
                  value={email}
                  onChange={(e) => setEmail(e.target.value)}
                  placeholder="name@example.com"
                  maxWidth={400}
                  icon="mail"
                />
              </div>

              <Button
                type="submit"
                variant="pastel"
                size="md"
                loading={loading}
                disabled={loading}
                className="w-full bg-gradient-to-r from-emerald-500 to-teal-600 hover:from-emerald-600 hover:to-teal-700 text-white rounded-2xl font-bold shadow-md shadow-emerald-200/60 transition-all duration-200"
                icon="login"
              >
                {loading ? 'กำลังส่ง OTP...' : 'รับรหัส OTP'}
              </Button>
            </form>

            {/* Register */}
            <div className="mt-5 text-center">
              <p className="text-xs text-gray-500 font-bold">
                ยังไม่มีบัญชี?{' '}
                <button
                  type="button"
                  onClick={() => setShowRegisterModal(true)}
                  className="text-emerald-600 hover:text-emerald-700 font-bold underline underline-offset-2 cursor-pointer transition-colors"
                >
                  สมัครใช้งาน
                </button>
              </p>
            </div>

            {/* Footer */}
            <div className="mt-5 pt-4 border-t border-gray-100 flex items-center justify-center gap-4 text-gray-300">
              <span className="material-symbols-outlined text-lg" style={{ fontVariationSettings: "'wght' 300" }}>bloodtype</span>
              <p className="text-xs font-bold">โรงพยาบาลบางเลน</p>
              <span className="material-symbols-outlined text-lg" style={{ fontVariationSettings: "'wght' 300" }}>heart_check</span>
            </div>
          </div>
        </div>

        <OtpModal
          isOpen={showOtpModal}
          onClose={() => setShowOtpModal(false)}
          email={verifiedEmail}
          onVerify={handleOtpVerify}
          loading={verifyLoading}
        />
        <RegisterModal
          isOpen={showRegisterModal}
          onClose={() => setShowRegisterModal(false)}
        />

        {showLoginSuccess && (
          <div className="fixed inset-0 bg-white/60 backdrop-blur-sm z-50 flex items-center justify-center animate-dm-fade-in">
            <Loading message="กำลังเข้าสู่ระบบ" delay={800} fullScreen={false} />
          </div>
        )}
      </div>
    </>
  );
}
