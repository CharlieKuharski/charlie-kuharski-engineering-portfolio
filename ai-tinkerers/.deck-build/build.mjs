import { Presentation, PresentationFile } from "@oai/artifact-tool";
import { mkdir, readFile } from "node:fs/promises";

const OUT = "/Users/charliekuharski/Development/charlie-kuharski-engineering-portfolio/ai-tinkerers/.deck-build/candidate.pptx";
const QR = "/Users/charliekuharski/Development/charlie-kuharski-engineering-portfolio/media/portfolio-qr.png";
const FRAMES = "/private/tmp/openmission-deck-build/frames";

const C = { navy:"#10243A", blue:"#2F6FDD", teal:"#13A6A6", orange:"#F59E0B", ink:"#132238", slate:"#5B6B7E", pale:"#F4F7FA", line:"#D9E2EC", white:"#FFFFFF", green:"#2E9D68" };
const FONT = "Arial";
const p = await Presentation.create({ slideSize: { width: 1280, height: 720 } });

function shape(slide, geometry, x, y, w, h, fill, line = fill, radius = 0) {
  return slide.shapes.add({ geometry, name:`shape-${Math.random()}`, position:{left:x,top:y,width:w,height:h}, fill, line:{style:"solid", fill:line, width:0} });
}
function text(slide, value, x, y, w, h, size=20, color=C.ink, opts={}) {
  const s = slide.shapes.add({ geometry:"textbox", name:`text-${Math.random()}`, position:{left:x,top:y,width:w,height:h}, fill:"none", line:{style:"solid",fill:"none",width:0} });
  s.text = value;
  s.text.style = { fontFamily:FONT, fontSize:`${size}pt`, color, bold:!!opts.bold, italic:!!opts.italic, align:opts.align||"left", verticalAlign:opts.valign||"middle", breakLine:!!opts.breakLine };
  return s;
}
async function image(slide, path, x, y, w, h) { const bytes=await readFile(path); return slide.images.add({ blob:bytes, contentType:"image/png", alt:"OpenMission visual", position:{left:x,top:y,width:w,height:h}, fit:"contain" }); }
function footer(slide, n, dark=false) { text(slide,"OPENMISSION",48,682,130,18,10,dark?"#B7C7D9":C.slate,{bold:true}); text(slide,String(n).padStart(2,"0"),1210,682,24,18,10,dark?"#B7C7D9":C.slate,{align:"right"}); }
function title(slide, kicker, heading, sub="") { text(slide,kicker.toUpperCase(),56,34,300,20,11,C.blue,{bold:true}); text(slide,heading,56,58,1160,52,31,C.navy,{bold:true}); if(sub) text(slide,sub,58,112,1120,28,15,C.slate); }
function pill(slide, label, x, y, w, fill, color=C.white) { shape(slide,"roundRect",x,y,w,28,fill,fill); text(slide,label,x,y+1,w,24,11,color,{bold:true,align:"center"}); }
function card(slide, x,y,w,h, fill=C.white) { shape(slide,"roundRect",x,y,w,h,fill,C.line); }

// 1 Cover
{ const s=p.slides.add(); shape(s,"rect",0,0,1280,720,C.navy); text(s,"AI TINKERERS",58,50,240,22,12,C.orange,{bold:true}); text(s,"OpenMission",58,126,650,70,50,C.white,{bold:true}); text(s,"Verifiable AI application delivery",62,211,610,44,25,"#CFE0F1"); text(s,"A live path from request → working app → inspectable result",62,282,650,28,17,"#AFC4D8");
  shape(s,"roundRect",790,108,350,450,"#173554","#2A527C"); text(s,"REQUEST",830,151,270,20,12,C.orange,{bold:true,align:"center"}); shape(s,"roundRect",850,191,230,52,C.blue,C.blue); text(s,"Story + criteria",850,202,230,28,16,C.white,{bold:true,align:"center"}); shape(s,"chevron",935,259,60,36,C.teal,C.teal); shape(s,"roundRect",850,316,230,52,C.teal,C.teal); text(s,"Generated app",850,327,230,28,16,C.white,{bold:true,align:"center"}); shape(s,"chevron",935,384,60,36,C.orange,C.orange); shape(s,"roundRect",850,441,230,52,C.orange,C.orange); text(s,"Tests + evidence",850,452,230,28,16,C.navy,{bold:true,align:"center"}); pill(s,"AI TINKERERS DEMO",62,598,170,C.blue); text(s,"Charlie Kuharski",62,642,250,22,14,"#CFE0F1"); footer(s,1,true); }

// 2 Why
{ const s=p.slides.add(); title(s,"The problem","Why I built OpenMission","The hard part is not generating code. It is knowing when the result is good enough to use.");
  const items=[["01","AI coding tasks consume tokens before they earn trust."],["02","Plausible output can arrive before quality signals do."],["03","Feedback comes too late when build, runtime, and security are separate steps."]];
  items.forEach((it,i)=>{const y=190+i*125; shape(s,"roundRect",70,y,74,74,[C.blue,C.teal,C.orange][i]); text(s,it[0],70,y+20,74,32,24,C.white,{bold:true,align:"center"}); text(s,it[1],180,y+10,920,58,25,C.navy,{bold:true}); shape(s,"line",180,y+88,880,1,C.line,C.line);});
  pill(s,"GOAL",70,590,70,C.navy); text(s,"Make quality visible while the work is still in motion.",160,589,780,28,19,C.slate,{bold:true}); footer(s,2); }

// 3 landscape
{ const s=p.slides.add(); title(s,"The shift","The model landscape changed","Open-weight models are getting better, cheaper, and easier to run close to the work.");
  card(s,70,190,335,300,C.pale); text(s,"MORE AVAILABLE",98,220,250,22,12,C.blue,{bold:true}); text(s,"Open-weight models\nare no longer a\nlast resort.",98,264,260,100,28,C.navy,{bold:true}); text(s,"They can be selected for a bounded job and swapped as the workflow evolves.",98,395,250,58,15,C.slate);
  card(s,472,190,335,300,C.pale); text(s,"MORE PRACTICAL",500,220,250,22,12,C.teal,{bold:true}); text(s,"Local inference\ncan be private\nand responsive.",500,264,260,100,28,C.navy,{bold:true}); text(s,"The right model is often the one that fits the machine and the task.",500,395,250,58,15,C.slate);
  card(s,874,190,335,300,C.pale); text(s,"MORE CHOICE",902,220,250,22,12,C.orange,{bold:true}); text(s,"Use the model\nthat matches\nthe moment.",902,264,260,100,28,C.navy,{bold:true}); text(s,"Generation, repair, tests, and review do not need identical settings.",902,395,250,58,15,C.slate);
  footer(s,3); }

// 4 Ferrari
{ const s=p.slides.add(); title(s,"A design principle","You do not drive a Ferrari to the grocery store","Capability matters. Fit matters more.");
  card(s,74,190,500,330,"#FFF7E8"); text(s,"THE FERRARI",110,225,280,22,12,C.orange,{bold:true}); text(s,"A large frontier model\ncan be extraordinary.",110,272,380,70,29,C.navy,{bold:true}); text(s,"But it may be unnecessary for a bounded local task, especially when latency, cost, or privacy matter.",110,386,380,65,16,C.slate);
  card(s,650,190,556,330,"#EAF8F7"); text(s,"THE WORKHORSE",686,225,280,22,12,C.teal,{bold:true}); text(s,"A smaller local model\ncan be the better tool.",686,272,420,70,29,C.navy,{bold:true}); text(s,"Use it where the task is constrained, the feedback loop is short, and the output can be verified.",686,386,420,65,16,C.slate);
  pill(s,"PRINCIPLE",74,584,94,C.navy); text(s,"Choose for the whole delivery loop, not one impressive answer.",188,584,870,28,19,C.navy,{bold:true}); footer(s,4); }

// 5 quality
{ const s=p.slides.add(); title(s,"The boundary","Speed needs a quality boundary","OpenMission treats generation as the start of a delivery loop.");
  const xs=[74,300,526,752,978]; const labels=["Request","Story +\ncriteria","Build","Runtime\ntests","Security\nreview"]; const fills=[C.navy,C.blue,C.teal,C.orange,C.green];
  xs.forEach((x,i)=>{shape(s,"roundRect",x,252,170,102,fills[i],fills[i]); text(s,labels[i],x+12,270,146,66,20,i===4?C.white:C.white,{bold:true,align:"center"}); if(i<4) shape(s,"chevron",x+178,285,50,36,C.line,C.line);});
  text(s,"The result is not just a response. It is an application with evidence attached.",106,435,1040,42,25,C.navy,{bold:true,align:"center"}); text(s,"Every stage creates something a person can inspect, rerun, or challenge.",180,493,900,28,17,C.slate,{align:"center"}); footer(s,5); }

// 6 what builds
{ const s=p.slides.add(); title(s,"The build","What OpenMission builds","A request becomes a working app with checkpoints people can see.");
  const steps=[['1','REQUEST','Describe the app'],['2','STORY','Review acceptance criteria'],['3','GENERATE','Create the application'],['4','VERIFY','Run tests and security checks'],['5','RESULT','Launch and inspect']];
  steps.forEach((a,i)=>{const x=54+i*238; shape(s,"roundRect",x,228,206,190,C.pale,C.line); shape(s,"roundRect",x+18,248,42,42,[C.navy,C.blue,C.teal,C.orange,C.green][i]); text(s,a[0],x+18,256,42,25,16,C.white,{bold:true,align:"center"}); text(s,a[1],x+18,315,170,20,12,[C.navy,C.blue,C.teal,C.orange,C.green][i],{bold:true}); text(s,a[2],x+18,348,170,45,19,C.navy,{bold:true}); if(i<4) shape(s,"chevron",x+211,304,35,38,C.line,C.line);});
  text(s,"The workflow makes retries and changes part of the product, not an afterthought.",160,506,960,30,18,C.slate,{align:"center"}); footer(s,6); }

// 7 demo one
{ const s=p.slides.add(); title(s,"Demo one","Build an application","Start with a plain-language request. Watch the story, criteria, build, and launch appear as separate checkpoints."); await image(s,`${FRAMES}/new-project.png`,70,190,610,390); card(s,742,190,430,390,C.pale); text(s,"LIVE PATH",780,224,260,20,12,C.blue,{bold:true}); [['1','Enter a request'],['2','Review the generated story'],['3','Approve or revise criteria'],['4','Build and launch']].forEach((a,i)=>{const y=270+i*65; shape(s,"roundRect",780,y,38,38,C.blue,C.blue); text(s,a[0],780,y+7,38,22,14,C.white,{bold:true,align:"center"}); text(s,a[1],840,y+5,280,28,18,C.navy,{bold:true});}); text(s,"The audience can see where intent becomes a testable artifact.",780,514,330,40,15,C.slate); footer(s,7); }

// 8 demo two
{ const s=p.slides.add(); title(s,"Demo two","Modify the application","The second request is where the loop proves its value: change the app, then re-verify it."); await image(s,`${FRAMES}/running-app.png`,70,190,610,390); card(s,742,190,430,390,"#EAF8F7"); text(s,"FOLLOW-UP LOOP",780,224,260,20,12,C.teal,{bold:true}); [['1','Describe the change'],['2','Apply it to the existing project'],['3','Reload the running app'],['4','Rerun tests and review']].forEach((a,i)=>{const y=270+i*65; shape(s,"roundRect",780,y,38,38,C.teal,C.teal); text(s,a[0],780,y+7,38,22,14,C.white,{bold:true,align:"center"}); text(s,a[1],840,y+5,280,28,18,C.navy,{bold:true});}); text(s,"A useful agent can continue the work without hiding the work.",780,514,330,40,15,C.slate); footer(s,8); }

// 9 evidence
{ const s=p.slides.add(); title(s,"The result","Keep the result inspectable","A successful run leaves more than a green checkmark."); await image(s,`${FRAMES}/tests.png`,70,190,560,360); const boxes=[['APPLICATION','Behavior people can open'],['SOURCE','Files people can edit'],['EVIDENCE','Build, test, and security results'],['HISTORY','Retries and repair context']]; boxes.forEach((a,i)=>{const x=680+(i%2)*250,y=205+Math.floor(i/2)*155; card(s,x,y,220,118,C.pale); text(s,a[0],x+18,y+18,180,18,11,[C.blue,C.teal,C.orange,C.green][i],{bold:true}); text(s,a[1],x+18,y+53,180,42,17,C.navy,{bold:true});}); text(s,"That is how speed becomes confidence.",680,528,500,26,18,C.navy,{bold:true}); footer(s,9); }

// 10 close / QR
{ const s=p.slides.add(); shape(s,"rect",0,0,1280,720,C.navy); text(s,"TAKE IT FURTHER",58,54,260,20,12,C.orange,{bold:true}); text(s,"OpenMission gives AI-generated software\na delivery loop people can inspect.",58,116,720,132,32,C.white,{bold:true}); text(s,"Scan for the portfolio, code samples, architecture notes, and demo materials.",62,300,620,48,18,"#CFE0F1"); shape(s,"roundRect",874,112,250,250,C.white,C.white); await image(s,QR,900,138,198,198); pill(s,"SCAN THE PORTFOLIO",880,400,240,C.orange,C.navy); text(s,"Thank you",62,602,250,30,21,C.white,{bold:true}); text(s,"Charlie Kuharski  •  AI Tinkerers",62,640,380,22,14,"#CFE0F1"); footer(s,10,true); }

await mkdir("/Users/charliekuharski/Development/charlie-kuharski-engineering-portfolio/ai-tinkerers/.deck-build", { recursive:true });
const file = await PresentationFile.exportPptx(p);
await file.save(OUT);
console.log(OUT);
