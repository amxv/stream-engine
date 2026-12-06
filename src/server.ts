import {createServer,type IncomingMessage,type ServerResponse} from 'node:http';
import {readFileSync} from 'node:fs';
import {config,configSchema,candidateSchema,candidate,candidates,InputError} from './schema.ts';
import {normalize,rank,format,explain} from './index.ts';
import {adapt} from './adapter.ts';
const settings=config(process.env.STREAM_CONFIG?JSON.parse(readFileSync(process.env.STREAM_CONFIG,'utf8')):{});
const upstreams=(process.env.STREAM_UPSTREAMS??'').split(',').map(s=>s.trim()).filter(Boolean).map(s=>{
 const u=new URL(s);if(!['http:','https:'].includes(u.protocol))throw new Error('HTTP(S) upstream required');
 if(u.search||u.hash)throw new Error('upstream base cannot have query/fragment');return u.href.replace(/\/manifest\.json$/,'').replace(/\/$/,'');
});
const port=Number(process.env.PORT??8787),host=process.env.HOST??'127.0.0.1';
if(!['127.0.0.1','::1','localhost'].includes(host)&&!process.env.STREAM_API_TOKEN)throw new Error('non-loopback requires STREAM_API_TOKEN');
const reply=(res:ServerResponse,status:number,data:unknown)=>{res.writeHead(status,{'content-type':'application/json; charset=utf-8','access-control-allow-origin':'*'});res.end(JSON.stringify(data))};
async function body(req:IncomingMessage){
 let size=0;const parts:Buffer[]=[];
 for await(const chunk of req){const b=Buffer.from(chunk);size+=b.length;if(size>2_000_000)throw new InputError('request too large');parts.push(b)}
 return JSON.parse(Buffer.concat(parts).toString('utf8'));
}
const manifest={id:'local.stream-engine',version:'0.1.0',name:'Stream Engine',description:'Best quality first, then seeds. Operator-provided streams.',resources:['stream'],types:['movie','series'],catalogs:[],idPrefixes:['tt']};
const server=createServer(async(req,res)=>{
 try{
 const path=new URL(req.url??'/','http://localhost').pathname,method=req.method;
 if(method==='GET'&&path==='/healthz'){reply(res,200,{ok:true,upstreams:upstreams.length});return}
 if(method==='GET'&&path==='/manifest.json'){reply(res,200,manifest);return}
 const match=path.match(/^\/stream\/(movie|series)\/(tt\d+(?::\d+:\d+)?)\.json$/);
 if(method==='GET'&&match){
 if(!upstreams.length){reply(res,503,{error:'NO_UPSTREAMS_CONFIGURED'});return}
 const outcomes=await Promise.allSettled(upstreams.map(async(base,i)=>{
 const response=await fetch(base+'/stream/'+match[1]+'/'+match[2]+'.json',{signal:AbortSignal.timeout(8000),redirect:'error'});
 if(!response.ok)throw new Error('upstream HTTP '+response.status);
 return adapt(await response.json(),'provider-'+i);
 }));
 const usable=outcomes.flatMap(x=>x.status==='fulfilled'?x.value:[]);
 if(outcomes.every(x=>x.status==='rejected')){reply(res,502,{error:'UPSTREAMS_UNAVAILABLE'});return}
 const result=rank(usable,settings);
 reply(res,200,{streams:result.results.map((s,i)=>format(s,i===0&&settings.ranking.mode!=='seeders'))});return;
 }
 if(process.env.STREAM_API_TOKEN&&req.headers.authorization!=='Bearer '+process.env.STREAM_API_TOKEN){reply(res,401,{error:'UNAUTHORIZED'});return}
 if(method==='GET'&&path==='/v1/schema'){reply(res,200,{config:configSchema,candidate:candidateSchema});return}
 if(method==='POST'&&['/v1/parse','/v1/rank','/v1/explain'].includes(path)){
 const input=await body(req);
 if(path==='/v1/parse'){reply(res,200,normalize(candidate(input)));return}
 if(path==='/v1/explain'){reply(res,200,explain(input,settings));return}
 const result=rank(candidates(input),settings);
 reply(res,200,{...result,streams:result.results.map((s,i)=>format(s,i===0&&settings.ranking.mode!=='seeders'))});return;
 }
 reply(res,404,{error:'NOT_FOUND'});
 }catch(e){reply(res,e instanceof InputError||e instanceof SyntaxError?400:500,{error:e instanceof InputError||e instanceof SyntaxError?'INVALID_INPUT':'INTERNAL_ERROR'})}
});
server.listen(port,host,()=>console.error('Stream Engine listening on '+host+':'+port));
