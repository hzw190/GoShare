<script setup lang="ts">
import { computed, ref } from "vue";
import Hint from "./Hint.vue";
import { day, weekday, midnight, num, type Count, clock } from "./data";
const props = defineProps<{
  dailyCalls: Count[];
  start: number;
  end: number;
  history: { at: number; monthly: number }[];
}>();
const list = computed(() =>
  props.history.map((p) => ({
    ...p,
    x: Math.max(
      0,
      Math.min(1000, ((p.at - props.start) * 1000) / (props.end - props.start)),
    ),
    y: 240 - p.monthly * 1.6,
  })),
);
const last = computed(() => list.value.at(-1));
const trend = computed(() => list.value.map((p) => p.x + "," + p.y).join(" "));
const projection = computed(() => {
  const p = last.value;
  if (!p || p.x < 75 || props.end < clock()) return null;
  const value = (p.monthly * 1000) / p.x;
  return {
    x: value > 100 ? Math.max(p.x, 100000 / value) : 1000,
    y: 240 - 1.6 * Math.min(value, 100),
    monthly: Math.round(Math.min(value, 100)),
  };
});
const index = ref(-1);
const hover = computed(() => list.value[index.value]);
const plot = ref<HTMLElement>(),
  root = ref<HTMLElement>(),
  bounds = ref({ left: 0, right: 0, top: 0, bottom: 0 }),
  pin = ref({ x: 0, y: 0 }),
  width = ref(900);
const daily = computed(() => {
  const p = hover.value;
  if (!p) return;
  const start = midnight(p.at),
    end = midnight(p.at, 1);
  const prev = list.value
    .slice(0, index.value)
    .reverse()
    .find((q) => q.at < start);
  const base =
    prev && prev.at >= midnight(p.at, -1)
      ? prev.monthly
      : props.start >= start
        ? 0
        : null;
  const calls = props.dailyCalls
    .filter((c) => c.at >= start && c.at < end)
    .reduce((n, c) => n + c.calls, 0);
  const diff = base === null ? null : +(p.monthly - base).toFixed(2);
  return {
    calls,
    diff: diff === null ? "—" : (diff >= 0 ? "+" : "") + diff + "%",
  };
});
function highlight(i: number, y?: number) {
  if (!plot.value || !list.value.length) return;
  index.value = Math.max(0, Math.min(i, list.value.length - 1));
  const box = plot.value.getBoundingClientRect();
  const p = hover.value;
  width.value = box.width;
  const outer = root.value?.getBoundingClientRect();
  if (outer) bounds.value = { left: outer.left, right: outer.right, top: outer.top, bottom: outer.bottom };
  pin.value = {
    x: box.left + (box.width * p.x) / 1000,
    y: y ?? box.top + (p.y * box.height) / 240,
  };
}
function inspect(e: PointerEvent) {
  const box = plot.value!.getBoundingClientRect(),
    x = (1000 * (e.clientX - box.left)) / box.width;
  let d = Infinity,
    nearest = 0;
  list.value.forEach((p, i) => {
    if (Math.abs(x - p.x) < d) {
      nearest = i;
      d = Math.abs(x - p.x);
    }
  });
  highlight(nearest, e.clientY);
}
function overlaps(i: number) {
  if (!hover.value) return false;
  const pos = 64 + (i * (width.value - 72)) / 3;
  return Math.abs(pos - (64 + (hover.value.x / 1000) * (width.value - 72))) < 54;
}
</script>
<template>
  <div class="chart" ref="root">
    <div
      class="plot"
      ref="plot"
      :tabindex="last ? 0 : -1"
      aria-label="用左右方向键查看每日用量"
      @pointermove="inspect"
      @pointerdown="inspect"
      @pointerleave="index = -1"
      @focus="highlight(list.length - 1)"
      @blur="index = -1"
      @keydown.left.prevent="highlight(index < 0 ? list.length - 1 : index - 1)"
      @keydown.right.prevent="highlight(index + 1)"
      @keydown.esc="index = -1"
    >
      <div
        v-for="n in [0, 50, 100, 150]"
        class="axis"
        :class="{ limit: n === 100 }"
        :style="{ bottom: n / 1.5 + '%' }"
        :key="n"
      >
        <span>{{ n }}%</span>
      </div>
      <template v-if="last">
        <svg
          viewBox="0 0 1000 240"
          preserveAspectRatio="none"
          role="img"
          aria-label="本账期月度用量走势"
        >
          <defs>
            <linearGradient id="fill" x1="0" y1="0" x2="0" y2="1">
              <stop stop-color="#198b43" stop-opacity=".07" />
              <stop offset="1" stop-color="#198b43" stop-opacity=".002" />
            </linearGradient>
            <pattern
              id="future"
              width="6"
              height="6"
              patternUnits="userSpaceOnUse"
              patternTransform="rotate(35)"
            >
              <line
                x1="0"
                y1="0"
                x2="0"
                y2="6"
                stroke="currentColor"
                opacity=".07"
              />
            </pattern>
          </defs>
          <polygon
            :points="list[0].x + ',240 ' + trend + ' ' + last.x + ',240'"
            fill="url(#fill)"
          />
          <polyline
            :points="trend"
            fill="none"
            stroke="var(--green)"
            stroke-width="1.4"
            vector-effect="non-scaling-stroke"
          />
          <template v-if="projection">
            <polygon
              :points="
                last.x +
                ',' +
                last.y +
                ' ' +
                projection.x +
                ',' +
                projection.y +
                ' ' +
                projection.x +
                ',240 ' +
                last.x +
                ',240'
              "
              fill="url(#future)"
            />
            <line
              :x1="last.x"
              :y1="last.y"
              :x2="projection.x"
              :y2="projection.y"
              stroke="var(--amber)"
              stroke-width="1.35"
              stroke-dasharray="4 4"
              vector-effect="non-scaling-stroke"
            />
          </template>
        </svg>
        <div
          class="marker"
          :style="{ left: last.x / 10 + '%', top: last.y / 2.4 + '%' }"
        ></div>
        <div
          v-if="projection"
          class="marker forecast"
          :style="{
            left: projection.x / 10 + '%',
            top: projection.y / 2.4 + '%',
          }"
        >
          <span>{{ projection.monthly }}%</span>
        </div>
        <div
          class="pointer"
          v-if="hover && daily"
          :style="{ left: hover.x / 10 + '%' }"
        >
          <i class="marker" :style="{ top: hover.y / 2.4 + '%' }"></i>
          <Hint v-bind="pin" side :min="bounds.left" :max="bounds.right" :min-y="bounds.top" :max-y="bounds.bottom" @hide="index = -1">
            <div class="hint-date">{{ weekday(hover.at) }}</div>
            <div class="hint-row lead">
              <i class="tick"></i>已用<b>{{ hover.monthly }}%</b>
            </div>
            <div class="hint-row indent">
              当天<span>{{ daily.diff }}</span>
            </div>
            <div class="hint-row indent">
              请求<span>{{ num(daily.calls) }}</span>
            </div>
          </Hint>
        </div>
      </template>
      <div v-else class="nohistory">绑定 Go / Go Plus 订阅后显示官方额度曲线</div>
    </div>
    <div class="dates">
      <span
        v-for="i in [0, 1, 2, 3]"
        :key="i"
        :style="{ visibility: overlaps(i) ? 'hidden' : undefined }"
        >{{ day(start + ((end - start) * i) / 3) }}</span
      >
      <b
        class="date-focus"
        v-if="hover"
        :style="{ '--focus': hover.x / 1000 }"
        >{{ day(hover.at) }}</b
      >
    </div>
    <div class="legend">
      <span>用量</span><span title="按本周期日均量线性外推，仅供参考">预测</span
      ><span>月度上限</span>
    </div>
  </div>
</template>
