<script setup lang="ts">
import {
  computed,
  nextTick,
  onBeforeUnmount,
  onMounted,
  ref,
  useId,
  watch,
} from "vue";
import { isEnglish } from "./i18n";
import {
  day,
  weekday,
  midnight,
  num,
  longDate,
  monthlyOutlook,
  type Count,
} from "./data";
const props = defineProps<{
  dailyCalls: Count[];
  start: number;
  end: number;
  history: { at: number; monthly: number }[];
}>();
const rawId = useId();
const uid = rawId.replace(/[^a-zA-Z0-9_-]/g, "");
const root = ref<HTMLElement>(),
  chartEl = ref<HTMLElement>(),
  svgEl = ref<SVGSVGElement>(),
  chartWidth = ref(960);
let resizer: ResizeObserver | undefined;
onMounted(() => {
  const measure = () => {
    const value = chartEl.value?.clientWidth || root.value?.clientWidth || 0;
    if (value > 0) chartWidth.value = Math.floor(value);
    nextTick(() => {
      updateOverlaps();
      if (hover.value) placeTooltip();
    });
  };
  measure();
  if (typeof ResizeObserver !== "undefined") {
    resizer = new ResizeObserver(measure);
    if (chartEl.value) resizer.observe(chartEl.value);
  }
});
onBeforeUnmount(() => resizer?.disconnect());
const tickEls: HTMLElement[] = [],
  crossingEl = ref<HTMLElement | null>(null),
  hiddenTicks = ref<Set<number>>(new Set());
function setTickEl(el: unknown, i: number) {
  if (el instanceof HTMLElement) tickEls[i] = el;
}
function updateOverlaps() {
  const set = new Set<number>(),
    crossingBox = crossingEl.value?.getBoundingClientRect();
  if (crossingBox) {
    tickEls.forEach((el, i) => {
      if (!el) return;
      const box = el.getBoundingClientRect();
      if (box.right + 8 > crossingBox.left && box.left - 8 < crossingBox.right)
        set.add(i);
    });
  }
  hiddenTicks.value = set;
}
const width = computed(() => chartWidth.value),
  right = computed(() => Math.max(36, width.value - 6)),
  outlook = computed(() =>
    monthlyOutlook(props.start, props.end, props.history),
  ),
  forecast = computed(() => outlook.value.forecast),
  total = computed(() => outlook.value.total),
  empty = computed(() => total.value === 0),
  maximum = computed(() => {
    const raw = Math.max(forecast.value ?? 0, total.value, 100, 1) / 3,
      power = 10 ** Math.floor(Math.log10(raw));
    return ([1, 2, 5, 10].find((n) => n * power >= raw) ?? 10) * power * 3;
  });
type ChartPoint = { at: number; monthly: number; baseline?: boolean };
const points = computed<ChartPoint[]>(() => {
  const list: ChartPoint[] = props.history
    .filter((p) => p.at >= props.start && p.at <= props.end)
    .map((p) => ({ ...p }));
  if (!list.length) return [];
  if (list[0].at > props.start || list[0].monthly > 0)
    list.unshift({ at: props.start, monthly: 0, baseline: true });
  const last = list[list.length - 1],
    asOf = outlook.value.asOf;
  if (last.at < asOf) {
    if (
      new Date(last.at * 1000).toDateString() ===
      new Date(asOf * 1000).toDateString()
    )
      last.at = asOf;
    else list.push({ at: asOf, monthly: last.monthly });
  } else if (last.at > asOf) last.at = asOf;
  return list;
});
function xFor(at: number) {
  const span = props.end - props.start;
  if (span <= 0) return 35;
  const ratio = Math.max(0, Math.min(1, (at - props.start) / span));
  return 35 + ratio * (right.value - 35);
}
function yFor(value: number) {
  return 240 - (value / maximum.value) * 230;
}
const list = computed(() => {
  const maximumValue = maximum.value;
  return points.value.map((p) => ({
    ...p,
    x: xFor(p.at),
    y: 240 - (p.monthly / maximumValue) * 230,
  }));
});
const last = computed(() => list.value[list.value.length - 1]),
  trend = computed(() =>
    list.value
      .map((p, i) => `${i ? "L" : "M"}${p.x},${p.y}`)
      .join(" "),
  ),
  areaPath = computed(() => {
    const end = last.value;
    return end ? `${trend.value} L${end.x},240 L35,240 Z` : "";
  }),
  axisTicks = computed(() =>
    [3, 2, 1, 0].map((n) => ({
      y: 240 - (n / 3) * 230,
      label: `${Math.round((maximum.value * n) / 3)}%`,
    })),
  );
const forecastPoint = computed(() => {
  const value = forecast.value;
  if (value === undefined || empty.value) return;
  const y = yFor(value);
  return {
    x: right.value,
    y,
    label: `${Math.round(value)}%`,
    labelY: Math.max(12, y - 14),
  };
});
const crossing = computed(() => {
  const f = forecast.value,
    c = total.value;
  if (f === undefined || c >= 100 || f <= 100 || f <= c) return;
  const at = props.start + ((outlook.value.asOf - props.start) * 100) / c;
  return { at, x: xFor(at), y: yFor(100), label: day(at) };
});
const crossingStyle = computed(() => {
  const c = crossing.value;
  if (!c) return {};
  const style: Record<string, string> = {
    left: `${(c.x / width.value) * 100}%`,
  };
  if (c.at > props.end - 3 * 86400) style.transform = "translateX(-100%)";
  else if (c.at < props.start + 3 * 86400) style.transform = "translateX(0)";
  return style;
});
watch(crossing, async () => {
  await nextTick();
  updateOverlaps();
});
const dateTicks = computed(() => {
  const start = props.start,
    end = props.end;
  return [start, start + 9 * 86400, start + 19 * 86400, end - 1].map((at) =>
    day(Math.min(Math.max(at, start), end - 1)),
  );
});
const perDayText = computed(() => {
  const value = outlook.value.perDay;
  return value ? `${value.toFixed(1)}%` : "";
});
const ariaLabel = computed(() => {
  const pct = `${Math.round(total.value)}%`,
    en = isEnglish();
  if (!props.history.length)
    return en ? "No Go usage history" : "暂无 Go 用量曲线";
  if (forecast.value === undefined)
    return en
      ? `${pct} of the monthly Go allowance used.`
      : `已使用 Go 月度额度的 ${pct}。`;
  const date = longDate(props.end),
    target = `${Math.round(forecast.value)}%`;
  return en
    ? `${pct} of the monthly Go allowance used. Forecast ${target} by ${date}.`
    : `已使用 Go 月度额度的 ${pct}。预计 ${date}时达到 ${target}。`;
});
const currentX = computed(() => xFor(outlook.value.asOf));
type HoverPoint = {
  kind: "usage" | "forecast";
  x: number;
  y: number;
  time: number;
  total: number;
  diff?: number | null;
  calls?: number;
  today?: boolean;
  pace?: number;
};
const hoverPoints = computed<HoverPoint[]>(() => {
  const out: HoverPoint[] = [];
  const usages = list.value.filter((p) => !p.baseline);
  const asOfDay = new Date(outlook.value.asOf * 1000).toDateString();
  usages.forEach((p, j) => {
    const prev = j > 0 ? usages[j - 1] : null;
    const dayStart = midnight(p.at),
      dayEnd = midnight(p.at, 1);
    const calls = props.dailyCalls
      .filter((c) => c.at >= dayStart && c.at < dayEnd)
      .reduce((n, c) => n + c.calls, 0);
    out.push({
      kind: "usage",
      x: p.x,
      y: p.y,
      time: p.at,
      total: p.monthly,
      diff: prev ? p.monthly - prev.monthly : null,
      calls,
      today:
        j === usages.length - 1 &&
        new Date(p.at * 1000).toDateString() === asOfDay &&
        outlook.value.asOf < props.end,
    });
  });
  const value = forecast.value;
  if (value !== undefined && !empty.value) {
    const days = (props.end - props.start) / 86400,
      elapsed = (outlook.value.asOf - props.start) / 86400;
    if (days > elapsed) {
      const pace = (value - total.value) / (days - elapsed);
      for (let d = Math.ceil(elapsed) + 1; d <= Math.floor(days); d++) {
        const pointValue = total.value + pace * (d - elapsed);
        out.push({
          kind: "forecast",
          x: xFor(props.start + d * 86400),
          y: yFor(pointValue),
          time: props.start + (d - 1) * 86400,
          total: pointValue,
          pace,
        });
      }
    }
  }
  return out;
});
const hoverIndex = ref(-1);
const hover = computed(() => hoverPoints.value[hoverIndex.value]);
const hoverLeft = computed(() =>
  hover.value ? `${(hover.value.x / width.value) * 100}%` : "0%",
);
const pct1 = (value: number) => `${Number(value.toFixed(1))}%`;
const signedPct = (value: number) => {
  const v = +value.toFixed(1);
  return `${v >= 0 ? "+" : ""}${Number(v)}%`;
};
const dailyDiff = computed(() =>
  hover.value?.diff == null ? "—" : signedPct(hover.value.diff),
);
const tooltipEl = ref<HTMLElement | null>(null),
  tooltipPos = ref({ left: 0, top: 0 }),
  tooltipReady = ref(false);
function placeTooltip() {
  const tip = tooltipEl.value,
    point = hover.value;
  if (!tip || !point) return;
  const w = tip.offsetWidth,
    height = tip.offsetHeight,
    chartW = width.value,
    bottomTop = 240 - height - 4,
    candidates = [
      { corner: "top-left", left: point.x - 14 - w, top: 0 },
      { corner: "top-right", left: point.x + 14, top: 0 },
      { corner: "bottom-left", left: point.x - 14 - w, top: bottomTop },
      { corner: "bottom-right", left: point.x + 14, top: bottomTop },
    ],
    fitsX = (c: { left: number }) => c.left >= 0 && c.left + w <= chartW,
    line = [
      ...list.value.map((p) => ({ x: p.x, y: p.y })),
      ...(forecastPoint.value
        ? [{ x: forecastPoint.value.x, y: forecastPoint.value.y }]
        : []),
    ],
    range = (left: number, right: number) => {
      const l = Math.max(left, line[0]?.x ?? Infinity),
        r = Math.min(right, line[line.length - 1]?.x ?? -Infinity);
      if (l > r) return { top: Infinity, bottom: -Infinity };
      const at = (t: number) => {
        const idx = line.findIndex((p) => p.x >= t);
        if (idx <= 0) return line[0].y;
        const a = line[idx - 1],
          b = line[idx];
        return a.y + ((t - a.x) / (b.x - a.x || 1)) * (b.y - a.y);
      };
      const ys = [
        at(l),
        at(r),
        ...line.filter((p) => p.x > l && p.x < r).map((p) => p.y),
      ];
      return { top: Math.min(...ys), bottom: Math.max(...ys) };
    },
    fitsY = (c: { corner: string; left: number; top: number }) => {
      const r = range(c.left, c.left + w);
      return c.corner.startsWith("top")
        ? r.top >= c.top + height + 8
        : r.bottom <= c.top - 8;
    },
    best =
      candidates.find((c) => fitsX(c) && fitsY(c)) ??
      candidates.find(fitsX) ??
      candidates[0];
  tooltipPos.value = { left: best.left, top: best.top };
}
watch(hover, async (value) => {
  if (!value) {
    tooltipReady.value = false;
    return;
  }
  await nextTick();
  if (hover.value !== value) return;
  placeTooltip();
  tooltipReady.value = true;
});
function highlight(i: number) {
  if (!hoverPoints.value.length) return;
  hoverIndex.value = Math.max(0, Math.min(i, hoverPoints.value.length - 1));
}
function highlightLastUsage() {
  const indexes = hoverPoints.value
    .map((p, i) => (p.kind === "usage" ? i : -1))
    .filter((i) => i >= 0);
  const index = indexes[indexes.length - 1] ?? hoverPoints.value.length - 1;
  if (index >= 0) highlight(index);
}
function inspect(e: PointerEvent) {
  const box = svgEl.value?.getBoundingClientRect();
  if (!box || !hoverPoints.value.length) return;
  const x = ((e.clientX - box.left) / box.width) * width.value;
  if (x < 30) {
    hoverIndex.value = -1;
    return;
  }
  let d = Infinity,
    nearest = 0;
  hoverPoints.value.forEach((p, i) => {
    if (Math.abs(x - p.x) < d) {
      nearest = i;
      d = Math.abs(x - p.x);
    }
  });
  highlight(nearest);
}
</script>
<template>
  <div class="chart" ref="root">
    <div
      class="activity-chart"
      ref="chartEl"
      dir="ltr"
      :aria-label="isEnglish() ? 'Cumulative usage and forecast this month' : '本月累计用量与预测'"
    >
      <template v-if="list.length">
        <svg
          ref="svgEl"
          class="plot"
          :viewBox="`0 0 ${width} 245`"
          role="img"
          :aria-label="ariaLabel"
          :tabindex="list.length ? 0 : -1"
          @pointermove="inspect"
          @pointerdown="inspect"
          @pointerleave="hoverIndex = -1"
          @focus="highlightLastUsage"
          @blur="hoverIndex = -1"
          @keydown.left.prevent="
            hoverIndex < 0 ? highlightLastUsage() : highlight(hoverIndex - 1)
          "
          @keydown.right.prevent="
            highlight(hoverIndex < 0 ? 0 : hoverIndex + 1)
          "
          @keydown.esc="hoverIndex = -1"
        >
          <defs>
            <linearGradient :id="`${uid}-usage`" x1="0" y1="0" x2="0" y2="1">
              <stop stop-color="var(--chart-success)" stop-opacity=".06" />
              <stop offset="1" stop-color="var(--chart-success)" stop-opacity="0" />
            </linearGradient>
            <pattern
              :id="`${uid}-hatch`"
              width="6"
              height="6"
              patternUnits="userSpaceOnUse"
              patternTransform="rotate(45)"
            >
              <rect x="2" width="4" height="6" fill="var(--chart-warning)" opacity=".06" />
            </pattern>
            <linearGradient :id="`${uid}-fade`" x1="0" y1="0" x2="0" y2="1">
              <stop stop-color="white" />
              <stop offset="1" stop-color="white" stop-opacity="0" />
            </linearGradient>
            <mask :id="`${uid}-forecast-fade`" maskContentUnits="objectBoundingBox">
              <rect width="1" height="1" :fill="`url(#${uid}-fade)`" />
            </mask>
          </defs>
          <g v-for="tick in axisTicks" :key="tick.label">
            <line
              x1="35"
              :x2="width"
              :y1="tick.y"
              :y2="tick.y"
              stroke="var(--chart-border-muted)"
              stroke-width=".5"
            />
            <text x="0" :y="tick.y + 4">{{ tick.label }}</text>
          </g>
          <template v-if="!empty">
            <path :d="areaPath" :fill="`url(#${uid}-usage)`" />
            <path
              v-if="forecastPoint"
              :d="`M${last.x},${last.y} L${forecastPoint.x},${forecastPoint.y} L${forecastPoint.x},240 L${last.x},240 Z`"
              :fill="`url(#${uid}-hatch)`"
              :mask="`url(#${uid}-forecast-fade)`"
            />
          </template>
          <line
            x1="35"
            :x2="width"
            :y1="yFor(100)"
            :y2="yFor(100)"
            class="activity-limit-line"
          />
          <line
            y1="10"
            y2="240"
            class="activity-guide"
            :x1="currentX"
            :x2="currentX"
          />
          <template v-if="!empty">
            <path :d="trend" class="activity-usage-line" />
            <path
              v-if="forecastPoint"
              :d="`M${last.x},${last.y} L${forecastPoint.x},${forecastPoint.y}`"
              class="activity-forecast-line"
            />
            <circle
              r="3.5"
              class="activity-usage-dot"
              :cx="last.x"
              :cy="last.y"
            />
            <template v-if="crossing">
              <line
                y1="10"
                y2="240"
                class="activity-guide"
                :x1="crossing.x"
                :x2="crossing.x"
              />
              <circle
                r="3.5"
                class="activity-forecast-dot"
                :cx="crossing.x"
                :cy="crossing.y"
              />
            </template>
            <template v-if="forecastPoint">
              <circle
                r="3.5"
                class="activity-forecast-dot"
                :cx="forecastPoint.x"
                :cy="forecastPoint.y"
              />
              <text
                text-anchor="end"
                class="activity-forecast-label"
                :x="width"
                :y="forecastPoint.labelY"
              >
                {{ forecastPoint.label }}
              </text>
            </template>
          </template>
          <circle
            v-else
            r="3.5"
            class="activity-empty-dot"
            :cx="currentX"
            cy="240"
          />
          <g v-if="hover" class="activity-hover-marks">
            <line
              class="activity-hover-guide"
              :x1="hover.x"
              :x2="hover.x"
              y1="10"
              y2="240"
            />
            <circle
              r="3.5"
              class="activity-hover-dot"
              :class="
                hover.kind === 'forecast'
                  ? 'activity-forecast-dot'
                  : 'activity-usage-dot'
              "
              :cx="hover.x"
              :cy="hover.y"
            />
          </g>
        </svg>
        <div class="activity-chart-axis">
          <span
            v-for="(tick, i) in dateTicks"
            :key="tick"
            :ref="(el) => setTickEl(el, i)"
            :style="{ visibility: hiddenTicks.has(i) ? 'hidden' : undefined }"
            >{{ tick }}</span
          >
          <span
            v-if="crossing"
            ref="crossingEl"
            class="activity-crossing"
            :style="crossingStyle"
          >
            {{ crossing.label }}
          </span>
          <span
            v-if="hover"
            class="activity-hover-date date-focus"
            :style="{ left: hoverLeft }"
          >
            {{ day(hover.time) }}
          </span>
        </div>
        <div
          v-if="hover"
          ref="tooltipEl"
          class="activity-tooltip"
          role="tooltip"
          :class="{ 'is-open': tooltipReady }"
          :style="{
            transform: `translate(${tooltipPos.left}px, ${tooltipPos.top}px)`,
          }"
          aria-hidden="true"
          dir="ltr"
        >
          <template v-if="hover.kind === 'usage'">
            <div class="activity-tooltip-date">
              {{ weekday(hover.time)
              }}<template v-if="hover.today"
                ><span class="tooltip-sep">·</span>今天</template
              >
            </div>
            <div class="activity-tooltip-row activity-tooltip-total">
              <span><i class="activity-key-usage"></i>已用</span
              ><span>{{ pct1(hover.total) }}</span>
            </div>
            <div class="activity-tooltip-row">
              <span>当天</span><span>{{ dailyDiff }}</span>
            </div>
            <div class="activity-tooltip-row">
              <span>请求</span><span>{{ num(hover.calls ?? 0) }}</span>
            </div>
          </template>
          <template v-else>
            <div class="activity-tooltip-date">
              {{ weekday(hover.time) }}<span class="tooltip-sep">·</span
              >预测
            </div>
            <div class="activity-tooltip-row activity-tooltip-total">
              <span><i class="activity-key-forecast"></i>预测</span
              ><span>{{ pct1(hover.total) }}</span>
            </div>
            <div class="activity-tooltip-row">
              <span>日均</span><span>{{ signedPct(hover.pace ?? 0) }}</span>
            </div>
          </template>
        </div>
      </template>
      <div v-else class="nohistory">绑定 Go / Go Plus 订阅后显示官方额度曲线</div>
    </div>
    <div class="activity-chart-footer">
      <div class="activity-model-insight">
        <span v-if="perDayText">日均 <strong>{{ perDayText }}</strong></span>
      </div>
      <div class="activity-chart-legend">
        <span><i class="activity-key-usage"></i>用量</span>
        <span
          v-if="forecast !== undefined"
          title="截至目前的日均用量，按额度重置时间推算"
        ><i class="activity-key-forecast"></i>预测</span>
        <span><i class="activity-key-limit"></i>月度上限</span>
      </div>
    </div>
  </div>
</template>
