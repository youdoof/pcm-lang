import * as assert from "node:assert/strict";
import { execFileSync } from "node:child_process";
import * as path from "node:path";
import { test } from "node:test";
import { includedProgram } from "../src/program";
import { repoDir } from "./support/paths";

test("each system runs its own included program", () => {
  const included = (platform: NodeJS.Platform, arch: NodeJS.Architecture) =>
    includedProgram("pcm-lint", "ext", platform, arch);
  assert.equal(included("linux", "x64"), path.join("ext", "bin", "linux-amd64", "pcm-lint"));
  assert.equal(included("linux", "arm64"), path.join("ext", "bin", "linux-arm64", "pcm-lint"));
  assert.equal(included("win32", "x64"), path.join("ext", "bin", "windows-amd64", "pcm-lint.exe"));
  assert.equal(included("win32", "arm64"), path.join("ext", "bin", "windows-arm64", "pcm-lint.exe"));
  assert.equal(
    includedProgram("pcm-fmt", "ext", "win32", "x64"),
    path.join("ext", "bin", "windows-amd64", "pcm-fmt.exe"),
  );
});

// tools/release/platforms.sh is the list of platforms, and each needs a
// program in the package. One that program.ts does not know would ship and never run.
for (const tool of ["pcm-lint", "pcm-fmt"] as const) {
  test(`the extension finds the ${tool} of every release platform, and expects no other`, () => {
    const list = execFileSync("bash", ["tools/release/platforms.sh", "all"], { cwd: repoDir, encoding: "utf8" });
    const packaged = (JSON.parse(list) as { goos: string; goarch: string; exe: string }[]).map(
      ({ goos, goarch, exe }) => path.join("ext", "bin", `${goos}-${goarch}`, `${tool}${exe}`),
    );
    const systems: NodeJS.Platform[] = ["aix", "android", "darwin", "freebsd", "linux", "openbsd", "sunos", "win32"];
    const processors: NodeJS.Architecture[] = ["arm", "arm64", "ia32", "loong64", "ppc64", "riscv64", "s390x", "x64"];
    const found = systems.flatMap((system) =>
      processors.flatMap((processor) => includedProgram(tool, "ext", system, processor) ?? []),
    );
    assert.deepEqual(found.sort(), packaged.sort());
  });
}

test("any other system has no included program", () => {
  assert.equal(includedProgram("pcm-lint", "ext", "darwin", "arm64"), undefined);
  assert.equal(includedProgram("pcm-lint", "ext", "linux", "ia32"), undefined);
});
