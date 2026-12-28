import { spawn } from "node:child_process";

/** A program that the extension runs. */
export type Tool = "pcm-lint" | "pcm-fmt";

export interface Failure {
  /** Why there was no result, as a sentence for the user. */
  reason: string;
  /** What else is known, for the log. */
  details?: string;
}

/** What a program that ran to its end left behind. */
export interface Ended {
  /** The exit status, or null if a signal ended the program. */
  status: number | null;
  stdout: string;
  stderr: string;
  /** Makes the failure for an end that is no result. Without a reason it says that the program stopped unexpectedly. */
  fail(reason?: string): { failure: Failure };
}

/** How long a program may take over one script, in seconds. */
const timeLimit = 5;

/**
 * Runs a tool's program and gives it a text as its standard input. It never
 * rejects: whatever keeps the program from ending by itself is a failure.
 * Aborting the signal stops the program.
 */
export function run(
  tool: Tool,
  program: string,
  args: string[],
  input: string,
  signal: AbortSignal,
): Promise<Ended | { failure: Failure }> {
  const timeout = AbortSignal.timeout(timeLimit * 1000);
  const failure = (reason: string, details: unknown) => ({
    failure: { reason, details: `Program: ${program}\n${details}`.trim() },
  });
  return new Promise((resolve) => {
    const failToRun = (error: NodeJS.ErrnoException) => {
      if (timeout.aborted) {
        resolve(failure(`${tool} took longer than ${timeLimit} seconds and was stopped.`, error));
      } else if (error.code === "ENOENT") {
        resolve(failure(`There is no program at ${program}.`, error));
      } else {
        resolve(failure(`The system did not let ${tool} start (${error.code}).`, error));
      }
    };
    try {
      const child = spawn(program, args, {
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
        const unexpected = `${tool} stopped unexpectedly (${stopped ?? `exit status ${status}`}).`;
        resolve({ status, stdout, stderr, fail: (reason = unexpected) => failure(reason, stderr) });
      });
      // A program that ends without reading its input breaks the pipe. Its
      // exit status tells what happened.
      child.stdin.on("error", () => {});
      child.stdin.end(input);
    } catch (error) {
      failToRun(error as NodeJS.ErrnoException); // spawn throws some errors instead of reporting them
    }
  });
}

/** The reason that a tool gives on standard error, "name: error: reason", for a script it cannot read or handle. */
export function reasonGiven({ status, stderr }: Ended, name: string): string | undefined {
  const start = `${name}: error: `;
  return status === 2 && stderr.startsWith(start) ? stderr.slice(start.length).trim() : undefined;
}
