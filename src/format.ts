import type {Stream} from './model.ts';
export function labels(s:Stream):string[]{
 const a:string[]=[];
 if(s.resolution)a.push(s.resolution===2160?'4K':s.resolution===4320?'8K':s.resolution+'p');
 if(s.imax==='yes')a.push('IMAX');
 for(const [k,v] of [['dv','DV'],['hdr10plus','HDR10+'],['hdr10','HDR10'],['hdr','HDR']] as const)
 if(s.dynamicRange.includes(k)&&!(k==='hdr'&&(s.dynamicRange.includes('hdr10')||s.dynamicRange.includes('hdr10plus'))))a.push(v);
 if(s.englishSubtitles==='yes')a.push(s.subtitleEvidence==='provider'||s.subtitleEvidence==='probe'?'Eng subs':'Eng subs?');
 return a;
}
const sourceLabel={unknown:'',remux:'Remux',bluray:'BluRay',webdl:'WEB-DL',webrip:'WEBRip',hdtv:'HDTV',dvd:'DVD',cam:'CAM',screener:'Screener'};
export function format(s:Stream,best=false):Record<string,unknown>{
 const l=labels(s), visual=l.filter(x=>!x.startsWith('Eng subs'));
 const detail=[...l.filter(x=>x.startsWith('Eng subs')),sourceLabel[s.source],s.sizeBytes===null?'':(s.sizeBytes/1e9).toFixed(1)+' GB',s.seeders===null?'':s.seeders+' seeds'].filter(Boolean);
 const hints=(s.playback.behaviorHints??{}) as Record<string,unknown>;
 return {...s.playback,name:[best?'Best':'',...visual].filter(Boolean).join(' · ')||'Stream',description:[detail.join(' · '),s.filename??''].filter(Boolean).join('\n'),behaviorHints:{...hints,...(s.filename?{filename:s.filename}:{}),...(s.sizeBytes!==null?{videoSize:s.sizeBytes}:{})}};
}
