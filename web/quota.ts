import type { ModelInfo } from "./models";

// Official console quota-table helpers. The model limits come from the
// official /inference/go/v1/models response (go.monthly_usage); estimated
// requests replicate the console's fallback estimator when go.requests is
// absent (token profile lookup + 5h/month usage ratio).

type TokenProfile = { input: number; cached: number; output: number };
const DEFAULT_PROFILE: TokenProfile = { input: 800, cached: 65000, output: 250 };
const PROFILES: Record<string, TokenProfile> = {
  "grok-4.7": { input: 390, cached: 32500, output: 120 },
  "glm-5.3-flash": { input: 1000, cached: 55000, output: 200 },
  "glm-5.3": { input: 700, cached: 52000, output: 150 },
  "glm-5.4": { input: 700, cached: 52000, output: 150 },
  "glm-5.2": { input: 700, cached: 52000, output: 150 },
  "gpt-6-luna": { input: 1000, cached: 50000, output: 220 },
  "gpt-5.6-luna": { input: 1000, cached: 50000, output: 220 },
  "claude-haiku-5-5": { input: 1100, cached: 55000, output: 240 },
  "kimi-k3.1-pro": { input: 1050, cached: 76500, output: 300 },
  "kimi-k3.2-flash": { input: 1050, cached: 76500, output: 300 },
  "kimi-k3": { input: 1050, cached: 76500, output: 300 },
  "longcat-2.5": { input: 920, cached: 88900, output: 200 },
  "step-5": { input: 1000, cached: 55000, output: 200 },
  "step-5-preview": { input: 1000, cached: 55000, output: 200 },
  "deepseek-v4.1-flash": { input: 410, cached: 71300, output: 310 },
  "deepseek-v4-pro": { input: 750, cached: 82000, output: 290 },
  "minimax-m3.1-flash": { input: 500, cached: 49400, output: 360 },
  "minimax-m3": { input: 510, cached: 56000, output: 190 },
  "minimax-m4": { input: 510, cached: 56000, output: 190 },
  "muse-ember-1.1": { input: 620, cached: 71400, output: 300 },
  "muse-spark-1.3-contributor": { input: 620, cached: 71400, output: 300 },
  "muse-spark-1.2-contributor": { input: 620, cached: 71400, output: 300 },
  "mimo-v2.6-flash": { input: 830, cached: 71500, output: 295 },
  "mimo-v2.6-pro": { input: 790, cached: 86000, output: 305 },
  "qwen4-max": { input: 420, cached: 66000, output: 200 },
  "qwen3.8-max": { input: 420, cached: 66000, output: 200 },
  "qwen3.8-flash": { input: 600, cached: 58000, output: 200 },
  "qwen3.7-plus": { input: 500, cached: 57000, output: 190 },
  hy4: { input: 830, cached: 71500, output: 295 },
  "hy4-flash": { input: 410, cached: 71300, output: 310 },
};

export type QuotaTier = "go" | "go-plus" | "go-teams";
export type QuotaLimit = { monthly: number; requests: number | null };
export type QuotaRow = {
  id: string;
  name: string;
  fresh: boolean;
  regions: boolean;
  featured: boolean;
  limits: Partial<Record<QuotaTier, QuotaLimit>>;
};

const TIERS: QuotaTier[] = ["go", "go-plus", "go-teams"];
const FIVE_HOUR_RATIO: Record<QuotaTier, number> = {
  go: 0.2,
  "go-plus": 0.2,
  "go-teams": 0.2,
};

function roundEstimate(v: number) {
  const step = 10 ** Math.max(0, Math.floor(Math.log10(v)) - 2);
  return Math.round(v / step) * step;
}

function estimatedRequests(model: ModelInfo, tier: QuotaTier, monthly: number) {
  const go = model.go;
  if (!go) return null;
  if (go.requests !== undefined && Number.isFinite(go.requests)) {
    if (tier === "go") return go.requests;
    const mu = go.monthly_usage;
    const base = mu?.go;
    if (!base) return go.requests;
    return roundEstimate(
      (go.requests * monthly * FIVE_HOUR_RATIO[tier]) /
        base /
        FIVE_HOUR_RATIO.go,
    );
  }
  const prices = model.cost?.text;
  const input = prices?.input?.price ?? 0;
  const output = prices?.output?.price ?? 0;
  const cached = prices?.input?.cache?.read ?? input;
  const p = PROFILES[model.id] ?? DEFAULT_PROFILE;
  const avg = (p.input * input + p.cached * cached + p.output * output) / 1e6;
  if (!(avg > 0)) return null;
  return roundEstimate((FIVE_HOUR_RATIO[tier] * monthly) / avg);
}

export function quotaRows(catalog: ModelInfo[]): QuotaRow[] {
  const out: QuotaRow[] = [];
  for (const model of catalog) {
    if (model.type && model.type !== "chat") continue;
    const go = model.go;
    if (!go) continue;
    const mu = go.monthly_usage;
    const limits: Partial<Record<QuotaTier, QuotaLimit>> = {};
    for (const tier of TIERS) {
      if (mu === null) {
        limits[tier] = { monthly: Infinity, requests: null };
        continue;
      }
      if (!mu || mu[tier] === undefined || mu[tier] === null) continue;
      const monthly = Number(mu[tier]);
      if (!Number.isFinite(monthly)) continue;
      limits[tier] = {
        monthly,
        requests: estimatedRequests(model, tier, monthly),
      };
    }
    if (!Object.keys(limits).length) continue;
    const fresh =
      !!model.release_date &&
      model.created !== undefined &&
      model.created * 1000 - Date.parse(model.release_date) < 14 * 86400000;
    out.push({
      id: model.id,
      name: model.name || model.id,
      fresh,
      regions: !!go.limited_regions,
      featured: go.featured === true,
      limits,
    });
  }
  return out;
}

export const quotaTiers: QuotaTier[] = ["go", "go-plus"];

// Collapsed quota table: official featured models, plus any pinned model
// (DeepSeek family) even when the official catalog does not mark it featured.
export function quotaDefaultRows(
  rows: QuotaRow[],
  pinned: (row: QuotaRow) => boolean,
): QuotaRow[] {
  const featured = rows.filter((r) => r.featured);
  if (!featured.length) return rows.slice(0, 9);
  const keep = new Set(featured.map((r) => r.id));
  for (const r of rows) if (pinned(r)) keep.add(r.id);
  return rows.filter((r) => keep.has(r.id));
}

export function requestsText(v: number | null | undefined) {
  if (v === undefined) return "—";
  if (v === null || !Number.isFinite(v)) return "∞";
  return v.toLocaleString("en-US");
}

export function usageText(v: number | undefined) {
  if (v === undefined) return "—";
  if (!Number.isFinite(v)) return "∞";
  return (
    "US$" +
    v.toLocaleString("en-US", {
      minimumFractionDigits: Number.isInteger(v) ? 0 : 2,
      maximumFractionDigits: 2,
    })
  );
}

export function quotaScaleX(v: number | null | undefined, max: number) {
  if (v === undefined) return 0;
  if (v === null) return 100;
  const y = Math.max(max, 1000);
  const r =
    Math.log10(Math.max(v / 100, 1)) / Math.max(Math.log10(y / 100), 0.0001);
  return Math.min(100, Math.max(4, 4 + Math.pow(r, 2.2) * 78));
}

export function quotaTicks(max: number) {
  const y = Math.max(max, 1000);
  return [100, 1000, 10000, 100000]
    .filter((v) => v <= y)
    .map((v) => ({
      value: v,
      label: v >= 1000 ? `${v / 1000}K` : String(v),
      left: quotaScaleX(v, y),
    }));
}

// Largest-remainder allocation, mirroring the official detail aggregation.
export function allocate(weights: number[], total: number): number[] {
  const out = new Array(weights.length).fill(0);
  if (total <= 0 || !weights.length) return out;
  const sum = weights.reduce((s, w) => s + (w > 0 ? w : 0), 0);
  if (!(sum > 0)) return out;
  const rems: { i: number; r: number }[] = [];
  let used = 0;
  weights.forEach((w, i) => {
    const x = w > 0 ? (w / sum) * total : 0;
    const f = Math.floor(x);
    out[i] = f;
    used += f;
    if (x - f > 0) rems.push({ i, r: x - f });
  });
  rems.sort((a, b) => b.r - a.r);
  for (let k = 0; k < rems.length && used < total; k++, used++)
    out[rems[k].i] += 1;
  return out;
}

export type MeterDetailRow = {
  model: string;
  requests: number;
  cost: number;
  allowance: number;
  tenths: number;
};
export type MeterDetail = {
  rows: MeterDetailRow[];
  total: { allowance: number; tenths: number };
};

export function buildMeterDetail(
  rows: { model: string; requests: number; cost: number; allowance: number }[],
  capNano: number,
): MeterDetail {
  let totalAllowed = 0;
  for (const r of rows) totalAllowed += r.allowance;
  const weights = rows.map((r) => (r.allowance > 0 ? r.allowance : r.cost));
  let tenths = 0;
  if (capNano > 0) {
    tenths =
      totalAllowed >= capNano
        ? 1000
        : Math.floor((totalAllowed * 100) / capNano) * 10;
  }
  const usedUnits = Math.round(totalAllowed / 1e6);
  const shares = allocate(weights, tenths);
  const units = allocate(weights, usedUnits);
  const out: MeterDetailRow[] = rows.map((r, i) => ({
    model: r.model,
    requests: r.requests,
    cost: r.cost,
    allowance: units[i] * 1e6,
    tenths: shares[i],
  }));
  out.sort((a, b) => b.tenths - a.tenths || b.cost - a.cost);
  return {
    rows: out,
    total: { allowance: usedUnits * 1e6, tenths },
  };
}
