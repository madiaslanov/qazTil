import type { NextConfig } from "next";

/**
 * API_PROXY_TARGET — локальный режим «один адрес на всё» (например, под
 * cloudflared-туннель): Next сам проксирует API на Go, браузер ходит на тот же
 * домен, CORS не нужен. Собирать вместе с NEXT_PUBLIC_API_URL=/api/v1.
 * На Vercel переменная не задана, и прокси нет.
 */
const proxy = process.env.API_PROXY_TARGET?.replace(/\/$/, "");

const nextConfig: NextConfig = {
  async rewrites() {
    if (!proxy) return [];
    return [
      { source: "/api/v1/:path*", destination: `${proxy}/api/v1/:path*` },
      { source: "/health", destination: `${proxy}/health` },
      { source: "/swagger/:path*", destination: `${proxy}/swagger/:path*` },
    ];
  },
};

export default nextConfig;
