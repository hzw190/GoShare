import { expect, test } from "vitest";
import { quotaDefaultRows, type QuotaRow } from "../quota";

const row = (
  id: string,
  name: string,
  featured: boolean,
  requests: number,
): QuotaRow => ({
  id,
  name,
  fresh: false,
  regions: false,
  featured,
  limits: { go: { monthly: 100, requests } },
});

test("收入额度表未展开时仍展示全部 DeepSeek 模型并排在前面", () => {
  const rows = [
    row("deepseek-v4-pro", "DeepSeek V4 Pro", false, 1040),
    row("deepseek-v4.1-flash-fast", "DeepSeek V4.1 Flash 1214 Fast", false, 4300),
    row("deepseek-v4.1-flash", "DeepSeek V4.1 Flash 1214", true, 43300),
    row("step-5", "Step 5", true, 426),
    row("kimi-k3", "Kimi K3", true, 98),
  ];
  const isDeepSeek = (r: QuotaRow) =>
    /deepseek/i.test(r.name) || /deepseek/i.test(r.id);
  const shown = quotaDefaultRows(rows, isDeepSeek);
  expect(shown.map((r) => r.id)).toEqual([
    "deepseek-v4-pro",
    "deepseek-v4.1-flash-fast",
    "deepseek-v4.1-flash",
    "step-5",
    "kimi-k3",
  ]);
});

test("目录没有 featured 标记时回退前 9 个模型", () => {
  const rows = [
    row("a", "A", false, 1),
    row("b", "B", false, 2),
  ];
  expect(quotaDefaultRows(rows, () => false).map((r) => r.id)).toEqual([
    "a",
    "b",
  ]);
});
