import {Presentation,PresentationFile} from '@oai/artifact-tool'
import {readFile,writeFile} from 'node:fs/promises'
const p=Presentation.create({slideSize:{width:1280,height:720}})
function line(s,value,y,size,bold=false,color='#192F49',left=84,width=1130){
const t=s.shapes.add({geometry:'textbox',name:bold?'Title':'Text',position:{left,top:y,width,height:85},fill:'none',line:{fill:'none',width:0}})
t.text=value
t.text.style={fontFamily:'Arial',fontSize:size+'pt',bold,color}
}
let s=p.slides.add()
line(s,'OpenMission',204,55,true)
line(s,'Building and testing apps with local AI',315,28)
line(s,'Charlie Kuharski  /  AI Tinkerers',475,19,false,'#245EB0')
function slide(title,...items){
s=p.slides.add()
line(s,title,76,36,true)
items.forEach((item,i)=>line(s,'•  '+item,216+i*94,24))
}
slide('Why I built OpenMission','I was burning through tokens.','The code started out well, then went sideways.','I don’t need a Rolls-Royce to go to the store or to church.','I cared more about measurable code quality than speed.','I wanted to build and revise apps without paying per token.')
slide('Why I chose local models','Open-weight models kept getting better.','I had more choices that could run on my own hardware.','With Ollama, I could run them locally without per-token fees.')
slide('How OpenMission works')
line(s,'Request   →   Story   →   Build   →   Test   →   Launch',203,29,false,'#245EB0')
line(s,'•  Review the story and agree on what the app should do.',370,23)
line(s,'•  If a test fails, fix the app and run the test again.',463,23)
slide('Live demo 1: Build a grocery list','Ask OpenMission to build a grocery list app.','Review the story and approve the build.','Launch the app and add milk and bread.','Mark milk as bought. Bread should stay on the list.')
slide('Live demo 2: Change the app','Ask OpenMission to add a “Hide purchased” filter.','Rebuild the app and rerun the original tests.','Turn the filter on. Only bread should appear.','Turn it off. Milk should still be marked as bought.')
slide('How do I know it works?','Compare the running app with the acceptance criteria.','Check the build log and runtime test results.','Review the code changes and security findings.')
slide('Code and demo materials','OpenMission demo notes','Hermes and Ollama examples','Architecture notes')
s.images.add({blob:await readFile('../media/portfolio-qr.png'),contentType:'image/png',alt:'Portfolio QR code',position:{left:790,top:164,width:390,height:390},hyperlink:{uri:'https://github.com/CharlieKuharski/charlie-kuharski-engineering-portfolio',isExternal:true}})
line(s,'Scan or click the QR code to open the GitHub portfolio.',590,19,false,'#245EB0')
await (await PresentationFile.exportPptx(p)).save('.deck-build/revised.pptx')
for(const [i,slide] of p.slides.items.entries())await writeFile('/private/tmp/openmission-deck-build/check'+i+'.png',new Uint8Array(await (await p.export({slide,format:'png',scale:0.35})).arrayBuffer()))
import path from "node:path";
import { pathToFileURL } from "node:url";
const skill = "/Users/charliekuharski/.codex/plugins/cache/openai-primary-runtime/presentations/26.1130.10127/skills/presentations";
const { finalizePresentation } = await import(pathToFileURL(path.join(skill,"container_tools/artifact_tool_utils.mjs")).href);
const workspaceDir = "/Users/charliekuharski/Development/charlie-kuharski-engineering-portfolio";
const candidatePath = path.join(workspaceDir,"ai-tinkerers/.deck-build/revised.pptx");
const finalPath = path.join(workspaceDir,"ai-tinkerers/.deck-output/revised.pptx");
const result = await finalizePresentation({
  workspaceDir, candidatePath, finalPath,
  pythonExecutable: "/Users/charliekuharski/.cache/codex-runtimes/codex-primary-runtime/dependencies/python/bin/python3",
  integrityValidatorPath: path.join(skill,"container_tools/inspect_presentation_package_integrity.py"),
  layoutValidatorPath: path.join(skill,"container_tools/inspect_presentation_layout_geometry.py"),
  layoutArgs: ["--validate-bullet-geometry","--cover-role","cover"],
  requiredNativeTableOwnerSlides: [],
  fontPolicy: { basis:"design", families:["Arial"] },
  verifyArtifactToolImport: true,
  receiptPath: "/Users/charliekuharski/Development/charlie-kuharski-engineering-portfolio/.deck-validation/revised.json",
});
console.log(result.packageIntegrity.status,result.presentationLayout.finding_count);

