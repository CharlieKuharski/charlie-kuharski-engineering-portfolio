import path from "node:path";
import { pathToFileURL } from "node:url";
const skill = "/Users/charliekuharski/.codex/plugins/cache/openai-primary-runtime/presentations/26.1130.10127/skills/presentations";
const { finalizePresentation } = await import(pathToFileURL(path.join(skill,"container_tools/artifact_tool_utils.mjs")).href);
const workspaceDir = "/Users/charliekuharski/Development/charlie-kuharski-engineering-portfolio";
const candidatePath = path.join(workspaceDir,"ai-tinkerers/.deck-build/candidate.pptx");
const finalPath = path.join(workspaceDir,"ai-tinkerers/.deck-output/openmission-ai-tinkerers-demo.pptx");
const result = await finalizePresentation({
  workspaceDir, candidatePath, finalPath,
  pythonExecutable: "/Users/charliekuharski/.cache/codex-runtimes/codex-primary-runtime/dependencies/python/bin/python3",
  integrityValidatorPath: path.join(skill,"container_tools/inspect_presentation_package_integrity.py"),
  layoutValidatorPath: path.join(skill,"container_tools/inspect_presentation_layout_geometry.py"),
  layoutArgs: ["--validate-bullet-geometry","--cover-role","cover"],
  requiredNativeTableOwnerSlides: [],
  fontPolicy: { basis:"design", families:["Arial"] },
  verifyArtifactToolImport: true,
  receiptPath: "/Users/charliekuharski/Development/charlie-kuharski-engineering-portfolio/.deck-validation/openmission-ai-tinkerers-demo.json",
});
console.log(JSON.stringify(result,null,2));
