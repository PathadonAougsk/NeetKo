import type { NextConfig } from "next";

const nextConfig: NextConfig = {
  /* config options here */
  cacheComponents: true,
  partialPrefetching: true,
  agentRules: false,
  experimental: {
    agentUpgrade: false,
  },
  turbopack: {
    rules: {
      "*.css": {
        loaders: ["@tailwindcss/turbopack"],
        as: "*.css",
      },
    },
  },
  async rewrites() {
    const backendURL = process.env.BACKEND_URL ?? "http://localhost:8080";
    return [
      {
        source: '/api/:path*',
        destination: `${backendURL}/:path*`
      }
    ]
  }
};

export default nextConfig;
