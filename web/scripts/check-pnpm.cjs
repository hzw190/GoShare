if (!(process.env.npm_config_user_agent || "").startsWith("pnpm/")) {
  console.error("Use pnpm install (pnpm 10.20.0).");
  process.exit(1);
}
