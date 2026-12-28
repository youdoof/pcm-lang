// The search index of the built site, as a reader's browser loads it.
import * as path from "node:path";
import { after } from "node:test";
import { serve } from "../../serve.js";
import { ranking } from "../../assets/search/settings.js";
import { publicDir } from "./site.js";

/** Serves the built site and returns Pagefind with its index and our settings. Both end after the tests of the file. */
export async function openIndex() {
  const { url, close } = await serve(publicDir);
  const pagefind = await import(path.join(publicDir, "pagefind/pagefind.js"));
  await pagefind.options({ basePath: `${url}pagefind/`, baseUrl: "/pcm-lang/", ranking });
  after(async () => {
    await pagefind.destroy();
    close();
  });
  return pagefind;
}
