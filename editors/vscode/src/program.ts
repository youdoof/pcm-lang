import * as path from "node:path";
import type { Failure, Tool } from "./run";

/** For each tool, its setting for another program and what it does with scripts. */
const tools: Record<Tool, { setting: string; task: string }> = {
  "pcm-lint": { setting: "pcm.lint.path", task: "check" },
  "pcm-fmt": { setting: "pcm.format.path", task: "format" },
};

/** Go's names for the systems the extension has programs for, by Node's. */
const systems: Partial<Record<NodeJS.Platform, string>> = { linux: "linux", win32: "windows" };
const processors: Partial<Record<NodeJS.Architecture, string>> = { x64: "amd64", arm64: "arm64" };

/** What messages call a system. */
const systemNames: Partial<Record<NodeJS.Platform, string>> = { darwin: "macOS", linux: "Linux", win32: "Windows" };

/**
 * Returns where the extension's folder holds a tool for a system:
 * bin/<goos>-<goarch>/<tool>, with .exe on Windows. There is none for a
 * system the extension does not include.
 */
export function includedProgram(
  tool: Tool,
  extensionPath: string,
  platform: NodeJS.Platform,
  arch: NodeJS.Architecture,
): string | undefined {
  const goos = systems[platform];
  const goarch = processors[arch];
  if (!goos || !goarch) {
    return undefined;
  }
  return path.join(extensionPath, "bin", `${goos}-${goarch}`, platform === "win32" ? `${tool}.exe` : tool);
}

/**
 * Returns the program to run for a tool on this system: the one that the
 * tool's setting names, or the included one if the setting is empty. VS Code
 * hands on whatever settings.json holds, text or not.
 */
export function findProgram(
  tool: Tool,
  configured: unknown,
  extensionPath: string,
): { program: string } | { failure: Failure } {
  const { setting, task } = tools[tool];
  const needsPath = (not: string) => ({ failure: { reason: `The setting ${setting} needs a full path, not ${not}.` } });
  if (configured !== undefined && typeof configured !== "string") {
    return needsPath(JSON.stringify(configured));
  }
  // A bare name would make the system search PATH.
  if (configured && !path.isAbsolute(configured)) {
    return needsPath(`"${configured}"`);
  }
  const program = configured || includedProgram(tool, extensionPath, process.platform, process.arch);
  if (!program) {
    const system = systemNames[process.platform] ?? process.platform;
    return {
      failure: {
        reason:
          `The extension includes no ${tool} for ${system} (${process.arch}). ` +
          `To ${task} scripts, set ${setting} to the full path of one.`,
      },
    };
  }
  return { program };
}
