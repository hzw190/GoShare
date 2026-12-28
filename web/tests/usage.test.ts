// @vitest-environment happy-dom
import { mount, flushPromises } from "@vue/test-utils";
import { expect, test, vi, afterEach } from "vitest";
import App from "../App.vue";
import Usage from "../Usage.vue";
import UsageChart from "../UsageChart.vue";
import { emptySummary } from "../usage";
import { clock, sample } from "../data";

afterEach(() => {
  vi.unstubAllGlobals();
  history.replaceState(null, "", "/");
});

async function openUsage() {
  vi.stubGlobal("fetch", async () => ({
    ok: true,
    json: async () => ({ user: null }),
  }));
  const app = mount(App, { attachTo: document.body });
  await flushPromises();
  const nav = app.findAll("nav button").find((b) => b.text() === "用量");
  expect(nav).toBeDefined();
  await nav!.trigger("click");
  await vi.waitFor(() => expect(app.findAll(".usage-slot").length).toBe(14));
  return app;
}

test("用量页展示拼车用量卡、图表、模型、成员与请求日志", async () => {
  const app = await openUsage();
  try {
    expect(app.text()).toContain("Go");
    expect(app.text()).toContain("车队预算");
    expect(app.text()).toContain("US$50.00");
    expect(app.text()).toContain("本月消耗额度 US$31.20 · 剩余 US$18.80");
    expect(app.text()).toContain("我的份额");
    expect(app.text()).toContain("50%");
    expect(app.text()).toContain("消耗额度");
    expect(app.text()).toContain("1,325");
    expect(app.text()).toContain("每日消耗额度");
    expect(app.findAll(".usage-slot")).toHaveLength(14);
    expect(app.findAll(".usage-model-table tbody tr")).toHaveLength(3);
    expect(app.findAll(".usage-member-table tbody tr")).toHaveLength(3);
    expect(app.findAll(".usage-request-table tbody tr")).toHaveLength(10);
    expect(app.text()).toContain("林简");
    expect(app.text()).toContain("Mika");
    expect(app.text()).toContain("陈宇");
    expect(app.text()).toContain("50%");
    expect(app.text()).toContain("30%");
    expect(app.text()).toContain("20%");

    // 悬停图表柱子显示消耗额度、请求和 Tokens。
    await app.findAll(".usage-slot")[7].trigger("pointerenter");
    const tip = document.querySelector("[role=tooltip]")?.textContent ?? "";
    expect(tip).toMatch(/\d{4}年\d{1,2}月\d{1,2}日/);
    expect(tip).toContain("US$");
    expect(tip).toContain("个请求");
    expect(tip).not.toContain("Tokens");

    // 模型表支持按消耗额度排序。
    const allowanceSort = app
      .findAll(".usage-model-table th button")
      .find((b) => b.text().startsWith("消耗额度"))!;
    await allowanceSort.trigger("click");
    await allowanceSort.trigger("click");
    expect(app.findAll(".usage-model-table tbody tr")[0].text()).toContain(
      "GLM-5.3",
    );

    // 点击请求行进入日志详情抽屉。
    await app.findAll(".usage-request-table tbody tr")[1].trigger("click");
    await flushPromises();
    expect(location.search).toMatch(/page=requests&log=\d+/);
    expect(app.find(".drawer").text()).toContain("请求 ID");

    // 返回用量页，从成员行进入该成员的请求日志。
    const usageNav = app.findAll("nav button").find((b) => b.text() === "用量")!;
    await usageNav.trigger("click");
    await vi.waitFor(() => expect(app.findAll(".usage-member-table tbody tr").length).toBe(3));
    const memberRow = app
      .findAll(".usage-member-table tbody tr")
      .find((r) => r.text().includes("Mika"))!;
    await memberRow.get("button").trigger("click");
    await flushPromises();
    expect(app.find(".log-page").text()).toContain("请求");
    const rows = app.findAll(".request-table tbody tr");
    expect(rows.length).toBeGreaterThan(0);
    expect(rows.every((r) => r.text().includes("Mika"))).toBe(true);
  } finally {
    app.unmount();
  }
});

test("时间范围切换为今天时按小时展示，Tokens 视图可切换", async () => {
  const app = await openUsage();
  try {
    await app.get('[aria-label="时间范围 · 近 14 天"]').trigger("click");
    const today = [...document.querySelectorAll<HTMLElement>("[role=option]")].find(
      (i) => i.textContent?.trim() === "今天",
    )!;
    today.click();
    await vi.waitFor(() => expect(app.findAll(".usage-slot")).toHaveLength(24));
    expect(app.text()).toContain("每小时消耗额度");
    expect(app.findAll(".usage-xaxis span").map((s) => s.text())).toEqual([
      "00:00",
      "04:00",
      "08:00",
      "12:00",
      "16:00",
      "20:00",
      "23:00",
    ]);
    await app
      .findAll(".usage-seg button")
      .find((b) => b.text() === "Tokens")!
      .trigger("click");
    await flushPromises();
    expect(app.get(".usage-seg").text()).toContain("Tokens");
    expect(app.findAll(".usage-slot").length).toBe(24);
  } finally {
    app.unmount();
  }
});

test("无用量时显示空状态", async () => {
  const app = mount(UsageChart, {
    props: {
      points: [{ at: 0, ...emptySummary() }],
      metric: "allowance",
      bucket: 86400,
    },
  });
  expect(app.text()).toContain("此时间段内没有用量");
  expect(app.find(".usage-slot").exists()).toBe(false);
  app.unmount();
});

test("官方额度达到上限时显示暂停提示", async () => {
  const data = sample();
  data.team!.meters.monthly = {
    status: "rate-limited",
    percent: 100,
    resetsAt: new Date((clock() + 3600) * 1000).toISOString(),
  };
  const app = mount(Usage, { props: { data, preview: true } });
  try {
    await vi.waitFor(() =>
      expect(app.text()).toContain("已达到每月上限。Go 将于"),
    );
    expect(app.text()).toContain("后恢复。");
    expect(app.find(".usage-alert").text()).not.toContain("后重置");
  } finally {
    app.unmount();
  }
});
