import {compareText,type Config,type Candidate,type Stream} from './model.ts';
import {normalize} from './normalize.ts';
import {config} from './schema.ts';
const sourceRank={unknown:0,dvd:1,hdtv:2,webrip:3,webdl:4,bluray:5,remux:6,cam:-2,screener:-1};
const trusted=(s:Stream)=>s.subtitleEvidence==='provider'||s.subtitleEvidence==='probe';
export function dynamicRank(s:Stream,c:Config):number {
 const d=s.dynamicRange, p=c.device;
 const fallback=(d.includes('hdr10')&&p.supportsHDR10)||(d.includes('hdr10plus')&&p.supportsHDR10Plus);
 if(d.includes('dv')&&p.supportsDV)return fallback?6:5;
 if(d.includes('hdr10plus')&&p.supportsHDR10Plus)return 4;
 if(d.includes('hdr10')&&p.supportsHDR10)return 3;
 if(d.includes('hdr'))return 2;
 if(d.includes('sdr')||!d.length)return 1;
 return -1;
}
export function qualityKey(s:Stream,c:Config):number[]{
 return [s.resolution??0,dynamicRank(s,c),sourceRank[s.source],Number(c.ranking.preferImax&&s.imax==='yes'),c.ranking.preferEnglishSubtitles&&s.englishSubtitles==='yes'?(trusted(s)?2:1):0,s.seeders??-1];
}
export function exclusion(s:Stream,c:Config):string[]{
 const f=c.filter, out:string[]=[];
 if(!s.matched)out.push('MISMATCH_OR_EXTRA');
 if(f.excludeSources.includes(s.source))out.push('EXCLUDED_SOURCE_'+s.source.toUpperCase());
 if(s.resolution!==null&&s.resolution>c.device.maxResolution)out.push('UNSUPPORTED_RESOLUTION');
 if(f.minResolution!==null&&(s.resolution===null||s.resolution<f.minResolution))out.push('BELOW_MIN_RESOLUTION');
 if(dynamicRank(s,c)<0)out.push('UNSUPPORTED_DYNAMIC_RANGE');
 if(s.availability==='unavailable'||(s.availability==='pending'&&!f.allowPending))out.push('UNAVAILABLE');
 if(s.availability==='p2p'||s.availability==='unknown'){
 if(s.seeders===null&&!f.allowUnknownSeeders)out.push('UNKNOWN_SEEDERS');
 if(s.seeders!==null&&s.seeders<f.minSeeders)out.push(s.seeders===0?'ZERO_SEEDERS':'BELOW_MIN_SEEDERS');
 }
 if(f.maxSizeBytes!==null&&s.sizeBytes!==null&&s.sizeBytes>f.maxSizeBytes)out.push('ABOVE_MAX_SIZE');
 if(f.requireEnglishSubtitles&&(s.englishSubtitles!=='yes'||!trusted(s)))out.push('ENGLISH_SUBTITLES_NOT_VERIFIED');
 return out;
}
const compareKey=(a:number[],b:number[])=>{for(let i=0;i<a.length;i++){if(a[i]!==b[i])return b[i]-a[i]}return 0};
const availabilityRank=(s:Stream)=>s.availability==='ready'||(s.availability==='p2p'&&(s.seeders??0)>0)?2:s.availability==='pending'?0:1;
export function rank(input:Candidate[],c:Config=config()){
 const excluded:{id:string;reasons:string[]}[]=[];
 const warnings:{id:string;reason:string}[]=[];
 const eligible:Stream[]=[];
 for(const item of input){
 const s=normalize(item), reasons=exclusion(s,c);
 if(reasons.length){excluded.push({id:s.id,reasons});continue}
 if(s.seeders===null&&s.availability!=='ready')warnings.push({id:s.id,reason:'UNKNOWN_SEEDERS'});
 if(s.resolution===null)warnings.push({id:s.id,reason:'UNKNOWN_RESOLUTION'});
 if(s.sizeBytes===null&&c.filter.maxSizeBytes!==null)warnings.push({id:s.id,reason:'UNKNOWN_SIZE'});
 eligible.push(s);
 }
 const quality=(a:Stream,b:Stream)=>compareKey(qualityKey(a,c),qualityKey(b,c))||compareText(a.id,b.id);
 const bestCompare=(a:Stream,b:Stream)=>availabilityRank(b)-availabilityRank(a)||quality(a,b);
 const seedCompare=(a:Stream,b:Stream)=>(b.seeders??-1)-(a.seeders??-1)||quality(a,b);
 const unique=new Map<string,Stream>();
 for(const s of eligible.sort(bestCompare)){
 if(unique.has(s.identity)){excluded.push({id:s.id,reasons:['DUPLICATE']});continue}unique.set(s.identity,s);
 }
 const all=[...unique.values()].sort(bestCompare);
 const winner=all[0], runner=all[1];
 const reasons:string[]=[];
 if(winner&&c.ranking.mode!=='seeders'){
 if(!runner)reasons.push('ONLY_ELIGIBLE');
 else if(availabilityRank(winner)!==availabilityRank(runner))reasons.push('PREFERRED_AVAILABILITY');
 else {const a=qualityKey(winner,c),b=qualityKey(runner,c);const k=a.findIndex((v,i)=>v!==b[i]);reasons.push(['BEST_RESOLUTION','PREFERRED_DYNAMIC_RANGE','PREFERRED_SOURCE','IMAX_TIEBREAK','ENGLISH_SUBTITLES_TIEBREAK','SEEDER_TIEBREAK'][k]??'STABLE_ID_TIEBREAK');}
 }
 let ordered=all;
 if(c.ranking.mode==='best-then-seeders')ordered=winner?[winner,...all.slice(1).sort(seedCompare)]:[];
 if(c.ranking.mode==='seeders'){ordered=all.sort(seedCompare);if(ordered.length)reasons.push('SEEDER_ORDER');}
 for(const s of ordered.slice(c.ranking.maxResults))excluded.push({id:s.id,reasons:['RESULT_LIMIT']});
 const results=ordered.slice(0,c.ranking.maxResults);
 if(results[0]&&availabilityRank(results[0])<2)warnings.push({id:results[0].id,reason:'PLAYABILITY_UNCONFIRMED'});
 excluded.sort((a,b)=>compareText(a.id,b.id));warnings.sort((a,b)=>compareText(a.id,b.id)||compareText(a.reason,b.reason));
 return {version:1,selectedId:results[0]?.id??null,reasons,results,excluded,warnings,config:c};
}
