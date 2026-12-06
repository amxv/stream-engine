export const sources = ['unknown','dvd','hdtv','webrip','webdl','bluray','remux','cam','screener'] as const;
export const ranges = ['dv','hdr10plus','hdr10','hdr','sdr'] as const;
export type Source = typeof sources[number];
export type Range = typeof ranges[number];
export type Presence = 'yes'|'no'|'unknown';
export type Evidence = 'probe'|'provider'|'filename'|'unknown';
export type Availability = 'ready'|'p2p'|'pending'|'unavailable'|'unknown';
export interface Candidate {
  id: string; filename?: string; title?: string; description?: string;
  resolution?: number|null; dynamicRange?: Range[]; source?: Source;
  imax?: Presence; englishSubtitles?: Presence; subtitleEvidence?: Evidence;
  subtitleTracks?: string[]; subtitleTracksComplete?: boolean;
  seeders?: number|null; sizeBytes?: number|null; availability?: Availability;
  matched?: boolean; identity?: string; playback?: Record<string,unknown>;
}
export interface Stream {
  id: string; filename: string|null; resolution: number|null; dynamicRange: Range[];
  source: Source; imax: Presence; englishSubtitles: Presence; subtitleEvidence: Evidence;
  seeders: number|null; sizeBytes: number|null; availability: Availability;
  evidence: Record<string,Evidence>; identity: string; matched: boolean; playback: Record<string,unknown>;
}
export const defaults = {
  version: 1,
  filter: {excludeSources: ['cam','screener'] as Source[], minResolution: null as number|null, minSeeders: 1, maxSizeBytes: null as number|null, requireEnglishSubtitles: false, allowUnknownSeeders: true, allowPending: false},
  ranking: {mode:'best-then-seeders' as 'best-then-seeders'|'quality'|'seeders', preferImax:true, preferEnglishSubtitles:true, maxResults:20},
  device: {supportsDV:true, supportsHDR10:true, supportsHDR10Plus:false,maxResolution:2160}
};
export type Config = typeof defaults;
export type ConfigInput = {version?:number;filter?:Partial<Config['filter']>;ranking?:Partial<Config['ranking']>;device?:Partial<Config['device']>};
export const compareText = (a:string,b:string) => Buffer.compare(Buffer.from(a),Buffer.from(b));
