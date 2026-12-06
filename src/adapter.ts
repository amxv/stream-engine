import {createHash} from 'node:crypto';
import type {Candidate} from './model.ts';
export function adapt(raw:unknown,provider:string):Candidate[]{
 if(!raw||typeof raw!=='object'||!Array.isArray((raw as {streams?:unknown}).streams))throw new Error('upstream response must contain streams array');
 const entries=(raw as {streams:unknown[]}).streams;
 const result:Candidate[]=[];
 const seen=new Set<string>();
 for(const value of entries){
 if(!value||typeof value!=='object'||Array.isArray(value))continue;
 const p=value as Record<string,unknown>;
 if(!['url','infoHash','externalUrl','ytId'].some(k=>typeof p[k]==='string'&&p[k]))continue;
 const hints=(p.behaviorHints&&typeof p.behaviorHints==='object'?p.behaviorHints:{}) as Record<string,unknown>;
 const description=typeof p.description==='string'?p.description:typeof p.title==='string'?p.title:'';
 const text=[description,typeof p.name==='string'?p.name:''].join('\n');
 const seed=text.match(/(?:^|[\s|·])(?:👤|🌱|seeders?\s*[:=]?)\s*(\d+)\b/i)??text.match(/\b(\d+)\s+seeds?\b/i);
 const size=typeof hints.videoSize==='number'&&Number.isSafeInteger(hints.videoSize)&&hints.videoSize>=0?hints.videoSize:undefined;
 const filename=typeof hints.filename==='string'?hints.filename:undefined;
 const subtitles=Array.isArray(p.subtitles)?p.subtitles:undefined;
 // Stremio subtitle objects are external subtitle offers, not proof of embedded tracks.
 void subtitles;
 const id=createHash('sha256').update(provider+'\0'+JSON.stringify(p)).digest('hex');
 if(seen.has(id))continue;
 seen.add(id);
 const seeds=seed?Number(seed[1]):undefined;
 result.push({id,...(filename?{filename}:{description:description.split('\n')[0]}),...(Number.isSafeInteger(seeds)?{seeders:seeds}:{}),...(size!==undefined?{sizeBytes:size}:{}),availability:typeof p.infoHash==='string'?'p2p':'unknown',playback:p});
 }
 return result;
}
