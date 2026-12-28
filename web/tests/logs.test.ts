// @vitest-environment happy-dom
import { mount, flushPromises } from "@vue/test-utils";
import { expect, test, vi, afterEach } from "vitest";
import App from "../App.vue";
import { sample } from "../data";
import { fetchPage, csvPart } from "../logs";

afterEach(() => {
  vi.unstubAllGlobals();
  history.replaceState(null, "", "/");
});
async function preview() {
  vi.stubGlobal("fetch", async () => ({
    ok: true,
    json: async () => ({ user: null }),
  }));
  const app = mount(App, { attachTo: document.body });
  await flushPromises();
  return app;
}
test("请求柱、摘要和日志详情可以导航、刷新、切换和关闭", async () => {
  let app = await preview();
  try {
    expect(app.findAll(".spark button")).toHaveLength(40);
    expect(app.findAll(".reqrow")).toHaveLength(4);
    await app.get(".plot").trigger("focus");
    expect(document.querySelector("[role=tooltip]")?.textContent).toContain(
      "当天",
    );
    expect(app.get(".date-focus").text()).toContain("月");
    await app.get(".plot").trigger("blur");
    const bars = app.findAll(".spark button");
    await bars[5].trigger("pointerenter");
    expect(document.querySelector("[role=tooltip]")?.textContent).toContain(
      "输入",
    );
    await bars[5].trigger("click");
    await flushPromises();
    expect(app.get(".drawer").text()).toContain("首个 Token 耗时");
    expect(location.search).toMatch(/page=requests&log=\d+/);
    const before = location.search;
    await app.get('[aria-label="下一条请求"]').trigger("click");
    expect(location.search).not.toBe(before);
    const selected = app.get(".id-text").text();
    app.unmount();
    app = await preview();
    expect(app.get(".id-text").text()).toBe(selected);
    await app.get(".drawer").trigger("keydown", { key: "Escape" });
    expect(app.find(".drawer").exists()).toBe(false);
    expect(location.search).toBe("?page=requests");
    await app.get(".request-table tbody tr").trigger("click");
    expect(app.get(".drawer").text()).toContain("429");
    await app.get(".drawer-shade").trigger("click");
    await app
      .findAll("nav button")
      .find((b) => b.text() === "首页")!
      .trigger("click");
    await app.get(".reqrow").trigger("click");
    expect(app.get(".drawer").text()).toContain("429");
  } finally {
    app.unmount();
  }
});
test("结果、HTTP 状态、时间选择、审计和错误图表按真实交互更新", async () => {
  const app = await preview();
  const click = async (s: string) => {
    const btn = app.findAll("button").find((b) => b.text() === s);
    expect(btn, s).toBeDefined();
    await btn!.trigger("click");
    await flushPromises();
  };
  try {
    await click("请求");
    await click("视图");
    expect(app.text()).toContain("400 请求错误");
    expect(app.text()).toContain("402 需要付款");
    expect(app.text()).toContain("500 服务器错误");
    expect(app.text()).toContain("502 网关错误");
    expect(app.text()).not.toContain("计量待核对");
    expect(app.text()).toContain("模型");
    await click("429 请求限流");
    const rows = app.findAll(".request-table tbody tr");
    expect(rows.length).toBeGreaterThan(0);
    expect(rows.every((r) => r.text().includes("429"))).toBe(true);
    await app
      .findAll("button")
      .find((b) => b.text().startsWith("视图"))!
      .trigger("click");
    await flushPromises();
    await click("DeepSeek V4.1 Flash");
    const modelRows = app.findAll(".request-table tbody tr");
    expect(modelRows.length).toBeGreaterThan(0);
    expect(
      modelRows.every((r) => r.text().includes("DeepSeek V4.1 Flash")),
    ).toBe(true);
    await click("近 7 天");
    const items = [...document.querySelectorAll<HTMLElement>("[role=option]")];
    expect(items.length).toBe(4);
    expect(items.map((i) => i.textContent?.trim())).toEqual([
      "近 1 小时",
      "近 24 小时",
      "近 7 天",
      "近 30 天",
    ]);
    items.find((i) => i.textContent?.includes("30"))!.click();
    await flushPromises();
    expect(app.findAll(".request-table tbody tr").length).toBeGreaterThan(
      modelRows.length,
    );
    await click("错误");
    expect(app.findAll(".column").length).toBe(30);
    await app.findAll(".column")[24].trigger("pointerenter");
    expect(document.querySelector("[role=tooltip]")?.textContent).toContain(
      "成功率",
    );
    expect(app.get(".outcome-table").text()).toContain("已取消");
    await click("审计");
    await app.get(".searchbox input").setValue("额度分配");
    await vi.waitFor(() =>
      expect(app.findAll(".audit-table tbody tr")).toHaveLength(1),
    );
    expect(app.get(".audit-table tbody").text()).toContain("已更新");
  } finally {
    app.unmount();
  }
});
test("分页无重叠，导出时处理逗号、引号与表格公式", async () => {
  const demo = sample();
  const f = {
    team: 1,
    action: "requests",
    person: 0,
    outcome: "",
    name: "",
    from: 0,
    offset: 0,
    protocol: "",
    model: "",
    code: 0,
  };
  const one = await fetchPage(demo, f),
    two = await fetchPage(demo, f, one.rows?.at(-1)?.id);
  expect(one.more).toBeTruthy();
  expect(new Set([...one.rows!, ...two.rows!].map((r) => r.id)).size).toBe(500);
  const str = csvPart([
    { ...demo.requests[0], name: "=1+1", model: 'example,"model"' },
  ]);
  expect(str).toContain("'=1+1");
  expect(str).toContain('example,""model""');
});
