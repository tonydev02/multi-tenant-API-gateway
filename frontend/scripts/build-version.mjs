import { mkdir, writeFile } from "node:fs/promises";
import { resolve } from "node:path";
import { pathToFileURL } from "node:url";

export function buildVersionMetadata(commitSha) {
  const commit = typeof commitSha === "string" ? commitSha.trim() : "";
  return { commit: commit || "unknown" };
}

export async function writeBuildVersion(outputDirectory = resolve("dist"), commitSha = process.env.CF_PAGES_COMMIT_SHA) {
  await mkdir(outputDirectory, { recursive: true });
  const metadata = buildVersionMetadata(commitSha);
  await writeFile(resolve(outputDirectory, "version.json"), `${JSON.stringify(metadata)}\n`, "utf8");
  return metadata;
}

if (process.argv[1] && pathToFileURL(resolve(process.argv[1])).href === import.meta.url) {
  await writeBuildVersion();
}
