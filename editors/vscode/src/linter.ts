import { spawn } from "node:child_process";

export interface Finding {
  /** Counted from 1. */
  line: number;
  kind: "error" | "warning" | "advisory";
  message: string;
  check: string;
}

/** What a run came to: the script's findings, none if it is clean, or why there was no result. */
export type Outcome = { findings: Finding[] } | { failure: string };

/** A script as pcm-lint reads it: a file on disk, or text for its standard input. */
export type Script = { file: string } | { text: string };

/**
 * Runs pcm-lint on one script. It never rejects: whatever stops the program
 * is a failure. Aborting the signal stops the program.
 */
export function lint(program: string, flags: string[], script: Script, signal: AbortSignal): Promise<Outcome> {
  // No "--" before "-": after it, pcm-lint takes "-" for a file's name.
  const name = "file" in script ? script.file : "-";
  return new Promise((resolve) => {
    const fail = (error: unknown) => resolve({ failure: String(error) });
    try {
      const child = spawn(program, [...flags, name], { signal, windowsHide: true });
      let stdout = "";
      let stderr = "";
      child.stdout.setEncoding("utf8").on("data", (text: string) => (stdout += text));
      child.stderr.setEncoding("utf8").on("data", (text: string) => (stderr += text));
      child.on("error", fail);
      child.on("close", (status, stopped) => {
        // Status 1 only says that a finding is an error.
        if (status === 0 || status === 1) {
          resolve({ findings: parseFindings(stdout, name) });
        } else {
          fail(`pcm-lint ended with ${stopped ?? `exit status ${status}`}. ${stderr}`.trim());
        }
      });
      // A program that ends without reading its input breaks the pipe. Its
      // exit status tells what happened.
      child.stdin.on("error", () => {});
      child.stdin.end("text" in script ? script.text : "");
    } catch (error) {
      fail(error); // spawn throws some errors instead of reporting them
    }
  });
}

/**
 * Reads the finding lines, "name:line: kind: message [check-name]", and leaves
 * out the notes. The name is known, so a colon in it does no harm.
 */
function parseFindings(stdout: string, name: string): Finding[] {
  const findings: Finding[] = [];
  for (const rest of `\n${stdout}`.split(`\n${name}:`)) {
    const match = /^(\d+): (error|warning|advisory): (.*) \[([^\]]+)\]\s*$/s.exec(rest);
    if (match) {
      findings.push({
        line: Number(match[1]),
        kind: match[2] as Finding["kind"],
        message: match[3]!,
        check: match[4]!,
      });
    }
  }
  return findings;
}
