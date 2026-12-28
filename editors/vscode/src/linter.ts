import { type Failure, reasonGiven, run } from "./run";

export interface Finding {
  /** Counted from 1. */
  line: number;
  kind: "error" | "warning" | "advisory";
  message: string;
  check: string;
}

/** What a run came to: the script's findings, none if it is clean, or why there was no result. */
export type Outcome = { findings: Finding[] } | { failure: Failure };

/** A script as pcm-lint reads it: a file on disk, or text for its standard input. */
export type Script = { file: string } | { text: string };

/** The first pcm-lint that reads a script from standard input. */
const firstRelease = "v1.1.0";

/**
 * Runs pcm-lint on one script. It never rejects: whatever stops the program
 * is a failure. Aborting the signal stops the program.
 */
export async function lint(program: string, flags: string[], script: Script, signal: AbortSignal): Promise<Outcome> {
  // No "--" before "-": after it, pcm-lint takes "-" for a file's name.
  const name = "file" in script ? script.file : "-";
  const ended = await run("pcm-lint", program, [...flags, name], "text" in script ? script.text : "", signal);
  if ("failure" in ended) {
    return ended;
  }
  const { status, stdout, stderr } = ended;
  const findings = parseFindings(stdout, name);
  // Status 1 says that a finding is an error. Without one, something
  // else ended the program, such as Windows' Task Manager.
  if (status === 0 || (status === 1 && findings.some(({ kind }) => kind === "error"))) {
    return { findings };
  }
  if (status === 2 && stderr.startsWith("Unknown option")) {
    return ended.fail(`This pcm-lint is too old: the extension needs ${firstRelease} or later.`);
  }
  return ended.fail(reasonGiven(ended, name));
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
