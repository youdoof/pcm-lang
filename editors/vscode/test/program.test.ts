import * as assert from "node:assert/strict";
import * as path from "node:path";
import { test } from "node:test";
import { includedProgram } from "../src/program";

test("each system runs its own included program", () => {
  const included = (platform: NodeJS.Platform, arch: NodeJS.Architecture) => includedProgram("ext", platform, arch);
  assert.equal(included("linux", "x64"), path.join("ext", "bin", "linux-amd64", "pcm-lint"));
  assert.equal(included("linux", "arm64"), path.join("ext", "bin", "linux-arm64", "pcm-lint"));
  assert.equal(included("win32", "x64"), path.join("ext", "bin", "windows-amd64", "pcm-lint.exe"));
  assert.equal(included("win32", "arm64"), path.join("ext", "bin", "windows-arm64", "pcm-lint.exe"));
});

test("any other system has no included program", () => {
  assert.equal(includedProgram("ext", "darwin", "arm64"), undefined);
  assert.equal(includedProgram("ext", "linux", "ia32"), undefined);
});
