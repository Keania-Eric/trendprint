import { spawn, type ChildProcess } from "node:child_process";
import { mkdirSync, rmSync, writeFileSync } from "node:fs";
import { createConnection } from "node:net";
import path from "node:path";
import { fileURLToPath } from "node:url";

const root = path.resolve(path.dirname(fileURLToPath(import.meta.url)), "..");
const e2eDir = path.join(root, "e2e");
const statePath = path.join(e2eDir, ".state.json");
const dbPath = path.join(e2eDir, "e2e.sqlite");
const logPath = path.join(e2eDir, "server.log");
const binPath = path.join(e2eDir, "store-e2e");

function waitForPort(port: number) {
  return new Promise<void>((resolve, reject) => {
    const started = Date.now();
    const attempt = () => {
      const socket = createConnection({ host: "127.0.0.1", port }, () => {
        socket.end();
        resolve();
      });
      socket.on("error", () => {
        socket.destroy();
        if (Date.now() - started > 60_000) reject(new Error(`port ${port} did not open`));
        else setTimeout(attempt, 200);
      });
    };
    attempt();
  });
}

export default async function globalSetup() {
  rmSync(dbPath, { force: true });
  rmSync(logPath, { force: true });
  mkdirSync(e2eDir, { recursive: true });

  await new Promise<void>((resolve, reject) => {
    const build = spawn("go", ["build", "-o", binPath, "."], { cwd: root, stdio: "inherit" });
    build.on("exit", (code) => (code === 0 ? resolve() : reject(new Error(`go build exited ${code}`))));
  });

  const env = {
    ...process.env,
    APP_ENV: "local",
    APP_DEBUG: "true",
    APP_KEY: "base64:MDEyMzQ1Njc4OWFiY2RlZjAxMjM0NTY3ODlhYmNkZWY=",
    APP_URL: "http://127.0.0.1:8765",
    DATABASE_URL: `sqlite:${dbPath}`,
    SESSION_DRIVER: "database",
    CACHE_STORE: "database",
    QUEUE_CONNECTION: "sync",
    MAIL_MAILER: "log",
    ADMIN_PASSWORD: "changeme",
    STORE_NAME: "STORE NAME",
    PAYSTACK_SECRET_KEY: "sk_test_e2e",
    PAYSTACK_PUBLIC_KEY: "pk_test_e2e",
    PAYSTACK_BASE_URL: "http://127.0.0.1:9099",
    SERVER_HOST: "127.0.0.1",
    SERVER_PORT: "8765",
  };

  const migrate = spawn(binPath, ["migrate", "--force"], { cwd: root, env, stdio: "inherit" });
  await new Promise<void>((resolve, reject) => {
    migrate.on("exit", (code) => (code === 0 ? resolve() : reject(new Error(`migrate exited ${code}`))));
  });
  const seed = spawn(binPath, ["db:seed", "--force"], { cwd: root, env, stdio: "inherit" });
  await new Promise<void>((resolve, reject) => {
    seed.on("exit", (code) => (code === 0 ? resolve() : reject(new Error(`seed exited ${code}`))));
  });

  const stubLog = path.join(e2eDir, "stub.log");
  const stub = spawn("node", ["e2e/paystack-stub.mjs"], { cwd: root, stdio: ["ignore", "pipe", "pipe"] });
  const server = spawn(binPath, [], { cwd: root, env, stdio: ["ignore", "pipe", "pipe"] });
  const log = (child: ChildProcess) => {
    const chunks: Buffer[] = [];
    const write = (buf: Buffer) => {
      chunks.push(buf);
      writeFileSync(logPath, Buffer.concat(chunks));
    };
    child.stdout?.on("data", write);
    child.stderr?.on("data", write);
  };
  log(server);
  stub.stdout?.on("data", () => {});
  stub.stderr?.on("data", () => {});

  await waitForPort(9099);
  await waitForPort(8765);
  writeFileSync(statePath, JSON.stringify({ server: server.pid, stub: stub.pid, logPath, stubLog }));
}
