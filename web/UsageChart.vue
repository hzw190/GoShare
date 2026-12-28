<script setup lang="ts">
import { computed, nextTick, onBeforeUnmount, onMounted, ref } from "vue";
import { Clock } from "@lucide/vue";
import {
  type UsagePoint,
  day,
  timeOf,
  money,
  num,
  compact,
} from "./data";

const props = defineProps<{
  points: UsagePoint[];
  metric: "allowance" | "tokens";
  bucket: number;
}>();

const PLOT_HEIGHT = 130;
const BAR_MAX = PLOT_HEIGHT - 8;
const MAX_BAR = 36;
const BAR_GAP = 2;

const values = computed(() =>
  props.points.map((p) => (props.metric === "allowance" ? p.allowance : p.tokens)),
);
const max = computed(() => Math.max(0, ...values.value));
const total = computed(() => values.value.reduce((sum, n) => sum + n, 0));

const plot = ref<HTMLElement>(),
  plotWidth = ref(900);
let observer: ResizeObserver | undefined;
function measure() {
  const width = plot.value?.clientWidth ?? 0;
  if (width > 0) plotWidth.value = width;
}
onMounted(() => {
  measure();
  if (typeof ResizeObserver !== "undefined" && plot.value) {
    observer = new ResizeObserver(measure);
    observer.observe(plot.value);
  }
  window.addEventListener("resize", measure);
});
onBeforeUnmount(() => {
  observer?.disconnect();
  window.removeEventListener("resize", measure);
});

const count = computed(() => Math.max(1, props.points.length));
const barWidth = computed(() => {
  const n = count.value,
    width = Math.max(1, plotWidth.value);
  const spread = (width - BAR_GAP * (n - 1)) / n;
  return Math.min(MAX_BAR, Math.max((width / n) * (2 / 3), spread));
});
const gap = computed(() =>
  count.value <= 1
    ? 0
    : Math.max(0, (plotWidth.value - barWidth.value * count.value) / (count.value - 1)),
);
const pitch = computed(() => barWidth.value + gap.value);
function barLeft(i: number) {
  return i * pitch.value;
}
function barCenter(i: number) {
  return barLeft(i) + barWidth.value / 2;
}

function axisLabel(n: number) {
  if (props.metric === "tokens") return compact(n);
  if (n <= 0) return "US$0";
  const d = n / 1e9;
  if (d >= 100) return "US$" + Math.round(d);
  if (d >= 10) return "US$" + d.toFixed(1);
  if (d >= 1) return "US$" + d.toFixed(2);
  if (d >= 0.01) return "US$" + d.toFixed(4).replace(/0+$/, "").replace(/\.$/, "");
  return "US$" + d.toPrecision(2);
}
function barHeight(i: number) {
  if (!max.value || !values.value[i]) return 0;
  return Math.max(2, (values.value[i] / max.value) * BAR_MAX);
}
const labels = computed(() => {
  const n = props.points.length;
  if (!n) return [];
  const limit = plotWidth.value < 480 ? 4 : 6;
  let picks: number[];
  if (n <= limit + 1) {
    picks = props.points.map((_, i) => i);
  } else {
    const step = Math.ceil(n / limit);
    const indices = props.points.map((_, i) => i).filter((i) => i % step === 0);
    const last = n - 1;
    picks = [...indices.filter((i) => last - i >= step / 2), last];
  }
  picks = [...new Set(picks)];
  return picks.map((i) => ({
    at: props.points[i].at,
    index: i,
    anchor: i === 0 ? "start" : i === n - 1 ? "end" : "middle",
  }));
});

const active = ref(-1),
  tipLeft = ref(0),
  card = ref<HTMLElement>(),
  tip = ref<HTMLElement>();
const hover = computed(() =>
  active.value >= 0 ? props.points[active.value] : undefined,
);
function positionTip() {
  if (!card.value || !tip.value || !plot.value || active.value < 0) return;
  const cardRect = card.value.getBoundingClientRect();
  const plotRect = plot.value.getBoundingClientRect();
  const tipWidth = tip.value.offsetWidth || 164;
  const center = plotRect.left - cardRect.left + barCenter(active.value);
  const gap = 20;
  let left = center + gap;
  if (left + tipWidth > cardRect.width - 24) {
    left = Math.max(0, center - gap - tipWidth);
  }
  tipLeft.value = Math.max(
    6,
    Math.min(cardRect.width - tipWidth - 6, left),
  );
}
function show(_e: Event, i: number) {
  active.value = i;
  nextTick(positionTip);
}
function label(at: number) {
  return props.bucket === 3600 ? timeOf(at).slice(0, 5) : day(at);
}
function tipDate(at: number) {
  const d = new Date(at * 1000);
  const date = `${d.getFullYear()}年${d.getMonth() + 1}月${d.getDate()}日`;
  return props.bucket === 3600 ? date + " " + timeOf(at).slice(0, 5) : date;
}
function tipValue(i: number) {
  return props.metric === "allowance"
    ? money(values.value[i])
    : compact(values.value[i]) + " Tokens";
}
</script>

<template>
  <div class="usage-chart-card" ref="card" @pointerleave="active = -1">
    <div v-if="!total" class="usage-empty">
      <Clock /><span>此时间段内没有用量</span>
    </div>
    <div v-else class="usage-chart">
      <div class="usage-yaxis" aria-hidden="true">
        <span class="usage-yaxis-sizer">{{ axisLabel(max) }}</span>
        <span class="usage-yaxis-top">{{ axisLabel(max) }}</span>
        <span class="usage-yaxis-bottom">{{ axisLabel(0) }}</span>
      </div>
      <div class="usage-plot" ref="plot">
        <div class="usage-grid top"></div>
        <div class="usage-grid mid"></div>
        <div class="usage-grid base"></div>
        <div class="usage-bars">
          <button
            v-for="(p, i) in points"
            :key="p.at"
            type="button"
            class="usage-slot plain"
            :class="{ lit: active === i }"
            :style="{
              left: barLeft(i) + 'px',
              width: barWidth + 'px',
            }"
            :aria-label="
              label(p.at) +
              ' · ' +
              (metric === 'allowance'
                ? money(values[i])
                : num(values[i]) + ' Tokens')
            "
            @pointerenter="show($event, i)"
            @focus="show($event, i)"
            @blur="active = -1"
            @keydown.esc="active = -1"
            @click="show($event, i)"
          >
            <i
              class="usage-bar"
              :class="{ zero: !values[i] }"
              :style="{
                height: values[i] ? barHeight(i) + 'px' : '1px',
              }"
            ></i>
          </button>
        </div>
      </div>
      <div class="usage-xaxis" aria-hidden="true">
        <span
          v-for="l in labels"
          :key="l.at"
          :class="['usage-xlabel', l.anchor]"
          :style="
            l.anchor === 'middle'
              ? { left: barCenter(l.index) + 'px' }
              : undefined
          "
          >{{ label(l.at) }}</span
        >
      </div>
    </div>
    <div
      v-if="hover"
      ref="tip"
      class="usage-tip"
      role="tooltip"
      :style="{ left: tipLeft + 'px' }"
    >
      <div class="usage-tip-date">{{ tipDate(hover.at) }}</div>
      <div class="usage-tip-row">
        <span class="usage-tip-value">{{ tipValue(active) }}</span>
        <span class="usage-tip-calls">{{ num(hover.calls) }} 个请求</span>
      </div>
    </div>
  </div>
</template>
