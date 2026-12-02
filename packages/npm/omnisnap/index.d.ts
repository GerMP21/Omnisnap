// Written by hand. The fields of Summary, Result and Cause are checked against
// schema/summary.schema.json by test/api.test.mjs ("declarations match the
// schema field names"): change them in the same change as the schema.
export type Tier = 'report' | 'info';
export type PageStatus = 'ok' | 'diverged' | 'failed' | 'unreachable';

export interface Box { baseline: [number, number, number, number] | null; engine: [number, number, number, number] | null; }
export interface Delta { dw: number; dh: number; dx: number; dy: number; dln: number; }
export interface Evidence {
  mechanism: string | null;
  consensus: 'baseline-odd' | 'engine-odd' | 'all-differ' | null;
  perception: number | null;
  ink: number | null;
  intent: string[] | null;
  calibration?: { explained: boolean; by: Array<{ model: string; expected?: number; tol?: number; dw?: number; dh?: number }> };
}
export interface Cause {
  id: string;
  tier: Tier;
  title: string;
  kinds: string[];
  consequences: string[];
  selector: string;
  boxes: Box;
  delta: Delta;
  kb: string | null;
  kbDetail?: { id: string; title: string; explanation: string; fix: string };
  /** Hosts whose requests the engine blocked and that this element uses. */
  blockedBy?: string[];
  evidence: Evidence;
  score: number | null;
  count: number;
  instances: string[];
}
export interface Viewport { width: number; height: number; deviceScaleFactor?: number }
export interface Result {
  host: { os: string; arch: string; id: string };
  page: { slug: string; url: string };
  baseline: { engine: string; version: string };
  engine: { engine: string; family: string; version: string; profile: string };
  status: PageStatus;
  /** Present when the job had several viewports: the one this result was captured at. */
  viewport?: Viewport;
  warnings: string[];
  stats: { matchRate: number; report: number; info: number; ms: number };
  shots?: { baseline: { src: string; w: number; h: number }; engine: { src: string; w: number; h: number } };
  findings?: string;
  causes: Cause[];
  intent: Array<{ engine: 'baseline' | 'engine'; selector: string; relations: string[]; px: number; keptBy: string[] }>;
  blocked: { baseline: string[]; engine: string[] };
  dynamic: { baseline: string[]; engine: string[] };
  audit?: { baseline: Array<{ check: string; selector: string; box: number[]; severity: string }>; engine: Array<{ check: string; selector: string; box: number[]; severity: string }> };
}
export interface Summary {
  $schema: string;
  tool: { name: 'omnisnap'; version: string };
  generated: string;
  job: Record<string, unknown>;
  hosts: Array<{ machine: { os: string; arch: string; id: string }; engines: unknown[] }>;
  skipped: Array<{ host?: string; engine: string; reason: string }>;
  pages: Array<{ slug: string; url: string; report: number; info: number }>;
  results: Result[];
}
export interface RunOptions {
  pages: Array<string | { url: string; slug?: string }>;
  engines?: string[];
  baseline?: string;
  runs?: number;
  out?: string;
  viewport?: Viewport;
  /** The job's `viewports` field: 1 to 8 viewports, each capturing every page under its own slug (`<slug>--390x844`). Not together with `viewport`. */
  viewports?: Viewport[];
  timeouts?: { navigationMs?: number; scriptMs?: number };
  probes?: boolean;
  fontParity?: boolean;
  /** No bot-wall rule for small pages and no small-page warning (planted and test pages). */
  allowSmallPages?: boolean;
  /** Browsers alive at once (`--max-browsers`, default 3); more engines run in groups. The binary validates it. */
  maxBrowsers?: number;
  /** The job's `neutral` field: fresh profiles, branded blocking disabled where possible. */
  neutral?: boolean;
  /** The job's `hostId` field: names this machine in `host.json`, each result's `host.id` and merge (default `<os>-<arch>`). */
  hostId?: string;
  /** The config file (`--config`, resolved against the caller's working directory), or `false` for none (`--no-config`). Default: the binary reads `omnisnap.config.json` from the directory it starts in (`cwd`) when it exists; the job's own fields win over it. */
  config?: string | false;
  /** The directory the binary starts in. `out` is resolved against the caller's working directory, not this one. */
  cwd?: string;
  onProgress?: (event: unknown) => void;
}
/**
 * The `warning` progress event (progress/1.json): a warning, hint or skip note
 * the human output prints, with the engine or page (slug) it is about.
 * onProgress receives it with the other events.
 */
export interface WarningEvent { ts: string; type: 'warning'; message: string; engine?: string; page?: string; }
export class OmnisnapError extends Error { code: number | null; stderr: string; args: string[]; }
export function run(options: RunOptions): Promise<Summary>;
export function browsers(): Promise<Array<{ id: string; name: string; family: string; protocol: string; executable: string; version: string; source: string; notes?: string[] }>>;
export function merge(bundles: string[], out: string, options?: { onProgress?: (event: unknown) => void }): Promise<Summary>;
export function report(bundle: string): Promise<string>;
export function resolveBinary(): string;
export function runBinary(args: string[], options?: { onProgress?: (event: unknown) => void; cwd?: string; env?: Record<string, string> }): Promise<{ code: number; stdout: string; stderr: string; done: unknown }>;
