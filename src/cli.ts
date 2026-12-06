#!/usr/bin/env node
import {readFileSync} from 'node:fs';
import {config,configSchema,candidateSchema,candidate,candidates,InputError} from './schema.ts';
import {normalize,rank,format,explain} from './index.ts';
const help=`stream-engine schema config|candidate
stream-engine config validate|show [--effective] [--config FILE]
stream-engine parse|rank|explain [--json] [--config FILE]
JSON stdin/stdout; exit 2 invalid input/config, 1 internal failure.`;
function main(){
 const args=process.argv.slice(2), pathIndex=args.indexOf('--config');
 const path=pathIndex<0?null:args[pathIndex+1];
 if(pathIndex>=0){if(!path)throw new InputError('--config requires a path');args.splice(pathIndex,2)}
 const positional=args.filter(x=>x!=='--json'&&x!=='--effective');
 const [cmd,sub]=positional;
 const out=(value:unknown)=>console.log(JSON.stringify(value,null,2));
 if(!cmd||cmd==='--help'||cmd==='help'){console.log(help);return}
 if(cmd==='schema'&&['config','candidate'].includes(sub)){out(sub==='config'?configSchema:candidateSchema);return}
 const settings=config(path?JSON.parse(readFileSync(path,'utf8')):{});
 if(cmd==='config'&&['validate','show'].includes(sub)){out(cmd==='config'?{valid:true,config:settings}:settings);return}
 if(!['parse','rank','explain'].includes(cmd)||positional.length!==1)throw new InputError('unknown command; see --help');
 const input=JSON.parse(readFileSync(0,'utf8'));
 if(cmd==='parse'){out(normalize(candidate(input)));return}
 if(cmd==='explain'){out(explain(input,settings));return}
 const result=rank(candidates(input),settings);
 out({...result,streams:result.results.map((s,i)=>format(s,i===0&&settings.ranking.mode!=='seeders'))});
}
try{main()}catch(e){console.error(e instanceof Error?e.message:String(e));process.exitCode=e instanceof InputError||e instanceof SyntaxError?2:1}
