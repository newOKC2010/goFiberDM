'use client';

import React, { useState, useEffect } from 'react';
import { Modal } from '@/components/modal/mainModal';
import { Button } from '@/components/buttonClick/mainButton';
import CidInput from '@/components/input/cid/cidInput';

interface OTPModalProps {
  isOpen:   boolean;
  onClose:  () => void;
  onVerify: (otp: string) => Promise<void>;
  email:    string;
  loading:  boolean;
}

export const OtpModal = ({ isOpen, onClose, onVerify, email, loading }: OTPModalProps) => {
  const [otp, setOtp]           = useState('');
  const [countdown, setCountdown] = useState(120);

  useEffect(() => {
    if (!isOpen) return;
    const timer = setInterval(() => {
      setCountdown(prev => {
        if (prev <= 1) { clearInterval(timer); setTimeout(() => onClose(), 0); return 0; }
        return prev - 1;
      });
    }, 1000);
    return () => clearInterval(timer);
  }, [isOpen, onClose]);

  // reset OTP + countdown ทุกครั้งที่เปิด modal (adjust state during render)
  const [prevOpen, setPrevOpen] = useState(false);
  if (isOpen !== prevOpen) {
    setPrevOpen(isOpen);
    if (isOpen) { setOtp(''); setCountdown(120); }
  }

  const handleClose = () => { setOtp(''); setCountdown(120); onClose(); };

  const handleVerify = async () => {
    if (otp.length !== 6 || loading) return;
    await onVerify(otp);
  };

  const formatTime = (s: number) =>
    `${Math.floor(s / 60)}:${(s % 60).toString().padStart(2, '0')}`;

  // mask email: abc***@example.com
  const maskEmail = (e: string) => {
    const [local, domain] = e.split('@');
    if (!domain) return e;
    return `${local.slice(0, 3)}***@${domain}`;
  };

  return (
    <Modal
      isOpen={isOpen}
      onClose={handleClose}
      title="ยืนยันรหัส OTP"
      showCloseButton={true}
      icon={
        <div className="bg-blue-100 rounded-full p-4">
          <span className="material-symbols-outlined text-blue-600 text-2xl">lock_open</span>
        </div>
      }
    >
      <div className="space-y-6">
        <div className="text-center">
          <p className="text-gray-600 text-sm font-bold">
            กรุณากรอกรหัส OTP 6 หลักที่ส่งไปยัง LINE หมอพร้อม
          </p>
          <p className="text-blue-600 font-bold text-sm mt-1">
            อีเมล: {maskEmail(email)}
          </p>
        </div>

        <div
          className="flex justify-center"
          onKeyDown={e => { if (e.key === 'Enter') handleVerify(); }}
        >
          <CidInput
            value={otp}
            onChange={setOtp}
            pattern={[1, 1, 1, 1, 1, 1]}
            size="lg"
            disabled={loading}
          />
        </div>

        <div className="text-center">
          <div className={`flex items-center justify-center gap-2 transition-colors duration-300 ${
            countdown <= 10 ? 'text-red-600 animate-pulse' : 'text-blue-600'
          }`}>
            <span className="material-symbols-outlined text-sm">timer</span>
            <span className="font-bold">เหลือเวลา {formatTime(countdown)}</span>
          </div>
        </div>

        <div className="flex justify-center">
          <Button
            onClick={handleVerify}
            disabled={otp.length !== 6 || loading}
            loading={loading}
            variant="primary"
            size="md"
            className="w-45 font-bold"
            icon={!loading && <span className="material-symbols-outlined text-sm">check_circle</span>}
          >
            {loading ? 'กำลังตรวจสอบ...' : 'ยืนยันรหัส OTP'}
          </Button>
        </div>
      </div>
    </Modal>
  );
};
