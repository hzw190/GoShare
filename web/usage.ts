import {
  type Dashboard,
  type Log,
  type UsageData,
  type UsageMember,
  type UsageModel,
  type UsagePoint,
  type UsageSummary,
  api,
  clock,
} from "./data";

export const usageRanges = [
  { value: 1, label: "今天" },
  { value: 7, label: "近 7 天" },
  { value: 14, label: "近 14 天" },
  { value: 30, label: "近 30 天" },
];

export function emptySummary(): UsageSummary {
  return {
    calls: 0,
    tokens: 0,
    allowance: 0,
    charge: 0,
    price: 0,
    input: 0,
    output: 0,
    reasoning: 0,
    cacheRead: 0,
    cacheWrite: 0,
    uncertain: 0,
  };
}

function addLog(target: UsageSummary, r: Log) {
  target.calls += 1;
  target.tokens += r.tokens || 0;
  target.allowance += r.allowance || 0;
  target.charge += r.charge || 0;
  target.price += r.price || 0;
  target.input += r.input || 0;
  target.output += r.output || 0;
  target.reasoning += r.reasoning || 0;
  target.cacheRead += r.cacheRead || 0;
  target.cacheWrite += r.cacheWrite || 0;
  if (r.state === "unknown") target.uncertain += 1;
}

// Preview mode derives the same shape from the bundled sample ledger so the
// page stays usable before signing in. Real sessions always use /api/usage.
export async function fetchUsage(
  demo: Dashboard | undefined,
  range: number,
  offset: number,
  team: number,
): Promise<UsageData> {
  if (!demo) return api("usage", { team, range, offset });

  const n = clock(),
    day = 86400,
    from = Math.floor((n + offset) / day) * day - offset - (range - 1) * day,
    to = n,
    bucket = range === 1 ? 3600 : day,
    isOwner = demo.user.id === demo.team?.owner,
    rows = demo.requests.filter((r) => r.at >= from && r.at <= to);
  const summary = emptySummary(),
    series = new Map<number, UsagePoint>(),
    models = new Map<string, UsageModel>(),
    members = new Map<number, UsageMember>();
  for (const m of demo.members)
    members.set(m.id, {
      id: m.id,
      name: m.name,
      weight: m.weight,
      ...emptySummary(),
    });
  for (const r of rows) {
    addLog(summary, r);
    const at = Math.floor((r.at + offset) / bucket) * bucket - offset;
    let point = series.get(at);
    if (!point) {
      point = { at, ...emptySummary() };
      series.set(at, point);
    }
    addLog(point, r);
    let model = models.get(r.model);
    if (!model) {
      model = { model: r.model, ...emptySummary() };
      models.set(r.model, model);
    }
    addLog(model, r);
    let member = members.get(r.uid);
    if (!member) {
      member = { id: r.uid, name: r.name, weight: 1, ...emptySummary() };
      members.set(r.uid, member);
    }
    addLog(member, r);
  }
  return {
    from,
    to,
    bucket,
    range,
    owner: isOwner,
    series: [...series.values()].sort((a, b) => a.at - b.at),
    models: [...models.values()].sort(
      (a, b) => b.calls - a.calls || a.model.localeCompare(b.model),
    ),
    members: [...members.values()],
    summary,
    requests: rows
      .filter((r) => isOwner || r.uid === demo.user.id)
      .sort((a, b) => b.id - a.id)
      .slice(0, 10),
  };
}
