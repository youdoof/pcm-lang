// pagefind/pagefind.js of the built site, as Pagefind wrote it. It brings no types.
declare module "built-pagefind" {
  type Pagefind = import("../assets/search/box.js").Pagefind;
  export const search: Pagefind["search"];
  export function options(options: {
    noWorker: boolean;
    basePath: string;
    baseUrl: string;
    ranking: object;
  }): Promise<void>;
}
