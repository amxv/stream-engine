import {parseTorrentTitle} from '@viren070/parse-torrent-title';
import type {Candidate,Stream,Range,Source,Evidence,Presence} from './model.ts';
const token=(s:string,pattern:string)=>new RegExp('(?:^|[^a-z0-9])(?:'+pattern+')(?![a-z0-9])','i').test(s);
const safeNumber=(n:unknown)=>typeof n==='number'&&Number.isSafeInteger(n)&&n>=0?n:null;
export function normalize(c:Candidate):Stream {
 const filename=c.filename??null;
 const raw=filename??c.description??'';
 const parsed=parseTorrentTitle(raw);
 const title=c.title??parsed.title??'';
 // Remove the known title only at the start; avoid treating title words as technical tags.
 const canon=(s:string)=>s.toLowerCase().replace(/[^a-z0-9]/g,'');
 let suffix=raw;
 if(title&&canon(raw).startsWith(canon(title))){
   let i=0,n=0;while(i<raw.length&&n<canon(title).length){if(/[a-z0-9]/i.test(raw[i]))n++;i++}suffix=raw.slice(i);
 } else if(c.title) {suffix='';}
 else {const match=raw.match(/(?:^|[^a-z0-9])(?:19\d{2}|20\d{2}|2160p|1080p|720p|480p|4k)(?![a-z0-9])/i);suffix=match?raw.slice(match.index):'';}
 const evidence:Record<string,Evidence>={};
 const field=<T>(key:string,explicit:T|undefined,inferred:T,fallback:T):T=>{
   if(explicit!==undefined){evidence[key]='provider';return explicit;}
   evidence[key]=JSON.stringify(inferred)===JSON.stringify(fallback)?'unknown':'filename';return inferred;
 };
 let r:number|null=null;
 for(const [n,p] of [[4320,'4320p|8k'],[2160,'2160p|4k|uhd'],[1080,'1080p'],[720,'720p'],[480,'480p']] as const)if(token(suffix,p)){r=n;break;}
 const dyn:Range[]=[];
 if(token(suffix,'dv|dolby[ ._-]+vision|dovi'))dyn.push('dv');
 if(token(suffix,'hdr10\\+|hdr10plus'))dyn.push('hdr10plus');
 if(token(suffix,'hdr10(?!\\+)'))dyn.push('hdr10');
 if(token(suffix,'hdr')&&!dyn.some(x=>x==='hdr10'||x==='hdr10plus'))dyn.push('hdr');
 if(token(suffix,'sdr'))dyn.push('sdr');
 let source:Source='unknown';
 for(const [s,p] of [['cam','cam|hdcam|telesync|hdts'],['screener','screener|dvdscr'],['remux','remux'],['bluray','blu[ ._-]?ray|bdrip|brrip'],['webdl','web[ ._-]?dl'],['webrip','web[ ._-]?rip'],['hdtv','hdtv'],['dvd','dvd|dvdrip']] as const)if(token(suffix,p)){source=s;break;}
 let sub:Presence='unknown',subEvidence:Evidence='unknown';
 if(c.subtitleTracks?.some(l=>/^(en|eng|english)(?:[-_].+)?$/i.test(l))){sub='yes';subEvidence='provider';}
 else if(c.subtitleTracks&&c.subtitleTracksComplete){sub='no';subEvidence='provider';}
 else if(c.englishSubtitles&&c.englishSubtitles!=='unknown'){sub=c.englishSubtitles;subEvidence=c.subtitleEvidence??'provider';}
 else if(token(suffix,'(?:eng|english)[ ._-]+(?:subs?|subtitles?)|(?:subs?|subtitles?)[ ._-]+(?:eng|english)')){sub='yes';subEvidence='filename';}
 evidence.englishSubtitles=subEvidence;
 const playback=c.playback??{};
 const identity=c.identity??(typeof playback.infoHash==='string'&&Number.isInteger(playback.fileIdx)?'torrent:'+playback.infoHash.toLowerCase()+':'+playback.fileIdx:typeof playback.url==='string'?'url:'+playback.url:'id:'+c.id);
 const resolution=field('resolution',c.resolution,r,null);
 const dynamicRange=field('dynamicRange',c.dynamicRange,dyn,[]);
 const imax=field<Presence>('imax',c.imax,token(suffix,'imax(?:[ ._-]+enhanced)?')?'yes':'unknown','unknown');
 return {id:c.id,filename,resolution,dynamicRange,source:field('source',c.source,source,'unknown'),imax,englishSubtitles:sub,subtitleEvidence:subEvidence,seeders:field('seeders',safeNumber(c.seeders)??undefined,null,null),sizeBytes:field('sizeBytes',safeNumber(c.sizeBytes)??undefined,null,null),availability:field('availability',c.availability,'unknown','unknown'),evidence,identity,matched:c.matched!==false&&!token(suffix,'sample|trailer|featurette'),playback};
}
