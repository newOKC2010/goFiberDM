import type { NextConfig } from "next";

const nextConfig: NextConfig = {
  cacheComponents: true,
  partialPrefetching: true,
  allowedDevOrigins: ['127.0.0.1', '172.19.80.1', '10.10.11.12'],
  experimental: {
    // ปิด RSC _rsc hash validation — proxy set response headers แล้วทำให้ hash ไม่ตรง → 307 ซ้ำ
    validateRSCRequestHeaders: false,
    // ปิด HMR cancellation — ป้องกัน "Cannot write to a CLOSED writable stream" ใน dev
    serverComponentsHmrCancellation: false,
  },
  turbopack: {
    rules: {
      "*.css": {
        loaders: ["@tailwindcss/turbopack"],
        as: "*.css",
      },
    },
  },
};

export default nextConfig;
