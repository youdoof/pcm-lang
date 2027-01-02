// The files of pagefind/, from memory. Browsers block "fetch" on file://, so
// build.js puts this "fetch" in its place in the script of the search, and there
// alone: Pagefind's own code stays as it is.

/** The files in base64, by name. @type {Record<string, string> | undefined} */
let files;

/**
 * Loads pagefind/data.js, which build.js writes. A script element is the one way
 * to read a file on file://.
 * @param {string} root
 */
export async function loadFiles(root) {
  Object.assign(globalThis, {
    /** @param {Record<string, string>} all */
    offlineFiles(all) {
      files = all;
    },
  });
  const script = document.createElement("script");
  script.src = `${root}pagefind/data.js`;
  await new Promise((resolve, reject) => {
    script.onload = resolve;
    script.onerror = () => reject(new Error("pagefind/data.js did not load"));
    document.head.append(script);
  });
}

/** Answers a request of Pagefind, whose "basePath" is "/pagefind/". @param {string} address */
export async function fetch(address) {
  const text = files?.[address.replace(/^\/pagefind\/|\?.*$/g, "")];
  if (text === undefined) {
    return new Response(null, { status: 404 });
  }
  return new Response(Uint8Array.from(atob(text), (char) => char.charCodeAt(0)));
}
