// A minimal Worker for cloudflare.yml. It is only ever dry-run, never deployed.
import { defineConfig } from "cf/config";

export default defineConfig({
	worker: {
		name: "cloudflare-check-fixture-pnpm",
		compatibilityDate: "2026-01-01",
		entrypoint: "src/index.js",
	},
});
