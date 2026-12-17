// SPDX-License-Identifier: Apache-2.0
import { execFile, spawn } from "node:child_process";
import { closeSync, existsSync, mkdtempSync, openSync, readFileSync, rmSync } from "node:fs";
import { connect } from "node:net";
import { tmpdir } from "node:os";
import path from "node:path";
import { promisify } from "node:util";

import type { TestInfo } from "@playwright/test";

import { OWN_KMS, OWN_SERVERS } from "./server";

// Starting a server for the tests to run against: the binary that make build makes, with the interface built into it
// (ACTIVATE_BIN names another), on a database of its own in a folder that is thrown away afterwards. The tests share
// one, which global-setup.ts starts and fills with machines; a test that would upset the others starts one to itself.

// Started is a server running for the tests: where its interface answers, where machines reach it, the log it writes,
// and what stops it and throws its folder away.
export interface Started {
  address: string;
  kms: string;
  log: string;
  stop: () => Promise<void>;
}

// binary is the server under test.
export function binary(): string {
  const built = process.env.ACTIVATE_BIN ?? path.resolve(import.meta.dirname, "../../build/bin/activate");
  if (!existsSync(built)) {
    throw new Error(
      `there is no server at ${built} to test: build it first, with make build (ACTIVATE_BIN names another)`,
    );
  }
  return built;
}

// environment is all a server running in directory is given. Only what any program needs is taken from the environment
// the tests run in: one of the server's own settings there would make it a different server from the one the tests are
// written for. Its zone is one with a name, as a server's usually is, so that the pages say times in it.
function environment(directory: string, port: number, kmsPort: number): NodeJS.ProcessEnv {
  const kept = Object.fromEntries(
    ["PATH", "HOME", "TMPDIR"].flatMap((name) => (process.env[name] ? [[name, process.env[name]]] : [])),
  );
  return {
    ...kept,
    APP_ENV: "development",
    ADDR: `127.0.0.1:${port}`,
    KMS_ADDR: `127.0.0.1:${kmsPort}`,
    DB_NAME: path.join(directory, "activate.db"),
    LOG_FORMAT: "json",
    LOG_LEVEL: "info",
    TZ: "America/Chicago",
  };
}

// start starts a server on port, with its KMS port on kmsPort, and returns it once both answer. A server already on
// either port would answer in place of this one, so that is refused.
export async function start(port: number, kmsPort: number): Promise<Started> {
  const address = `http://127.0.0.1:${port}`;
  const kms = `127.0.0.1:${kmsPort}`;
  const server = binary();
  if (await answers(address)) {
    throw new Error(`something already answers at ${address}: stop it, or give the tests another port with E2E_PORT`);
  }
  if (await reaches(kms)) {
    throw new Error(`something already answers at ${kms}: stop it, or give the tests another with E2E_KMS_PORT`);
  }
  const directory = mkdtempSync(path.join(tmpdir(), "activate-e2e-"));
  const log = path.join(directory, "server.log");
  // The server writes its log to the file itself, so nothing here has to keep up with it.
  const out = openSync(log, "a");
  // Started in the folder, so that a .env where the tests are run from is not read.
  const running = spawn(server, [], {
    cwd: directory,
    env: environment(directory, port, kmsPort),
    stdio: ["ignore", out, out],
  });
  closeSync(out);

  let exited = false;
  const stopped = new Promise<void>((resolve) =>
    running.once("exit", () => {
      exited = true;
      resolve();
    }),
  );
  const stop = async (): Promise<void> => {
    if (!exited) {
      running.kill("SIGTERM");
      const force = setTimeout(() => running.kill("SIGKILL"), 10_000);
      await stopped;
      clearTimeout(force);
    }
    rmSync(directory, { recursive: true, force: true });
  };

  try {
    const deadline = Date.now() + 20_000;
    while (!(await answers(address)) || !(await reaches(kms))) {
      if (exited) {
        throw new Error("it exited");
      }
      if (Date.now() > deadline) {
        throw new Error("it did not answer within 20 seconds");
      }
      await new Promise((resolve) => setTimeout(resolve, 100));
    }
  } catch (error) {
    const said = existsSync(log) ? readFileSync(log, "utf8").slice(-4000) : "";
    await stop();
    throw new Error(`the server did not start: ${String(error)}\n${said}`, { cause: error });
  }
  return { address, kms, log, stop };
}

// answers says whether something answers HTTP at address, with Activate's health.
async function answers(address: string): Promise<boolean> {
  try {
    const res = await fetch(`${address}/health`, { signal: AbortSignal.timeout(1000) });
    return res.ok;
  } catch {
    return false;
  }
}

// reaches says whether something takes a connection at address (host:port).
function reaches(address: string): Promise<boolean> {
  const [host, port] = splitAddress(address);
  return new Promise((resolve) => {
    const socket = connect({ host, port });
    socket.setTimeout(1000);
    socket.once("connect", () => {
      socket.destroy();
      resolve(true);
    });
    socket.once("timeout", () => {
      socket.destroy();
      resolve(false);
    });
    socket.once("error", () => resolve(false));
  });
}

function splitAddress(address: string): [string, number] {
  const at = address.lastIndexOf(":");
  return [address.slice(0, at), Number(address.slice(at + 1))];
}

const run = promisify(execFile);

// Asking is a machine's request: its name, its ID (so that it can ask again as itself), the product it asks for, the
// version of the protocol, and how far its clock is off, such as "-5h".
export interface Asking {
  name: string;
  id: string;
  product: string;
  protocol?: 4 | 5 | 6;
  clock?: string;
}

// ask asks the KMS port at kms for activation as a machine does, with the server's own client (activate ask), and
// returns what it printed. It throws when the server did not answer as a machine would accept.
export async function ask(kms: string, a: Asking): Promise<string> {
  const args = ["ask", kms, "-name", a.name, "-id", a.id, "-product", a.product, "-protocol", String(a.protocol ?? 6)];
  if (a.clock) {
    args.push("-clock", a.clock);
  }
  const { stdout } = await run(binary(), args, { env: { PATH: process.env.PATH ?? "" }, timeout: 15_000 });
  return stdout;
}

// knock reaches the KMS port and says something that is not KMS, as a port scanner or a browser pointed at the port
// does, which Activate keeps as a request that was not one. Activate drops such a connection, often by resetting it,
// which is what a knock that was heard ends in: only one that never connected failed.
export function knock(kms: string): Promise<void> {
  const [host, port] = splitAddress(kms);
  return new Promise((resolve, reject) => {
    let connected = false;
    const socket = connect({ host, port }, () => {
      connected = true;
      socket.end("GET / HTTP/1.1\r\nHost: activate\r\n\r\n");
    });
    socket.setTimeout(5000);
    socket.once("close", () => resolve());
    socket.once("timeout", () => {
      socket.destroy();
      resolve();
    });
    socket.once("error", (e) => (connected ? resolve() : reject(e)));
  });
}

// ownServer starts a server for one test alone, on ports of its own by the worker that runs it, for a test that would
// upset the others: one that changes how machines reach Activate, or deletes what they read. It is stopped once the
// test is over.
export async function ownServer(info: TestInfo): Promise<Started> {
  const server = await start(OWN_SERVERS + info.parallelIndex, OWN_KMS + info.parallelIndex);
  info.attach("server", { body: server.address }).catch(() => undefined);
  return server;
}
