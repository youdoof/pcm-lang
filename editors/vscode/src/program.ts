import * as path from "node:path";

/** Go's names for the systems the extension has a program for, by Node's. */
const systems: Partial<Record<NodeJS.Platform, string>> = { linux: "linux", win32: "windows" };
const processors: Partial<Record<NodeJS.Architecture, string>> = { x64: "amd64", arm64: "arm64" };

/**
 * Returns where the extension's folder holds pcm-lint for a system:
 * bin/<goos>-<goarch>/pcm-lint, with .exe on Windows. There is none for a
 * system the extension does not include.
 */
export function includedProgram(
  extensionPath: string,
  platform: NodeJS.Platform,
  arch: NodeJS.Architecture,
): string | undefined {
  const goos = systems[platform];
  const goarch = processors[arch];
  if (!goos || !goarch) {
    return undefined;
  }
  return path.join(extensionPath, "bin", `${goos}-${goarch}`, platform === "win32" ? "pcm-lint.exe" : "pcm-lint");
}
