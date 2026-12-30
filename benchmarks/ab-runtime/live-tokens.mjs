import fs from "node:fs";
import path from "node:path";
import { createRequire } from "node:module";
const dir=process.argv[2], require=createRequire(path.resolve(process.argv[3],"package.json"));
const {getEncoding}=require("js-tiktoken");
const enc=getEncoding("cl100k_base");
const rows=fs.readFileSync(path.join(dir,"commands.jsonl"),"utf8").trim().split("\n").map(JSON.parse);
const counts=rows.filter(r=>["snapshot","snapshot-interactive"].includes(r.label)).map(r=>({site:r.site,tool:r.tool,mode:r.label,exit:r.exit,tokens:enc.encode(r.stdout).length,lines:r.stdout.split("\n").filter(Boolean).length,bytes:Buffer.byteLength(r.stdout),elapsed_ms:r.elapsed_ms,stdout_file:r.stdout_file}));
fs.writeFileSync(path.join(dir,"token-counts.json"),JSON.stringify({tokenizer:"js-tiktoken@1.0.21 cl100k_base",counts},null,2)+"\n");
console.log(JSON.stringify(counts));

const quality=rows.filter(r=>["snapshot","snapshot-interactive"].includes(r.label)).map(r=>{
  const lines=r.stdout.split("\n");
  const unnamed=lines.filter(l=>/^\s*- (?:link|button)\s+\[/.test(l)&&/\[ref=e\d+/.test(l));
  return {site:r.site,tool:r.tool,mode:r.label,unnamedLinkOrButtonLines:unnamed.length,withHint:unnamed.filter(l=>/hint=/.test(l)).length};
});
fs.writeFileSync(path.join(dir,"semantic-observations.json"),JSON.stringify({note:"Descriptive output properties only; not a correctness or visibility score. Review raw lines and actual page state.",quality},null,2)+"\n");
