import { readFileSync } from "node:fs";
import path from "node:path";
import { fileURLToPath } from "node:url";

export default async function globalTeardown() {
  const statePath = path.join(path.dirname(fileURLToPath(import.meta.url)), ".state.json");
  const state = JSON.parse(readFileSync(statePath, "utf8")) as { server?: number; stub?: number };
  for (const pid of [state.server, state.stub]) {
    if (!pid) continue;
    try { process.kill(pid); } catch { /* already gone */ }
  }
}
