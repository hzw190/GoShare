// @vitest-environment happy-dom
import { mount, flushPromises } from "@vue/test-utils";
import { expect, test, vi, afterEach } from "vitest";
import App from "../App.vue";
import ModelIcon from "../ModelIcon.vue";
import { catalog, loadCatalog, providerIcon, setCatalog } from "../models";
import { sample } from "../data";
import { readdirSync } from "node:fs";
import { join, parse } from "node:path";

afterEach(() => {
  vi.unstubAllGlobals();
  history.replaceState(null, "", "/");
  setCatalog([]);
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
async function go(app: ReturnType<typeof mount>, title: string) {
  const button = app
    .findAll("nav button")
    .find((b) => b.text().trim().startsWith(title));
  expect(button, "missing nav " + title).toBeDefined();
  await button!.trigger("click");
  await flushPromises();
}

test("成员页合并额度分配并统一美元格式", async () => {
  const app = await preview();
  try {
    await go(app, "成员");
    expect(app.find(".members-page").exists()).toBe(true);
    expect(app.text()).toContain("成员席位");
    expect(app.text()).toContain("成员数量不限");
    expect(app.text()).toContain("本地月预算");
    expect(app.text()).toContain("US$50.00");
    expect(app.text()).toContain("本期消耗额度");
    expect(app.text()).toContain("US$31.20");
    expect(app.text()).toContain("自定义权重");
    const rows = app.findAll(".member-table tbody tr");
    expect(rows).toHaveLength(3);
    expect(rows[0].text()).toContain("US$16.12");
    expect(rows[0].text()).toMatch(/US\$\d+\.\d{2}.*US\$\d+\.\d{2}.*US\$16\.12/);
    expect(rows[1].text()).toContain("US$9.35");
    expect(rows[2].text()).toContain("US$5.73");
    for (const row of rows)
      expect(row.text()).toMatch(/US\$\d+\.\d{2}/);
    expect(app.find(".policy-card").exists()).toBe(true);
    expect(app.findAll(".policy-weight-cell input")).toHaveLength(3);

    // 本周期成员用量图与视图勾选。
    expect(app.find(".member-chart").exists()).toBe(true);
    expect(app.findAll(".member-chart .legend span")).toHaveLength(3);
    await app.get(".chart-section .view-anchor > button").trigger("click");
    expect(app.findAll(".member-view-option")).toHaveLength(3);
    await app.findAll(".member-view-option input")[1].setValue(false);
    expect(app.findAll(".member-chart .legend span")).toHaveLength(2);
    await app.get(".member-view-head .plain").trigger("click");
    expect(app.findAll(".member-chart .legend span")).toHaveLength(3);
    await app.get(".member-view-head .plain").trigger("click");
    expect(app.findAll(".member-chart .legend span")).toHaveLength(0);
    expect(app.get(".member-chart .nohistory").text()).toContain(
      "请选择至少一位成员",
    );
    await app.get(".member-view-head .plain").trigger("click");
    expect(app.findAll(".member-chart .legend span")).toHaveLength(3);
    await app.get(".chart-section .view-anchor > button").trigger("click");
    await app.get(".member-chart .plot").trigger("focus");
    const tip = document.querySelector("[role=tooltip]")?.textContent ?? "";
    expect(tip).toContain("合计");
    expect(tip).toContain("林简");
    await app.get(".member-chart .plot").trigger("blur");

    // 切换分配方式会即时更新成员占比。
    const equal = app
      .findAll(".policy-seg button")
      .find((b) => b.text() === "平均分配")!;
    await equal.trigger("click");
    expect(app.findAll(".member-table tbody tr")[0].text()).toContain("33.3%");
    const free = app
      .findAll(".policy-seg button")
      .find((b) => b.text() === "自由使用")!;
    await free.trigger("click");
    expect(app.findAll(".member-table tbody tr")[0].text()).toContain("不限");
    expect(app.text()).toContain("未设个人上限");
    await app
      .findAll(".policy-seg button")
      .find((b) => b.text() === "自定义权重")!
      .trigger("click");

    // 权重输入会按比例更新。
    const weight = app.findAll(".policy-weight-cell input")[0];
    await weight.setValue(10);
    expect(app.findAll(".member-table tbody tr")[0].text()).toContain("66.7%");

    // 预览模式下保存会提示注册。
    await app.get(".policy-card").trigger("submit");
    await flushPromises();
    expect(app.text()).toContain("注册 GoShare");
  } finally {
    app.unmount();
  }
});

test("邀请页展示链接状态、入队申请和成员", async () => {
  const app = await preview();
  try {
    await go(app, "邀请");
    expect(app.find(".invite-page").exists()).toBe(true);
    expect(app.text()).toContain("当前成员");
    expect(app.text()).toContain("3 位成员");
    expect(app.text()).toContain("邀请状态");
    expect(app.text()).toContain("有效");
    expect(app.text()).toContain("当前邀请有效至");
    expect(app.find(".invite-link-display").text()).toContain(
      "#join=demo-invite-code",
    );
    expect(app.text()).toContain("待审核申请");
    expect(app.text()).toContain("周岚");
    expect(app.findAll(".application-row")).toHaveLength(1);
    expect(app.findAll(".seat-member")).toHaveLength(3);
    expect(app.text()).toContain("车队成员");
    expect(app.text()).toContain("邀请流程");
    await app.get(".invite-page .crew-heading .dark").trigger("click");
    await flushPromises();
    expect(app.text()).toContain("注册 GoShare");
  } finally {
    app.unmount();
  }
});

test("邀请页撤销链接按钮在预览模式提示注册", async () => {
  const app = await preview();
  try {
    await go(app, "邀请");
    const revoke = app
      .findAll("button")
      .find((b) => b.text().includes("撤销链接"));
    expect(revoke).toBeDefined();
    await revoke!.trigger("click");
    await flushPromises();
    expect(app.text()).toContain("注册 GoShare");
  } finally {
    app.unmount();
  }
});

test("规则页按官方模型目录展示并编辑模型范围", async () => {
  const app = await preview();
  try {
    await go(app, "规则");
    expect(app.find(".rules-page").exists()).toBe(true);
    expect(app.text()).toContain("团队默认");
    expect(app.text()).toContain("所有人都可以使用全部模型");
    expect(app.findAll(".rule-row")).toHaveLength(1);
    expect(app.get(".rule-row").text()).toContain("Mika");
    expect(app.get(".rule-row").text()).toContain("deepseek-v4.1-flash");
    expect(app.get(".rule-row").text()).toContain("glm-5.3");
    expect(app.text()).toContain("另有规则的对象");
    expect(app.text()).toContain("全部成员");
    expect(app.get(".rules-side").findAll("button")).toHaveLength(0);

    await app
      .findAll("button")
      .find((b) => b.text() === "添加规则")!
      .trigger("click");
    await flushPromises();
    const modal = document.querySelector<HTMLElement>(".rule-modal")!;
    expect(modal).toBeTruthy();
    expect(modal.textContent).toContain("添加规则");
    expect(modal.textContent).toContain("访问权限");
    expect(modal.textContent).toContain("允许全部模型");
    expect(modal.textContent).toContain("仅允许所选模型");
    const options = [...modal.querySelectorAll<HTMLElement>(".rule-option")];
    expect(options.length).toBeGreaterThanOrEqual(3);
    expect(modal.textContent).toContain("DeepSeek");
    expect(modal.textContent).toContain("Moonshot");

    // 搜索过滤模型。
    const search = modal.querySelector<HTMLInputElement>(".rule-search input")!;
    search.value = "kimi";
    search.dispatchEvent(new Event("input"));
    await flushPromises();
    expect(modal.querySelectorAll(".rule-option")).toHaveLength(1);
    expect(modal.textContent).toContain("Kimi K3.1 Pro");
    const checkbox = modal.querySelector<HTMLInputElement>(
      '.rule-option input[type="checkbox"]',
    )!;
    checkbox.checked = true;
    checkbox.dispatchEvent(new Event("change"));
    await flushPromises();
    expect(modal.textContent).toContain("已选择 1 个模型");
    expect(modal.querySelector(".rule-custom")).toBeNull();

    // 预览模式保存提示注册。
    [...modal.querySelectorAll("button")]
      .find((b) => b.textContent?.trim() === "保存规则")!
      .click();
    await flushPromises();
    expect(app.text()).toContain("注册 GoShare");
  } finally {
    app.unmount();
  }
});

test("规则页可编辑和确认删除已有规则", async () => {
  const app = await preview();
  try {
    await go(app, "规则");
    await app
      .findAll(".rule-row-actions button")
      .find((b) => b.text() === "编辑")!
      .trigger("click");
    await flushPromises();
    const modal = document.querySelector<HTMLElement>(".rule-modal")!;
    expect(modal.textContent).toContain("编辑规则");
    expect(modal.textContent).toContain("已选择 2 个模型");
    expect(modal.textContent).toContain("删除规则");
    [...modal.querySelectorAll("button")]
      .find((b) => b.textContent?.trim() === "删除规则")!
      .click();
    await flushPromises();
    expect(modal.querySelector(".rule-confirm")?.textContent).toContain(
      "确认删除这条规则",
    );
  } finally {
    app.unmount();
  }
});

test("厂商图标路径与静态资源一致", () => {
  const files = readdirSync(join(import.meta.dirname, "../public/provider-icons"));
  for (const file of files) {
    expect(providerIcon(parse(file).name)).toBe("/provider-icons/" + file);
  }
});

test("模型图标按厂商显示品牌图标", () => {
  const cases: [string, string][] = [
    ["deepseek-v4.1-flash", "provider-deepseek"],
    ["claude-sonnet-5-5", "provider-anthropic"],
    ["gemini-4-argon", "provider-google"],
    ["gpt-6.1-sol", "provider-openai"],
    ["qwen3.8-max", "provider-alibaba"],
    ["amazon-nova-pro", "provider-amazon"],
    ["bge-m3", "provider-default"],
    ["kimi-k3", "provider-moonshotai"],
    ["glm-5.3", "provider-zai"],
    ["codestral-embed", "provider-mistral"],
    ["llama-4", "provider-meta"],
    ["grok-4", "provider-xai"],
  ];
  for (const [model, cls] of cases) {
    const icon = mount(ModelIcon, { props: { model } });
    expect(icon.classes()).toContain(cls);
    expect(icon.find("img").attributes("src")).toMatch(/^\/provider-icons\//);
    icon.unmount();
  }
});

test("模型目录通过 models 接口加载并支持目录元数据", async () => {
  setCatalog([]);
  vi.stubGlobal("fetch", async (path: string, init: any) => {
    expect(path).toBe("/api/models");
    expect(JSON.parse(init.body)).toEqual({ team: 77 });
    return {
      ok: true,
      json: async () => ({
        models: [
          {
            id: "deepseek-v4.1-flash",
            name: "DeepSeek V4.1 Flash",
            family: "deepseek",
          },
          { id: "claude-sonnet-5-5", name: "Claude Sonnet 5.5" },
        ],
      }),
    };
  });
  await loadCatalog(77, true);
  expect(catalog.value).toHaveLength(2);
  const icon = mount(ModelIcon, { props: { model: "claude-sonnet-5-5" } });
  expect(icon.classes()).toContain("provider-anthropic");
  icon.unmount();
});

test("我的份额页展示个人份额、消耗和订阅管理", async () => {
  const app = await preview();
  try {
    await go(app, "我的份额");
    expect(app.find(".share-page").exists()).toBe(true);
    expect(app.text()).toContain("50%");
    expect(app.text()).toContain("US$16.12");
    expect(app.text()).toContain("US$8.88");
    expect(app.text()).toContain("1,330");
    expect(app.text()).toContain("我的额度");
    expect(app.text()).toContain("车队官方额度");
    expect(app.text()).toContain("订阅管理");
    expect(app.text()).toContain("分配规则");
    expect(app.findAll(".share-windows .limit-row")).toHaveLength(3);
    await app.get(".share-windows .limit-row").trigger("click");
    await flushPromises();
    expect(document.querySelector(".meter-drawer")?.textContent).toContain(
      "5 小时窗口详情",
    );
    expect(document.querySelector(".meter-drawer")?.textContent).toContain(
      "占该指标的比例",
    );
    expect(document.querySelector(".meter-drawer")?.textContent).toContain("总计");
    (document.querySelector(".meter-close") as HTMLElement).click();
    await flushPromises();
    expect(document.querySelector(".meter-drawer")).toBeNull();
    expect(app.find(".share-page .member-chart").exists()).toBe(true);
    expect(app.find(".share-page .member-chart .legend").exists()).toBe(false);
    await app.get(".share-page .member-chart .plot").trigger("focus");
    const shareTip = document.querySelector("[role=tooltip]")?.textContent ?? "";
    expect(shareTip).toContain("林简");
    expect(shareTip).not.toContain("合计");
    expect(shareTip).toContain("US$");
    await app.get(".share-page .member-chart .plot").trigger("blur");
    await go(app, "首页");
    expect(app.text()).toContain("该车队的 Go 用量何时重置");
  } finally {
    app.unmount();
  }
});

test("订阅页集中管理 Go 订阅并仅车主可操作", async () => {
  const app = await preview();
  try {
    await go(app, "订阅");
    expect(app.find(".subscription-page").exists()).toBe(true);
    expect(app.find(".subscription-page .usage-stats").exists()).toBe(false);
    expect(app.text()).toContain("OpenCode Go");
    expect(app.text()).toContain("官方额度");
    expect(app.text()).toContain("订阅信息");
    expect(app.findAll(".subscription-meters .usage-meter-row")).toHaveLength(3);
    const actions = app.get(".subscription-actions").text();
    expect(actions).toContain("立即同步");
    expect(actions).toContain("断开订阅");
    expect(app.text()).toContain("更换密钥");
    await go(app, "我的份额");
    const card = app
      .findAll(".share-page .member-card")
      .find((c) => c.text().includes("订阅管理"))!;
    expect(card.text()).toContain("管理");
    expect(card.text()).not.toContain("立即同步");
    expect(card.text()).not.toContain("断开订阅");
  } finally {
    app.unmount();
  }
});

test("规则列表删除只弹确认框，不打开规则详情", async () => {
  const app = await preview();
  try {
    await go(app, "规则");
    const del = app
      .get(".rule-row")
      .findAll(".rule-row-actions button")
      .find((b) => b.text() === "删除")!;
    await del.trigger("click");
    await flushPromises();
    expect(document.querySelector(".rule-modal")).toBeNull();
    const dialog = document.querySelector<HTMLElement>(".rule-delete-modal");
    expect(dialog).toBeTruthy();
    expect(dialog!.textContent).toContain("确认删除 Mika 的个人规则");
    expect(dialog!.textContent).toContain("恢复使用团队默认");
    expect(dialog!.textContent).not.toContain("DeepSeek");
    [...dialog!.querySelectorAll("button")]
      .find((b) => b.textContent?.trim() === "取消")!
      .click();
    await flushPromises();
    expect(document.querySelector(".rule-delete-modal")).toBeNull();
    expect(document.querySelector(".rule-modal")).toBeNull();
  } finally {
    app.unmount();
  }
});

test("API 密钥页展示状态并支持禁用、恢复和删除", async () => {
  const data = sample();
  const key = {
    id: 901234567890,
    label: "laptop",
    prefix: "gs_testprefix01",
    at: data.team!.start,
    copyable: 1,
    disabled: 0,
  };
  data.keys = [key];
  const calls: { op: string; body: Record<string, unknown> }[] = [];
  vi.stubGlobal("fetch", async (url: string, init?: RequestInit) => {
    const op = String(url).split("/api/")[1];
    const body = init?.body ? JSON.parse(String(init.body)) : {};
    if (op === "models") return { ok: true, json: async () => ({ models: [] }) };
    if (op === "disableKey" || op === "enableKey") {
      calls.push({ op, body });
      const disabled = op === "disableKey" ? 1 : 0;
      data.keys[0].disabled = disabled;
      return { ok: true, json: async () => ({ ok: true, disabled }) };
    }
    if (op === "state") return { ok: true, json: async () => data };
    return { ok: true, json: async () => ({ ok: true }) };
  });
  const app = mount(App, { attachTo: document.body });
  try {
    await flushPromises();
    const nav = app.findAll("nav button").find((b) => b.text().trim() === "API 密钥");
    expect(nav).toBeDefined();
    await nav!.trigger("click");
    await flushPromises();
    const table = app.get(".keys-table");
    expect(table.text()).toContain("状态");
    expect(table.text()).toContain("正常");
    expect(app.findAll(".keys-table tbody tr")).toHaveLength(1);
    const buttons = () => app.findAll(".key-actions button");
    expect(buttons().map((b) => b.text())).toEqual(["禁用", "删除"]);
    await buttons()[0].trigger("click");
    await flushPromises();
    expect(calls).toEqual([{ op: "disableKey", body: { team: data.team!.id, id: key.id } }]);
    expect(app.get(".keys-table .usage-tag").text()).toBe("禁用");
    expect(buttons().map((b) => b.text())).toEqual(["恢复", "删除"]);
    await buttons()[0].trigger("click");
    await flushPromises();
    expect(calls[1]).toEqual({ op: "enableKey", body: { team: data.team!.id, id: key.id } });
    expect(app.get(".keys-table .usage-tag").text()).toBe("正常");
    expect(buttons().map((b) => b.text())).toEqual(["禁用", "删除"]);
    await buttons()[1].trigger("click");
    await flushPromises();
    expect(app.get(".modal").text()).toContain("删除后，使用此密钥的客户端将无法继续请求，且无法恢复。");
  } finally {
    app.unmount();
    localStorage.removeItem("team");
    vi.unstubAllGlobals();
  }
});
