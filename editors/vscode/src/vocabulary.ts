import * as data from "./vocabulary.json";

/** A statement word, a word operator or a built-in value. */
export interface Word {
  name: string;
  /** One for each block the word belongs to, in Markdown. */
  descriptions: string[];
}

export interface BuiltInFunction {
  name: string;
  /** The call forms, one or more, in the notation that CONTRIBUTING.md explains. */
  calls: string[];
  /** One sentence, in Markdown. */
  description: string;
  /** Every name in the call forms, without brackets. Left out when they name none. */
  arguments?: (Value & { name: string })[];
  /** How many arguments a last ... repeats together, when it is more than one. */
  repeats?: number;
  /** Left out when it returns nothing or nobody knows. */
  returns?: Value;
  /** What can go wrong, in Markdown, without "Warning:" in front. */
  warning?: string;
}

/** An argument of a function, or what it returns. */
export interface Value {
  /** Such as "String or Number", or "unknown". */
  type: string;
  /** In Markdown. */
  text: string;
}

/** Returns the type and the text of a value, in Markdown. */
export function describeValue({ type, text }: Value): string {
  return `*${type === "unknown" ? "Type not known" : type}*. ${text}`;
}

export interface Attribute {
  name: string;
  /** One for each meaning, with the functions that have it, or the kind of values when the manual lacks it. */
  uses: { functions: string[]; values?: string; description: string }[];
}

/** The vocabulary that docs/reference/ lists. cmd/catalogen generates it. */
export const vocabulary: {
  words: Word[];
  values: Word[];
  functions: BuiltInFunction[];
  /** The functions with a page that the manual does not document. They are never offered. */
  undocumented: BuiltInFunction[];
  attributes: Attribute[];
} = data;
