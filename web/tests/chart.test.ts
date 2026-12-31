// @vitest-environment happy-dom
import { mount, flushPromises } from "@vue/test-utils";
import { nextTick } from "vue";
import { afterEach, expect, test, vi } from "vitest";
import App from "../App.vue";
import Chart from "../Chart.vue";
import { monthlyOutlook, sample } from "../data";

afterEach(() => {
  vi.useRealTimers();
});

test("月度额度预测与官方口径一致", () => {
  const start = Date.UTC(2026, 11, 25, 8, 44) / 1000;
  const end = Date.UTC(2027, 0, 25, 8, 44) / 1000;
  const now = Date.UTC(2026, 11, 31, 0, 49) / 1000;
  const history = [
    { at: start, monthly: 0 },
    { at: now, monthly: 22.46 },
  ];
  const outlook = monthlyOutlook(start, end, history, now);
  expect(outlook.forecast).toBeCloseTo(122.8, 1);
  expect(outlook.perDay).toBeCloseTo(3.96, 2);
  expect(new Date(outlook.runsOut! * 1000).toISOString().slice(0, 10)).toBe(
    "2027-01-19",
  );
});

test("首页图表展示日均、上限交叉日期与重置日预测", async () => {
  const start = Date.UTC(2026, 11, 25, 8, 44) / 1000;
  const end = Date.UTC(2027, 0, 25, 8, 44) / 1000;
  const now = Date.UTC(2026, 11, 31, 0, 49) / 1000;
  vi.useFakeTimers();
  vi.setSystemTime(now * 1000);
  const app = mount(Chart, {
    props: {
      start,
      end,
      history: [
        { at: start, monthly: 0 },
        { at: start + 3 * 86400, monthly: 12 },
        { at: now, monthly: 22.46 },
      ],
      dailyCalls: [],
    },
  });
  try {
    expect(app.get(".activity-model-insight").text()).toBe("日均 4.0%");
    expect(app.findAll(".activity-forecast-dot")).toHaveLength(2);
    expect(app.get(".activity-forecast-label").text()).toBe("123%");
    expect(app.get(".activity-crossing").text()).toBe("1月19日");
    expect(app.findAll(".activity-chart-axis > span").map((s) => s.text())).toEqual([
      "12月25日",
      "1月3日",
      "1月13日",
      "1月25日",
      "1月19日",
    ]);
    expect(app.get(".activity-chart-legend").text()).toBe("用量预测月度上限");
    expect(app.find("title").exists()).toBe(false);
    expect(app.get("svg").attributes("aria-label")).toBe(
      "已使用 Go 月度额度的 22%。预计 2027年1月25日时达到 123%。",
    );
  } finally {
    app.unmount();
  }
});

test("未满两天或已触顶时不显示预测", () => {
  const start = Date.UTC(2026, 11, 25, 8, 44) / 1000;
  const end = Date.UTC(2027, 0, 25, 8, 44) / 1000;
  expect(
    monthlyOutlook(
      start,
      end,
      [
        { at: start, monthly: 0 },
        { at: start + 86400, monthly: 5 },
      ],
      start + 86400,
    ).forecast,
  ).toBeUndefined();
  expect(
    monthlyOutlook(
      start,
      end,
      [
        { at: start, monthly: 0 },
        { at: start + 5 * 86400, monthly: 100 },
      ],
      start + 5 * 86400,
    ).perDay,
  ).toBeUndefined();
});

test("首页标题展示到期日与黄色的预测达到上限提示", async () => {
  const start = Date.UTC(2026, 11, 25, 8, 44) / 1000;
  const end = Date.UTC(2027, 0, 25, 8, 44) / 1000;
  const now = Date.UTC(2026, 11, 31, 0, 49) / 1000;
  vi.useFakeTimers();
  vi.setSystemTime(now * 1000);
  const data = sample();
  data.team!.start = start;
  data.team!.meters.monthly = {
    status: "ok",
    percent: 22.46,
    resetsAt: new Date(end * 1000).toISOString(),
  };
  data.history = [
    { at: start, monthly: 0 },
    { at: now, monthly: 22.46 },
  ];
  vi.stubGlobal("fetch", async () => ({
    ok: true,
    json: async () => data,
  }));
  const app = mount(App, { attachTo: document.body });
  try {
    await flushPromises();
    expect(app.get("h1").text()).toBe("月度额度已用 22%");
    const caption = app.get(".usage-caption");
    expect(caption.text()).toContain("2027年1月25日到期");
    expect(caption.text()).toContain("按当前速度，将于 2027年1月19日达到上限");
    expect(caption.find(".text-warning").exists()).toBe(true);
    expect(app.get(".activity-model-insight").text()).toBe("日均 4.0%");
    expect(app.get(".activity-forecast-label").text()).toBe("123%");
    expect(app.get(".activity-crossing").text()).toBe("1月19日");
  } finally {
    app.unmount();
    vi.unstubAllGlobals();
  }
});

test("黄色预测线也有悬浮框并显示预测值与日均", async () => {
  const start = Date.UTC(2026, 11, 25, 8, 44) / 1000;
  const end = Date.UTC(2027, 0, 25, 8, 44) / 1000;
  const now = Date.UTC(2026, 11, 31, 0, 49) / 1000;
  vi.useFakeTimers();
  vi.setSystemTime(now * 1000);
  const app = mount(Chart, {
    props: {
      start,
      end,
      history: [
        { at: start, monthly: 0 },
        { at: now, monthly: 22.46 },
      ],
      dailyCalls: [],
    },
  });
  try {
    const svg = app.get("svg").element as SVGSVGElement;
    svg.getBoundingClientRect = () =>
      ({
        x: 0,
        y: 0,
        left: 0,
        top: 0,
        right: 960,
        bottom: 245,
        width: 960,
        height: 245,
        toJSON: () => ({}),
      }) as DOMRect;
    svg.dispatchEvent(
      new PointerEvent("pointermove", { clientX: 500, clientY: 120, bubbles: true }),
    );
    await nextTick();
    await flushPromises();
    await nextTick();
    const tooltip = app.get(".activity-tooltip");
    expect(tooltip.text()).toContain("预测");
    expect(tooltip.text()).toContain("日均");
    expect(tooltip.text()).toMatch(/\+[\d.]+%/);
    expect(tooltip.find(".activity-key-forecast").exists()).toBe(true);
    expect(app.find(".activity-hover-marks .activity-forecast-dot").exists()).toBe(true);
  } finally {
    app.unmount();
  }
});
