import { defineConfig, globalIgnores } from "eslint/config";
import nextVitals from "eslint-config-next/core-web-vitals";
import nextTypescript from "eslint-config-next/typescript";

export default defineConfig([
  ...nextVitals,
  ...nextTypescript,
  globalIgnores([".next/**", "out/**", "build/**", "next-env.d.ts", ".open-next/**", "freebuff-sites-build/**", "cache/**", ".vercel/**", "freebuff.open-next.config.ts", "freebuff.wrangler.jsonc"]),
]);
