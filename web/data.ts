// Public mount path for the console. Defaults to "/" locally and can be
// built with GOSHARE_BASE=/goshare/ for a reverse-proxy subpath.
import { isEnglish } from "./i18n";
export const basePath = (import.meta.env.BASE_URL || "/").replace(/\/?$/, "/");
export const appBase = basePath.replace(/\/$/, "");

export type Person = { id: number; name: string };
export type Team = Person & { owner: number };
export const planNames: Record<string, string> = {
  go: "OpenCode Go",
  "go-plus": "OpenCode Go Plus",
  "go-teams": "OpenCode Go Teams",
};
export const planLabel = (plan?: string) =>
  planNames[plan || ""] || "OpenCode Go / Go Plus";
export type Notice = {
  id: number;
  kind: string;
  title: string;
  body: string;
  at: number;
};
export type Meter = { status: string; percent: number; resetsAt: string };
export type Member = Person & {
  weight: number;
  used: number;
  week: number;
  rolling: number;
  calls: number;
  tokens: number;
};
export type Log = Person & {
  uid: number;
  code: number;
  model: string;
  at: number;
  tokens: number;
  ms: number;
  allowance: number;
  state: string;
  source: string;
  price: number;
  charge: number;
  endpoint?: string;
  stream?: number | null;
  ttft?: number | null;
  stop?: string;
  input?: number;
  output?: number;
  reasoning?: number;
  cacheRead?: number;
  cacheWrite?: number;
};
export type Audit = Person & {
  uid: number;
  action: string;
  at: number;
  operation?: string;
  resource?: string;
  kind?: string;
  changes?: string;
};
export type Count = { at: number; calls: number };
export type Bucket = Count & { code: number };
export type Rule = { uid: number; models: string[]; updated_at?: number };
export type UsageSummary = {
  calls: number;
  tokens: number;
  allowance: number;
  charge: number;
  price: number;
  input: number;
  output: number;
  reasoning: number;
  cacheRead: number;
  cacheWrite: number;
  uncertain: number;
};
export type UsagePoint = UsageSummary & { at: number };
export type UsageModel = UsageSummary & { model: string };
export type UsageMember = UsageSummary & Person & { weight: number };
export type UsageData = {
  from: number;
  to: number;
  bucket: number;
  range: number;
  owner: boolean;
  series: UsagePoint[];
  models: UsageModel[];
  members: UsageMember[];
  summary: UsageSummary;
  requests: Log[];
};

export type Dashboard = {
  user: Person & { email: string };
  teams: Team[];
  team?: Team & {
    mode: string;
    budget: number;
    plan: string;
    meters: Record<string, Meter>;
    start: number;
    bound: number;
    synced: number;
  };
  members: Member[];
  notices?: Notice[];
  models: { model: string; calls: number; used: number; tokens: number }[];
  summary: {
    calls: number;
    tokens: number;
    used: number;
    charge: number;
    uncertain: number;
  };
  history: { at: number; monthly: number }[];
  requests: Log[];
  audit: Audit[];
  dailyCalls: Count[];
  auditDays: Count[];
  keys: {
    id: number;
    label: string;
    prefix: string;
    at: number;
    copyable?: number;
    disabled: number;
  }[];
  applications?: (Person & { at: number })[];
  expires?: number;
  invite?: string;
  pending: { name: string; at: number }[];
  rules?: Rule[];
  availableModels?: string[];
  memberDaily?: { uid: number; at: number; allowance: number }[];
};
export const memberColors = [
  "#198b43",
  "#3b5cf6",
  "#cb9f34",
  "#8b5cf6",
  "#0e9aa7",
  "#d9467a",
  "#ea580c",
  "#64748b",
];
export const memberColor = (i: number) =>
  memberColors[
    ((i % memberColors.length) + memberColors.length) % memberColors.length
  ];
export const clock = () => Math.floor(Date.now() / 1000);
export const amount = (n: number) =>
  (n / 1e9).toLocaleString("en-US", { maximumFractionDigits: 9 });
export const money = (n: number) =>
  "US$" +
  (n / 1e9).toLocaleString("en-US", {
    minimumFractionDigits: 2,
    maximumFractionDigits: 2,
  });
export const moneyFine = (n: number) =>
  n > 0 && n < 1e5
    ? "<US$0.0001"
    : "US$" +
      (n / 1e9).toLocaleString("en-US", {
        minimumFractionDigits: 2,
        maximumFractionDigits: 4,
      });
export const num = (n: number) => n.toLocaleString("en-US");
export const compact = (n: number) => {
  if (isEnglish()) {
    if (n >= 1e9) return (n / 1e9).toFixed(2) + "B";
    if (n >= 1e6) return (n / 1e6).toFixed(1) + "M";
    if (n >= 1e4) return (n / 1e3).toFixed(1) + "K";
    return num(n);
  }
  return n > 1e8
    ? (n / 1e8).toFixed(2) + " 亿"
    : n >= 10000
      ? (n / 10000).toFixed(1) + " 万"
      : num(n);
};
export const day = (n: number) =>
  new Date(n * 1000).toLocaleDateString(isEnglish() ? "en-US" : "zh-CN", {
    month: "short",
    day: "numeric",
  });
export const dateTime = (n: number) =>
  day(n) + " " + new Date(n * 1000).toTimeString().slice(0, 5);
export const epoch = (iso: string) => Date.parse(iso) / 1000;
export function duration(sec: number) {
  const mins = Math.ceil((sec - clock()) / 60);
  if (mins <= 0) return "";
  const parts = [
    Math.floor(mins / 1440),
    Math.floor(mins / 60) % 24,
    mins % 60,
  ];
  const units = isEnglish() ? ["d", "h", "m"] : ["天", "小时", "分钟"];
  return parts
    .map((v, i) => (v ? v + units[i] + (isEnglish() ? " " : "") : ""))
    .filter(Boolean)
    .slice(0, 2)
    .join("")
    .trim();
}
export function countdown(sec: number) {
  const d = duration(sec);
  if (isEnglish()) return d ? d + " left" : "Pending sync";
  return d ? d + "后重置" : "待同步";
}
export const longDate = (n: number) => {
  const d = new Date(n * 1000);
  if (isEnglish())
    return d.toLocaleDateString("en-US", {
      year: "numeric",
      month: "short",
      day: "numeric",
    });
  return `${d.getFullYear()}年${d.getMonth() + 1}月${d.getDate()}日`;
};
export type MonthlyOutlook = {
  start: number;
  end: number;
  asOf: number;
  total: number;
  forecast?: number;
  runsOut?: number;
  perDay?: number;
  reached: boolean;
};
export function monthlyOutlook(
  start: number,
  end: number,
  history: { at: number; monthly: number }[],
  now = clock(),
): MonthlyOutlook {
  const startMs = start * 1000,
    endMs = end * 1000,
    asOfMs = Math.min(Math.max(now * 1000, startMs), endMs),
    elapsedMs = Math.max(0, asOfMs - startMs),
    spanMs = Math.max(0, endMs - startMs),
    total = history.length ? history[history.length - 1].monthly : 0,
    reached = total >= 100,
    canForecast = history.length > 0 && elapsedMs >= 2 * 86400000,
    forecast = canForecast
      ? reached
        ? total
        : elapsedMs > 0
          ? (total * spanMs) / elapsedMs
          : undefined
      : undefined,
    runsOut =
      forecast !== undefined && forecast > 100 && !reached && total > 0
        ? Math.floor((startMs + (elapsedMs * 100) / total) / 1000)
        : undefined,
    perDay =
      canForecast && !reached && elapsedMs > 0
        ? (total * 86400000) / elapsedMs
        : undefined;
  return {
    start,
    end,
    asOf: Math.floor(asOfMs / 1000),
    total,
    forecast,
    runsOut,
    perDay,
    reached,
  };
}
export const windows = [
  ["rolling", "5 小时窗口"],
  ["weekly", "每周"],
  ["monthly", "每月"],
] as const;
export const modes: Record<string, string> = {
  equal: "平均分配",
  custom: "自定义权重",
  free: "自由使用",
};
export async function api(op: string, data: object = {}) {
  const res = await fetch(basePath + "api/" + op, {
    method: "POST",
    headers: { "Content-Type": "application/json", "X-GoShare": "1" },
    body: JSON.stringify(data),
  });
  const body = await res
    .json()
    .catch(() => ({ error: "服务响应异常，请刷新后重试" }));
  if (!res.ok || body.error) throw Error(body.error || "请求失败");
  return body;
}
export function midnight(at: number, shift = 0) {
  const d = new Date(at * 1000);
  d.setDate(d.getDate() + shift);
  return d.setHours(0, 0, 0, 0) / 1000;
}
export const weekday = (at: number) => {
  const wd = new Date(at * 1000).toLocaleDateString(
    isEnglish() ? "en-US" : "zh-CN",
    { weekday: "short" },
  );
  return day(at) + (isEnglish() ? " " : "") + wd;
};
export const timeOf = (at: number) =>
  new Date(at * 1000).toTimeString().slice(0, 8);
export const seconds = (ms?: number | null) =>
  ms == null ? "—" : (ms / 1000).toFixed(2) + (isEnglish() ? "s" : " 秒");
export const units = (value?: number) => (value == null ? "—" : num(value));
export const modelPrice = (r: Log) =>
  r.state !== "ok" ? "—" : moneyFine(r.price);
export const quotaUsed = (r: Log) =>
  r.state !== "ok" ? "—" : moneyFine(r.allowance);
export const status = (c: number) =>
  c === 499
    ? "cancelled"
    : c >= 500 || !c
      ? "failed"
      : c >= 400
        ? "rejected"
        : "success";
export const protocols: Record<string, string> = {
  "/v1/chat/completions": "OpenAI Chat Completions",
  "/v1/responses": "OpenAI Responses",
  "/v1/messages": "Anthropic Messages",
};
export function sample(): Dashboard {
  const n = clock(),
    D = 86400,
    start = n - 24 * D;
  const ownerId = 412839506721;
  const teamId = 638105927463;
  const memberIds = [ownerId, 529407183650, 740592816384];
  const basic = { id: teamId, name: "GoShare", owner: ownerId };
  const meter = (percent: number, end: number) => ({
    percent,
    resetsAt: new Date(end * 1000).toISOString(),
    status: "ok",
  });
  const members = [
    {
      id: memberIds[0],
      name: "林简",
      weight: 5,
      calls: 1330,
      tokens: 18490326,
      used: 16120000000,
      week: 3888000000,
      rolling: 1140000000,
    },
    {
      id: memberIds[1],
      name: "Mika",
      weight: 3,
      calls: 746,
      tokens: 9842010,
      used: 9350000000,
      week: 2300000000,
      rolling: 740000000,
    },
    {
      id: memberIds[2],
      name: "陈宇",
      weight: 2,
      calls: 404,
      tokens: 5133120,
      used: 5730000000,
      week: 1120000000,
      rolling: 200000000,
    },
  ];
  const models = [
    {
      model: "DeepSeek V4.1 Flash",
      calls: 1612,
      tokens: 22183000,
      used: 17500000000,
    },
    { model: "Kimi K3.1 Pro", calls: 620, tokens: 8362000, used: 8700000000 },
    { model: "GLM-5.3", calls: 248, tokens: 2920456, used: 5000000000 },
  ];
  const audit: Audit[] = [
    [
      1,
      "update",
      "额度分配",
      "车队规则",
      "平均分配 · $40 → 自定义权重 · $50",
      "更新了成员分配和本地预算",
      9300,
    ],
    [
      2,
      "create",
      "Mika",
      "API 密钥",
      "创建了个人密钥",
      "创建了个人密钥",
      2 * D,
    ],
    [1, "create", "陈宇", "成员", "角色 · 成员", "同意陈宇加入", 3 * D],
    [3, "create", "陈宇", "加入申请", "等待审核", "申请加入车队", 3 * D + 400],
    [1, "remove", "邀请链接", "车队", "链接已失效", "撤销了邀请链接", 8 * D],
    [1, "create", "Mika", "成员", "角色 · 成员", "同意 Mika 加入", 9 * D],
    [2, "create", "Mika", "加入申请", "等待审核", "申请加入车队", 9 * D + 760],
    [
      1,
      "create",
      "邀请链接",
      "车队",
      "有效期 · 7 天",
      "生成了邀请链接",
      10 * D,
    ],
    [
      1,
      "update",
      "Go 订阅",
      "订阅",
      "绑定了上游密钥",
      "绑定了 Go 订阅",
      23 * D,
    ],
    [1, "create", "GoShare", "车队", "成员数量不限", "创建了车队", 24 * D],
  ].map(([uid, operation, resource, kind, changes, action, ago], i) => ({
    id: 900000000000 + (10 - i),
    uid: memberIds[+uid - 1],
    name: members[+uid - 1].name,
    operation: String(operation),
    resource: String(resource),
    kind: String(kind),
    changes: String(changes),
    action: String(action),
    at: n - Number(ago),
  }));
  const requests: Log[] = [];
  const dailyCalls: Count[] = [];
  const counts = [
    87, 132, 29, 153, 214, 68, 42, 182, 83, 71, 69, 138, 15, 37, 237, 65, 113,
    195, 86, 60, 131, 79, 32, 57, 95,
  ];
  const total = counts.reduce((a, b) => a + b, 0);
  let booked = 0;
  for (let d = 0; d < counts.length; d++) {
    const calls =
      d === counts.length - 1
        ? 2480 - booked
        : Math.round((counts[d] * 2480) / total);
    const latest = Math.min(n, midnight(n, 1 - d) - 1),
      earliest = Math.max(start, midnight(n, -d));
    dailyCalls.push({ at: earliest, calls });
    for (let j = 0; j < calls; j++) {
      const i = booked++,
        m =
          members[
            (i * 937) % 2480 < 1330 ? 0 : (i * 937) % 2480 < 2076 ? 1 : 2
          ];
      const code =
          i % 143 === 0
            ? 429
            : i % 217 === 13
              ? 499
              : i % 287 === 72
                ? 400
                : i % 431 === 54
                  ? 503
                  : 200,
        ok = code === 200;
      const input = ok ? 1026 + ((i * 931) % 12140) : undefined,
        output = ok ? 1472 + ((i * 27) % 1200) : undefined,
        cacheRead = ok ? (i * 193) % 13500 : undefined;
      const ms = ok ? 2020 + Math.round((Math.sin(i * 51) + 1) * 6530) : 47;
      const model = (i * 1217) % 2480;
      requests.push({
        id: 300000000000 + i,
        uid: m.id,
        name: m.name,
        model: models[model < 1612 ? 0 : model < 2232 ? 1 : 2].model,
        at: latest - Math.floor(((latest - earliest) * (j + 0.05)) / calls),
        code,
        ms,
        tokens: (input ?? 0) + (output ?? 0) + (cacheRead ?? 0),
        input,
        output,
        cacheRead,
        cacheWrite: ok ? 0 : undefined,
        reasoning: ok ? 480 : undefined,
        ttft: ok ? Math.round(ms * 0.23) : null,
        stream: ok ? 1 : null,
        endpoint: Object.keys(protocols)[i % 3],
        stop: ok ? (i % 3 ? "tool_calls" : "stop") : "",
        allowance: ok ? 18390000 + i * 2900 : 0,
        state: ok ? "ok" : code === 499 ? "unknown" : "failed",
        source: ok ? "go" : "",
        price: ok ? 21300000 : 0,
        charge: 0,
      });
    }
  }
  // Keep the preview ledger and the model/member dashboards in sync.
  for (const m of members) {
    const own = requests.filter((r) => r.uid === m.id);
    const charged = own.filter((r) => r.state === "ok");
    const part = Math.floor(m.used / charged.length);
    charged.forEach(
      (r, i) =>
        (r.allowance = part + (i === 0 ? m.used - part * charged.length : 0)),
    );
    m.calls = own.length;
    m.tokens = own.reduce((sum, r) => sum + r.tokens, 0);
    m.rolling = own
      .filter((r) => r.at >= n + 10860 - 5 * 3600)
      .reduce((sum, r) => sum + r.allowance, 0);
    m.week = own
      .filter((r) => r.at >= n - 5 * D + 7200)
      .reduce((sum, r) => sum + r.allowance, 0);
  }
  for (const model of models) {
    const matching = requests.filter((r) => r.model === model.model);
    model.calls = matching.length;
    model.tokens = matching.reduce((sum, r) => sum + r.tokens, 0);
    model.used = matching.reduce((sum, r) => sum + r.allowance, 0);
  }
  const memberDailyMap = new Map<
    string,
    { uid: number; at: number; allowance: number }
  >();
  for (const r of requests) {
    if (!r.allowance || !members.some((m) => m.id === r.uid)) continue;
    const at = midnight(r.at),
      key = r.uid + ":" + at,
      row = memberDailyMap.get(key) ?? { uid: r.uid, at, allowance: 0 };
    row.allowance += r.allowance;
    memberDailyMap.set(key, row);
  }
  return {
    user: { ...members[0], email: "demo@example.test" },
    teams: [basic],
    team: {
      ...basic,
      mode: "custom",
      budget: 50000000000,
      plan: "go",
      bound: 1,
      synced: n,
      start,
      meters: {
        rolling: meter(26, n + 10860),
        weekly: meter(48, n + 2 * D + 7200),
        monthly: meter(68, n + 6 * D),
      },
    },
    members,
    notices: [],
    models,
    summary: {
      calls: 2480,
      tokens: requests.reduce((sum, r) => sum + r.tokens, 0),
      used: 31200000000,
      charge: 0,
      uncertain: requests.filter((r) => r.state === "unknown").length,
    },
    history: [
      0, 2, 6, 7, 7, 7, 11, 17, 20, 21, 25, 25, 28, 30, 30, 34, 35, 38, 43, 46,
      54, 59, 59, 65, 68,
    ].map((monthly, i) => ({ at: start + i * D, monthly })),
    dailyCalls,
    requests,
    audit,
    auditDays: audit.map((a) => ({ at: a.at, calls: 1 })),
    keys: [],
    pending: [],
    applications: [{ id: 851720394618, name: "周岚", at: n - 3600 }],
    expires: n + 5 * D,
    invite: "demo-invite-code",
    rules: [
      {
        uid: memberIds[1],
        models: ["deepseek-v4.1-flash", "glm-5.3"],
        updated_at: n - D,
      },
    ],
    availableModels: models.map((m) => m.model),
    memberDaily: [...memberDailyMap.values()].sort(
      (a, b) => a.at - b.at || a.uid - b.uid,
    ),
  };
}
