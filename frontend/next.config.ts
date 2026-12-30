import type { NextConfig } from "next";

const nextConfig: NextConfig = {
  /* config options here */
  cacheComponents: true,
  partialPrefetching: true,
  agentRules: false,
  images: {
    // The R2 bucket's public address, the same as R2_PUBLIC_URL in the backend.
    remotePatterns: [
      { protocol: "https", hostname: "pub-64f7585b5e4d4a5fac3afe9741e703fb.r2.dev" },
    ],
  },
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
