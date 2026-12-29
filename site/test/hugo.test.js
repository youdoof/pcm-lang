// The download of the pinned Hugo.
import * as assert from "node:assert/strict";
import { spawnSync } from "node:child_process";
import { chmodSync, copyFileSync, mkdirSync, mkdtempSync, readdirSync, rmSync, writeFileSync } from "node:fs";
import { tmpdir } from "node:os";
import * as path from "node:path";
import { test } from "node:test";

test("a download with a wrong checksum is refused, and leaves no program", (t) => {
  const folder = mkdtempSync(path.join(tmpdir(), "hugo-"));
  t.after(() => rmSync(folder, { recursive: true }));
  copyFileSync(path.resolve(import.meta.dirname, "../hugo.sh"), path.join(folder, "hugo.sh"));
  // A curl that writes another file where the real one writes the archive.
  mkdirSync(path.join(folder, "bin"));
  const curl = path.join(folder, "bin/curl");
  writeFileSync(curl, '#!/bin/bash\nwhile [ "$1" != -o ]; do shift; done\necho "not Hugo" >"$2"\n');
  chmodSync(curl, 0o755);

  const run = spawnSync("bash", [path.join(folder, "hugo.sh")], {
    encoding: "utf8",
    env: { ...process.env, PATH: `${path.join(folder, "bin")}:${process.env.PATH}` },
  });

  assert.equal(run.status, 1);
  assert.match(run.stderr, /checksum .* is wrong/);
  assert.equal(run.stdout, "");
  assert.deepEqual(
    readdirSync(path.join(folder, ".hugo"), { recursive: true, encoding: "utf8" }).filter((name) => /hugo/.test(name)),
    [],
  );
});
