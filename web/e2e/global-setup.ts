import { spawn, type ChildProcess } from "node:child_process";
import { mkdtemp, chmod, rm } from "node:fs/promises";
import { tmpdir } from "node:os";
import { resolve, join } from "node:path";

const address = "127.0.0.1:18886";
const password = "localops disposable browser test passphrase";

function closed(child: ChildProcess): Promise<number | null> {
  return new Promise((done) => child.once("close", done));
}

export default async function setup() {
  const binary = resolve(process.cwd(), "../bin/localops");
  const state = await mkdtemp(join(tmpdir(), "localops-e2e-"));
  await chmod(state, 0o700);
  const init = spawn(
    binary,
    ["init", "-state-dir", state, "-listen", address],
    { stdio: ["pipe", "ignore", "pipe"] },
  );
  let initError = "";
  init.stderr?.on("data", (chunk) => {
    initError += chunk.toString();
  });
  init.stdin?.end(password + "\n");
  if ((await closed(init)) !== 0) {
    await rm(state, { recursive: true, force: true });
    throw new Error(`LocalOps test initialization failed: ${initError}`);
  }
  const server = spawn(binary, ["-state-dir", state, "-listen", address], {
    stdio: "ignore",
  });
  try {
    let ready = false;
    for (let attempt = 0; attempt < 100; attempt++) {
      if (server.exitCode !== null) break;
      try {
        const response = await fetch(`http://${address}/api/v1/health`);
        if (response.ok) {
          ready = true;
          break;
        }
      } catch {
        /* Not listening yet. */
      }
      await new Promise((done) => setTimeout(done, 100));
    }
    if (!ready)
      throw new Error("Disposable LocalOps server did not become ready");
  } catch (error) {
    server.kill("SIGTERM");
    await closed(server);
    await rm(state, { recursive: true, force: true });
    throw error;
  }
  return async () => {
    server.kill("SIGTERM");
    if (server.exitCode === null) await closed(server);
    await rm(state, { recursive: true, force: true });
  };
}
