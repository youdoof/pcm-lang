import { execFileSync } from "node:child_process";
import { mkdtempSync, rmSync } from "node:fs";
import { tmpdir } from "node:os";
import * as path from "node:path";
import { after } from "node:test";
import { includedProgram, type Tool } from "../../src/program";
import { repoDir } from "./paths";

/** A new folder that is deleted when the test file ends. */
export function temporaryFolder(): string {
  const folder = mkdtempSync(path.join(tmpdir(), "pcm-vscode-"));
  // A program that has just ended can hold its file a moment longer on Windows.
  after(() => rmSync(folder, { recursive: true, force: true, maxRetries: 10 }));
  return folder;
}

/** Builds a tool where the extension keeps it, and returns that extension folder. */
export function extensionFolderWith(tool: Tool): string {
  const folder = temporaryFolder();
  const program = includedProgram(tool, folder, process.platform, process.arch);
  execFileSync("go", ["build", "-o", program!, `./cmd/${tool}`], { cwd: repoDir, stdio: "inherit" });
  return folder;
}
