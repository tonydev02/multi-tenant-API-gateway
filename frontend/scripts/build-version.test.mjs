import assert from "node:assert/strict";
import { mkdtemp, readFile, rm } from "node:fs/promises";
import { join } from "node:path";
import { tmpdir } from "node:os";
import test from "node:test";

import { writeBuildVersion } from "./build-version.mjs";

test("writes the Pages build commit to static metadata", async (t) => {
  const outputDirectory = await mkdtemp(join(tmpdir(), "gateway-pages-version-"));
  t.after(() => rm(outputDirectory, { recursive: true, force: true }));

  const commit = "0123456789abcdef0123456789abcdef01234567";
  const metadata = await writeBuildVersion(outputDirectory, commit);
  const generated = JSON.parse(await readFile(join(outputDirectory, "version.json"), "utf8"));

  assert.deepEqual(metadata, { commit });
  assert.deepEqual(generated, { commit });
});

test("uses an explicit fallback when build metadata is absent", async (t) => {
  const outputDirectory = await mkdtemp(join(tmpdir(), "gateway-pages-version-"));
  t.after(() => rm(outputDirectory, { recursive: true, force: true }));

  await writeBuildVersion(outputDirectory, " ");
  const generated = JSON.parse(await readFile(join(outputDirectory, "version.json"), "utf8"));

  assert.deepEqual(generated, { commit: "unknown" });
});
