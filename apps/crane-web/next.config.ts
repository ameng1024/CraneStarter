import type { NextConfig } from "next";

const nextConfig: NextConfig = {
  output: "standalone",
  images: { unoptimized: true },
  /* config options here */
  experimental: {
    agentFeedback: true,
  },
  cacheComponents: true,
  // 开发环境把 /api/v1 代理到本机 Go 服务；生产由宿主机 Nginx 直接转发
  async rewrites() {
    const target = process.env.API_PROXY_TARGET || "http://127.0.0.1:18080";
    return [{ source: "/api/v1/:path*", destination: `${target}/api/v1/:path*` }];
  },
  partialPrefetching: true,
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
