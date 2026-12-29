// Serves the built site on this machine only, below /pcm-lang/ as GitHub Pages
// will. Run by itself (npm run serve), it stays up until Ctrl+C; PORT picks
// another port.
import { readFile, stat } from "node:fs/promises";
import { createServer } from "node:http";
import * as path from "node:path";

const base = "/pcm-lang/";

/** @type {Record<string, string>} */
const types = {
  ".css": "text/css; charset=utf-8",
  ".html": "text/html; charset=utf-8",
  ".js": "text/javascript; charset=utf-8",
  ".json": "application/json",
  ".png": "image/png",
  ".svg": "image/svg+xml",
  ".wasm": "application/wasm",
};

/**
 * @typedef {{ status: number, headers?: Record<string, string>, body?: string | Buffer }} Answer
 */

/**
 * Serves a folder and returns its address and a function that stops the server. Port 0 is any free one.
 * @param {string} folder
 */
export async function serve(folder, port = 0) {
  const server = createServer(async (request, response) => {
    /** @type {Answer} */
    const missing = { status: 404, body: "Not found" };
    const { status, headers, body } = await answer(folder, request.url ?? "").catch(() => missing);
    response.writeHead(status, headers).end(body);
  });
  await /** @type {Promise<void>} */ (
    new Promise((resolve, reject) => server.once("error", reject).listen(port, "127.0.0.1", () => resolve()))
  );
  const { port: used } = /** @type {import("node:net").AddressInfo} */ (server.address());
  return {
    url: `http://127.0.0.1:${used}${base}`,
    close() {
      server.close();
      server.closeAllConnections();
    },
  };
}

/**
 * Returns the answer to a request, and throws when the site has no such file.
 * @param {string} folder
 * @param {string} address
 * @returns {Promise<Answer>}
 */
async function answer(folder, address) {
  const { pathname } = new URL(address, "http://localhost");
  if (!pathname.startsWith(base)) {
    throw new Error("outside the site");
  }
  const root = path.resolve(folder);
  let file = path.join(root, decodeURIComponent(pathname.slice(base.length)));
  if (file !== root && !file.startsWith(root + path.sep)) {
    throw new Error("outside the folder");
  }
  if ((await stat(file)).isDirectory()) {
    if (!pathname.endsWith("/")) {
      return { status: 301, headers: { location: `${pathname}/` } };
    }
    file = path.join(file, "index.html");
  }
  return {
    status: 200,
    headers: { "content-type": types[path.extname(file)] ?? "application/octet-stream" },
    body: await readFile(file),
  };
}

if (import.meta.main ?? process.argv[1] === import.meta.filename) {
  const { url } = await serve(path.join(import.meta.dirname, "public"), Number(process.env.PORT ?? 8080));
  console.log(`The site is at ${url} (Ctrl+C stops it)`);
}
