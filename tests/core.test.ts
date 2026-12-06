import {test} from 'node:test';
import assert from 'node:assert/strict';
import {normalize,rank,format,labels,config,explain,candidates} from '../src/index.ts';
import {adapt} from '../src/adapter.ts';
import type {Candidate} from '../src/model.ts';
const c=(id:string,tag:string,seeders:number|null=10,extra:Partial<Candidate>={}):Candidate=>({id,title:'Example',filename:'Example.2024.'+tag,seeders,availability:'p2p',...extra});
const fixtures=[c('A','IMAX.2160p.WEB-DL.DV.HDR10.Eng.Subs',40),c('B','2160p.WEB-DL.DV.HDR10',900),c('C','1080p.WEB-DL.SDR',1700),c('D','2160p.WEB-DL.DV.HDR10',300),c('E','2160p.CAM',5000),c('F','IMAX.2160p.WEB-DL',0)];
test('best quality and IMAX pinned, then seed order',()=>{
 const r=rank(fixtures);assert.deepEqual(r.results.map(s=>s.id),['A','C','B','D']);assert.deepEqual(r.reasons,['IMAX_TIEBREAK']);assert.equal(r.excluded.length,2);
});
test('permutation and limit invariance',()=>{assert.deepEqual(rank([...fixtures].reverse()),rank(fixtures));assert.equal(rank(fixtures,config({ranking:{maxResults:1}})).selectedId,'A')});
test('4K above 1080p IMAX',()=>assert.equal(rank([c('a','1080p.IMAX',999),c('b','2160p',1)]).selectedId,'b'));
test('DV only incompatible vs explicit HDR10 fallback',()=>assert.deepEqual(rank([c('a','2160p.DV'),c('b','2160p.DV.HDR10')],config({device:{supportsDV:false}})).results.map(s=>s.id),['b']));
for(const [tag,expected] of [['2160p.HDR10+',['4K','HDR10+']],['2160p.HDR10',['4K','HDR10']],['2160p.HDR',['4K','HDR']],['1080p.HDRip.10bit',['1080p']],['480p.DVDRip',['480p']],['2160p.Dolby.Vision.HDR10',['4K','DV','HDR10']],['1080p.English.Audio',['1080p']],['1080p.Eng.Subs',['1080p','Eng subs?']]] as const)
test('parse '+tag,()=>assert.deepEqual(labels(normalize(c('x',tag))),expected));
test('title words not tags',()=>assert.deepEqual(labels(normalize({id:'x',title:'IMAX DV',filename:'IMAX.DV.2024.1080p.WEB-DL'})),['1080p']));
test('structured English subs, complete no-English list overrides filename',()=>{
 assert.deepEqual(labels(normalize(c('x','1080p',1,{subtitleTracks:['en-US']}))),['1080p','Eng subs']);
 assert.equal(normalize(c('x','1080p.Eng.Subs',1,{subtitleTracks:['fr'],subtitleTracksComplete:true})).englishSubtitles,'no');
});
test('strict subtitles excludes filename claim',()=>assert.equal(rank([c('x','1080p.Eng.Subs')],config({filter:{requireEnglishSubtitles:true}})).results.length,0));
test('ready zero seeds eligible; unknown behind viable',()=>assert.equal(rank([c('u','2160p',null,{availability:'unknown'}),c('r','1080p',0,{availability:'ready'})]).selectedId,'r'));
test('dedupe file index, not whole torrent',()=>{
 const p={infoHash:'abc',fileIdx:1};assert.deepEqual(rank([c('a','1080p',2,{playback:p}),c('b','1080p',1,{playback:p}),c('c','1080p',1,{playback:{...p,fileIdx:2}})]).results.map(x=>x.id),['a','c']);
});
test('preserve playback and avoid secrets in explanation',()=>{
 const p={url:'https://example.test/secret',behaviorHints:{proxyHeaders:{request:{Authorization:'secret'}}},subtitles:[{id:'x',lang:'en'}]};
 const x=c('a','2160p',3,{playback:p});assert.deepEqual(format(normalize(x)).url,p.url);assert.deepEqual((format(normalize(x)).behaviorHints as any).proxyHeaders,p.behaviorHints.proxyHeaders);assert.ok(!JSON.stringify(explain([x])).includes('secret'));assert.equal(x.playback,p);
});
test('empty and config validation',()=>{assert.equal(rank([]).selectedId,null);assert.throws(()=>config({unknown:true}));assert.throws(()=>candidates([{id:'x'},{id:'x'}]));});
test('provider adapter seed label, external subtitles not embedded',()=>{
 const [x]=adapt({streams:[{infoHash:'abc',fileIdx:0,name:'Provider',description:'Example.2024.2160p.WEB-DL\n👤 54',subtitles:[{lang:'en'}]}]},'fixture');
 assert.equal(x.seeders,54);assert.equal(normalize(x).englishSubtitles,'unknown');assert.equal(normalize(x).resolution,2160);
});
