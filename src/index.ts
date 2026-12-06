export * from './model.ts';
export * from './schema.ts';
export * from './normalize.ts';
export * from './rank.ts';
export * from './format.ts';
import {rank,qualityKey} from './rank.ts';
import {labels} from './format.ts';
import {config,candidates} from './schema.ts';
export function explain(input:unknown,settings:unknown={}){
 const c=config(settings),r=rank(candidates(input),c);
 return {...r,results:r.results.map((s,i)=>({id:s.id,rank:i+1,labels:labels(s),rankKey:qualityKey(s,c),evidence:s.evidence,availability:s.availability}))};
}
