import {test} from 'node:test';
import assert from 'node:assert/strict';
import {createServer} from 'node:http';
import {spawn} from 'node:child_process';
import {once} from 'node:events';
test('HTTP endpoints and upstream relay',async()=>{
 const fixture=createServer((_req,res)=>{res.setHeader('content-type','application/json');res.end(JSON.stringify({streams:[
 {infoHash:'a',fileIdx:0,description:'Example.2024.IMAX.2160p.WEB-DL.DV.HDR10\n👤 40'},
 {infoHash:'b',fileIdx:0,description:'Example.2024.2160p.WEB-DL.DV.HDR10\n👤 900'},
 {infoHash:'c',fileIdx:0,description:'Example.2024.1080p.WEB-DL\n👤 1700'}
 ]}))});
 fixture.listen(0,'127.0.0.1');await once(fixture,'listening');
 const addr=fixture.address();assert.ok(addr&&typeof addr!=='string');
 const probe=createServer();probe.listen(0,'127.0.0.1');await once(probe,'listening');const p=probe.address();assert.ok(p&&typeof p!=='string');const port=p.port;await new Promise<void>(r=>probe.close(()=>r()));
 const proc=spawn(process.execPath,['src/server.ts'],{env:{...process.env,HOST:'127.0.0.1',PORT:String(port),STREAM_UPSTREAMS:'http://127.0.0.1:'+addr.port,STREAM_CONFIG:'',STREAM_API_TOKEN:''},stdio:['ignore','ignore','pipe']});
 try{
 const base='http://127.0.0.1:'+port;
 let ready=false;
 for(let i=0;i<50;i++){try{ready=(await fetch(base+'/healthz')).ok;if(ready)break}catch{}await new Promise(r=>setTimeout(r,50))}
 assert.ok(ready);
 const manifest=await (await fetch(base+'/manifest.json')).json();assert.equal(manifest.id,'local.stream-engine');
 const result=await (await fetch(base+'/stream/movie/tt1234567.json')).json();
 assert.deepEqual(result.streams.map((s:any)=>s.infoHash),['a','c','b']);
 assert.match(result.streams[0].name,/Best · 4K · IMAX · DV · HDR10/);
 const exp=await fetch(base+'/v1/explain',{method:'POST',body:JSON.stringify([{id:'a',resolution:2160,availability:'ready'}])});assert.equal((await exp.json()).selectedId,'a');
 const bad=await fetch(base+'/v1/rank',{method:'POST',body:'{}'});assert.equal(bad.status,400);
 }finally{proc.kill();await new Promise<void>(r=>fixture.close(()=>r()))}
});
