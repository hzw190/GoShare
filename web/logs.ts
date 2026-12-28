import {
  type Audit,
  type Log,
  type Dashboard,
  type Bucket,
  api,
  status,
  midnight,
} from "./data";

export const outcomes = [
  { value: "success", label: "成功" },
  { value: "failed", label: "失败" },
  { value: "rejected", label: "已拒绝" },
  { value: "cancelled", label: "已取消" },
] as const;
export const names: Record<number, string> = {
  0: "未知错误",
  400: "请求错误",
  402: "需要付款",
  401: "未授权",
  403: "禁止访问",
  404: "资源不存在",
  408: "请求超时",
  413: "请求体过大",
  422: "无法处理请求",
  429: "请求限流",
  499: "已取消",
  500: "服务器错误",
  502: "网关错误",
  503: "服务不可用",
  504: "网关超时",
};
export const brief: Record<number, string> = {
  400: "请求错误",
  402: "需要付款",
  401: "未授权",
  403: "禁止访问",
  404: "未找到",
  429: "请求限流",
  500: "服务器错误",
  502: "网关错误",
  503: "不可用",
  504: "网关超时",
};

export const operations: Record<string, string> = {
  create: "已创建",
  update: "已更新",
  remove: "已移除",
};
export function formatAudit(e: Audit) {
  const operation =
    e.operation ||
    (/撤销|离队|拒绝|断开/.test(e.action)
      ? "remove"
      : /创建|生成|申请|同意/.test(e.action)
        ? "create"
        : "update");
  return {
    ...e,
    operation,
    resource: e.resource || "车队",
    kind: e.kind || "配置",
    changes: e.changes || e.action,
  };
}
export type Filters = {
  team: number;
  action: string;
  person: number;
  outcome: string;
  code: number;
  name: string;
  from: number;
  offset: number;
  protocol: string;
  model: string;
};
export type Result = {
  rows?: (Log | Audit)[];
  buckets?: Bucket[];
  more?: boolean;
  models?: string[];
};
export async function fetchPage(
  demo: Dashboard | undefined,
  f: Filters,
  before = 0,
  id = 0,
): Promise<Result> {
  if (!demo) return api("logs", { ...f, before, id });
  const isAudit = f.action === "audit";
  const source = (isAudit ? demo.audit : demo.requests) as (Audit | Log)[];
  const ordered = [...source].sort((a, b) => b.at - a.at || b.id - a.id);
  const cursor = before ? ordered.find((r) => r.id === before) : undefined;
  const rows = ordered.filter((r) => {
    if (
      (id && id !== r.id) ||
      (before &&
        (!cursor ||
          !(r.at < cursor.at || (r.at === cursor.at && r.id < cursor.id)))) ||
      r.at < f.from ||
      (f.person && f.person !== r.uid) ||
      (!isAudit && f.model && ("model" in r ? r.model : "") !== f.model)
    )
      return false;
    const audit = "action" in r;
    if (f.code && (audit || r.code !== f.code)) return false;
    if (f.protocol && (audit || r.endpoint !== f.protocol)) return false;
    if (
      f.outcome &&
      (audit ? r.operation !== f.outcome : status(r.code) !== f.outcome)
    )
      return false;
    const title = audit
      ? [r.name, r.resource, r.kind, r.changes, r.action]
      : [r.name, r.model, r.code, r.id];
    return title.join(" ").toLowerCase().includes(f.name.toLowerCase());
  });
  if (f.action === "errors") {
    const counts = new Map<string, Bucket>();
    for (const r of rows as Log[]) {
      const at = midnight(r.at),
        key = at + "/" + r.code;
      const bucket = counts.get(key) ?? { at, code: r.code, calls: 0 };
      bucket.calls++;
      counts.set(key, bucket);
    }
    return { buckets: [...counts.values()] };
  }
  if (f.action === "requests") {
    const isOwner = demo.user.id === demo.team?.owner;
    const scope = isOwner
      ? demo.requests
      : demo.requests.filter((r) => r.uid === demo.user.id);
    return {
      rows: rows.slice(0, 250),
      more: rows.length > 250,
      models: [...new Set(scope.map((r) => r.model))],
    };
  }
  return { rows: rows.slice(0, 250), more: rows.length > 250 };
}
function cell(value: unknown) {
  const s = String(value ?? "");
  return (
    '"' +
    (/^[\s\u0000-\u001f]*[=+@-]/.test(s) ? "'" : "") +
    s.replaceAll('"', '""') +
    '"'
  );
}
export function csvPart(items: (Audit | Log)[], title?: string[]) {
  const lines = items.map((r) => {
    const date = new Date(r.at * 1000).toLocaleString("zh-CN", {
      hour12: false,
    });
    if ("action" in r) {
      const a = formatAudit(r);
      return [
        date,
        operations[a.operation],
        a.resource,
        a.kind,
        a.changes,
        a.name,
      ];
    }
    return [
      r.id,
      date,
      r.code,
      r.model,
      r.name,
      r.ttft,
      r.ms,
      r.tokens,
      r.input,
      r.output,
      r.reasoning,
      r.cacheRead,
      r.cacheWrite,
      r.state === "ok" ? r.price / 1e9 : "",
      r.state === "ok" ? r.allowance / 1e9 : "",
      r.endpoint,
    ];
  });
  if (title) lines.unshift(title);
  return lines.map((row) => row.map(cell).join(",")).join("\r\n") + "\r\n";
}
export async function downloadLogs(
  demo: Dashboard | undefined,
  f: Filters,
  signal: AbortSignal,
) {
  const audit = f.action === "audit";
  const chunks = ["\ufeff"];
  let before = 0;
  do {
    const { rows = [], more } = await fetchPage(demo, f, before);
    if (signal.aborted) return;
    chunks.push(
      csvPart(
        rows,
        before
          ? undefined
          : audit
            ? ["时间", "操作", "资源", "类型", "变更", "修改人"]
            : [
                "请求 ID",
                "时间",
                "HTTP 状态",
                "模型",
                "用户",
                "首个 Token 耗时（毫秒）",
                "耗时（毫秒）",
                "Tokens",
                "输入",
                "输出",
                "推理",
                "缓存读取",
                "缓存写入",
                "模型计价金额",
                "消耗额度",
                "端点",
              ],
      ),
    );
    before = more ? rows.at(-1)!.id : 0;
  } while (before);
  const url = URL.createObjectURL(
    new Blob(chunks, { type: "text/csv;charset=utf-8" }),
  );
  const a = document.createElement("a");
  a.href = url;
  a.download =
    (audit ? "审计" : "请求") +
    "日志-" +
    new Date().toISOString().slice(0, 10) +
    ".csv";
  a.click();
  window.setTimeout(() => URL.revokeObjectURL(url), 1000);
}
