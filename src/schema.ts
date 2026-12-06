import {Ajv} from 'ajv';
import {defaults,sources,ranges,type Config,type ConfigInput,type Candidate} from './model.ts';
const ajv = new Ajv({allErrors:true,strict:false});
const bool={type:'boolean'}, nullableInt={type:['integer','null'],minimum:0}, resolution={enum:[null,480,720,1080,2160,4320]}, presence={enum:['yes','no','unknown']};
const obj=(properties:Record<string,unknown>,required:string[]=[])=>({type:'object',additionalProperties:false,properties,required});
export const configSchema = {...obj({version:{const:1},filter:obj({excludeSources:{type:'array',items:{enum:sources},uniqueItems:true},minResolution:resolution,minSeeders:{type:'integer',minimum:0},maxSizeBytes:nullableInt,requireEnglishSubtitles:bool,allowUnknownSeeders:bool,allowPending:bool}),ranking:obj({mode:{enum:['best-then-seeders','quality','seeders']},preferImax:bool,preferEnglishSubtitles:bool,maxResults:{type:'integer',minimum:1,maximum:1000}}),device:obj({supportsDV:bool,supportsHDR10:bool,supportsHDR10Plus:bool,maxResolution:{enum:[480,720,1080,2160,4320]}})}),$schema:'http://json-schema.org/draft-07/schema#'};
const str={type:'string',minLength:1};
export const candidateSchema = {...obj({id:str,filename:str,title:str,description:{type:'string'},resolution,dynamicRange:{type:'array',items:{enum:ranges},uniqueItems:true},source:{enum:sources},imax:presence,englishSubtitles:presence,subtitleEvidence:{enum:['probe','provider','filename','unknown']},subtitleTracks:{type:'array',items:str},subtitleTracksComplete:bool,seeders:nullableInt,sizeBytes:nullableInt,availability:{enum:['ready','p2p','pending','unavailable','unknown']},matched:bool,identity:str,playback:{type:'object'}},['id']),$schema:'http://json-schema.org/draft-07/schema#'};
const cv=ajv.compile(configSchema), sv=ajv.compile(candidateSchema);
export class InputError extends Error {}
export function config(input:unknown={}):Config {
 if(!cv(input)) throw new InputError('config: '+ajv.errorsText(cv.errors));
 const x=input as ConfigInput;
 return {version:1,filter:{...defaults.filter,...x.filter},ranking:{...defaults.ranking,...x.ranking},device:{...defaults.device,...x.device}};
}
export function candidate(input:unknown):Candidate {
 if(!sv(input)) throw new InputError('candidate: '+ajv.errorsText(sv.errors));
 return input as unknown as Candidate;
}
export function candidates(input:unknown):Candidate[]{
 if(!Array.isArray(input)) throw new InputError('expected candidate array');
 const values=input.map(candidate);
 if(new Set(values.map(x=>x.id)).size!==values.length) throw new InputError('candidate IDs must be unique');
 return values;
}
