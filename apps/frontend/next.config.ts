import type { NextConfig } from "next";
const devHosts = (process.env.DEV_ALLOWED_HOSTS ?? "")
  .split(",")
  .map((host) => host.trim())
  .filter(Boolean);
if (process.env.WEB_ORIGIN)
  devHosts.push(new URL(process.env.WEB_ORIGIN).hostname);
const config: NextConfig = {
  output: "standalone",
  poweredByHeader: false,
  allowedDevOrigins: [...new Set(devHosts)],
};
export default config;
