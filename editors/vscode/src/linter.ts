import { spawn } from "node:child_process";

export interface Finding {
  /** Counted from 1. */
  line: number;
  kind: "error" | "warning" | "advisory";
  message: string;
  check: string;
}

/** What a run came to: the script's findings, none if it is clean, or why there was no result. */
export type Outcome = { findings: Finding[] } | { failure: Failure };

export interface Failure {
  /** Why there was no result, as a sentence for the user. */
  reason: string;
  /** What else is known, for the log. */
  details?: string;
}

/** A script as pcm-lint reads it: a file on disk, or text for its standard input. */
export type Script = { file: string } | { text: string };

/** The first pcm-lint that reads a script from standard input. */
const firstRelease = "v1.1.0";

/** How long pcm-lint may take over one script, in seconds. */
const timeLimit = 5;

/**
 * Runs pcm-lint on one script. It never rejects: whatever stops the program
 * is a failure. Aborting the signal stops the program.
 */
export function lint(program: string, flags: string[], script: Script, signal: AbortSignal): Promise<Outcome> {
  // No "--" before "-": after it, pcm-lint takes "-" for a file's name.
  const name = "file" in script ? script.file : "-";
  const timeout = AbortSignal.timeout(timeLimit * 1000);
  return new Promise((resolve) => {
    const fail = (reason: string, details: unknown) =>
      resolve({ failure: { reason, details: `Program: ${program}\n${details}`.trim() } });
    const failToRun = (error: NodeJS.ErrnoException) => {
      if (timeout.aborted) {
        fail(`pcm-lint took longer than ${timeLimit} seconds and was stopped.`, error);
      } else if (error.code === "ENOENT") {
        fail(`There is no program at ${program}.`, error);
      } else {
        fail(`The system did not let pcm-lint start (${error.code}).`, error);
      }
    };
    try {
      const child = spawn(program, [...flags, name], {
        signal: AbortSignal.any([signal, timeout]),
        killSignal: "SIGKILL", // a program can ignore the usual SIGTERM
        windowsHide: true,
      });
      let stdout = "";
      let stderr = "";
      child.stdout.setEncoding("utf8").on("data", (text: string) => (stdout += text));
      child.stderr.setEncoding("utf8").on("data", (text: string) => (stderr += text));
      child.on("error", failToRun);
      child.on("close", (status, stopped) => {
        const findings = parseFindings(stdout, name);
        // Status 1 says that a finding is an error. Without one, something
        // else ended the program, such as Windows' Task Manager.
        if (status === 0 || (status === 1 && findings.some(({ kind }) => kind === "error"))) {
          resolve({ findings });
        } else if (status === 2 && stderr.startsWith("Unknown option")) {
          fail(`This pcm-lint is too old: the extension needs ${firstRelease} or later.`, stderr);
        } else if (status === 2 && stderr.startsWith(`${name}: error: `)) {
          fail(stderr.slice(`${name}: error: `.length).trim(), stderr);
        } else {
          fail(`pcm-lint stopped unexpectedly (${stopped ?? `exit status ${status}`}).`, stderr);
        }
      });
      // A program that ends without reading its input breaks the pipe. Its
      // exit status tells what happened.
      child.stdin.on("error", () => {});
      child.stdin.end("text" in script ? script.text : "");
    } catch (error) {
      failToRun(error as NodeJS.ErrnoException); // spawn throws some errors instead of reporting them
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
