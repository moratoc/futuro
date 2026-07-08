import type { NextConfig } from "next";

// Nota: sem bloco `env` — congelaria NEXT_PUBLIC_API_URL no build.
// Os route handlers (server-side) leem process.env em runtime,
// o que permite configurar a API por ambiente (local, demo, qa).
const nextConfig: NextConfig = {
  output: "standalone",
};

export default nextConfig;
