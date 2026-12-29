import * as data from "./vocabulary.json";

/** A statement word, a word operator or a built-in value. */
export interface Word {
  name: string;
  /** One for each block the word belongs to, in Markdown. */
  descriptions: string[];
}

export interface BuiltInFunction {
  name: string;
  /** The documented call forms, in the notation docs/reference/builtins.md explains; empty when there is none. */
  calls: string[];
  /** One sentence, in Markdown. */
  description: string;
}

export interface Attribute {
  name: string;
  /** One for each meaning, with the functions that have it. */
  uses: { functions: string[]; description: string }[];
}

/**
 * The vocabulary that docs/reference/ lists, without the functions that neither
 * the manual nor a run on CALYPSO vouches for. cmd/catalogen generates it.
 */
export const vocabulary: { words: Word[]; values: Word[]; functions: BuiltInFunction[]; attributes: Attribute[] } =
  data;
