import { type Failure, reasonGiven, run } from "./run";

/**
 * What a run came to: the formatted script with pcm-fmt's notes on it, each a
 * line "-:line: note: message", or why there is none.
 */
export type Outcome = { formatted: string; notes: string } | { failure: Failure };

/**
 * Runs pcm-fmt on a script, with an indent of so many spaces. It never
 * rejects: whatever stops the program is a failure. Aborting the signal stops
 * the program.
 */
export async function format(program: string, script: string, indent: number, signal: AbortSignal): Promise<Outcome> {
  const ended = await run("pcm-fmt", program, ["--indent", String(indent), "-"], script, signal);
  if ("failure" in ended) {
    return ended;
  }
  if (ended.status !== 0) {
    return ended.fail(reasonGiven(ended, "-"));
  }
  // A path set by mistake can name a program that ends well and prints
  // something else, or nothing, which would replace the script.
  if (withoutWhitespace(ended.stdout) !== withoutWhitespace(script)) {
    return ended.fail("The program did not return the same script.");
  }
  return { formatted: ended.stdout, notes: ended.stderr };
}

function withoutWhitespace(text: string): string {
  return text.replace(/\s+/g, "");
}
