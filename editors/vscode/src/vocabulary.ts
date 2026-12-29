import * as data from "./vocabulary.json";

/** A statement word, a word operator or a built-in value. */
export interface Word {
  name: string;
  /** One for each block the word belongs to, in Markdown. */
  descriptions: string[];
}

export interface BuiltInFunction {
  name: string;
  /** The call forms, one or more, in the notation that site/content/reference/functions/_index.md explains. */
  calls: string[];
  /** One sentence, in Markdown. */
  description: string;
}

export interface Attribute {
  name: string;
  /** One for each meaning, with the functions that have it, or the kind of values when the manual lacks it. */
  uses: { functions: string[]; values?: string; description: string }[];
}

/**
 * The vocabulary that docs/reference/ lists, without the functions that the
 * manual does not document. cmd/catalogen generates it.
 */
export const vocabulary: { words: Word[]; values: Word[]; functions: BuiltInFunction[]; attributes: Attribute[] } =
  data;
