<script setup lang="ts">
import { computed, ref } from "vue";
import Hint from "./Hint.vue";
import {
  type Person,
  day,
  weekday,
  midnight,
  money,
  memberColor,
} from "./data";

const props = defineProps<{
  start: number;
  end: number;
  members: Person[];
  daily: { uid: number; at: number; allowance: number }[];
  selected: number[];
}>();

const startLocal = computed(() => midnight(props.start));
const end = computed(() => Math.max(props.end, startLocal.value + 3600));
const dayCount = computed(() =>
  Math.max(
    1,
    Math.floor((midnight(end.value) - startLocal.value) / 86400) + 1,
  ),
);
const days = computed(() => {
  const s = startLocal.value,
    e = end.value,
    n = dayCount.value;
  return Array.from({ length: n }, (_, i) => {
    const bucket = s + i * 86400;
    const at = i === n - 1 ? e : Math.min(midnight(bucket, 1), e);
    const x = Math.min(
      1000,
      Math.max(0, ((at - s) / Math.max(e - s, 1)) * 1000),
    );
    return { at, bucket, x };
  });
});
const dailyMap = computed(() => {
  const map = new Map<string, number>();
  for (const row of props.daily) {
    const at = midnight(row.at),
      key = row.uid + ":" + at;
    map.set(key, (map.get(key) ?? 0) + row.allowance);
  }
  return map;
});
const selectedMembers = computed(() =>
  props.members.filter((m) => props.selected.includes(m.id)),
);
const rawSeries = computed(() => {
  const sums = dailyMap.value;
  return selectedMembers.value.map((m) => {
    const index = props.members.findIndex((x) => x.id === m.id);
    let running = 0;
    const values = days.value.map((d) => {
      running += sums.get(m.id + ":" + d.bucket) ?? 0;
      return running;
    });
    return { id: m.id, name: m.name, color: memberColor(index), values };
  });
});
const max = computed(() =>
  Math.max(0, ...rawSeries.value.flatMap((s) => s.values)),
);
function niceMax(value: number) {
  if (value <= 0) return 1e9;
  const base = Math.pow(10, Math.floor(Math.log10(value)));
  const fraction = value / base;
  const nice =
    [1, 1.2, 1.5, 2, 2.5, 3, 4, 5, 6, 8, 10].find((n) => n >= fraction) || 10;
  return nice * base;
}
const yMax = computed(() => niceMax(max.value));
const hasData = computed(() => max.value > 0);
const series = computed(() =>
  rawSeries.value.map((s) => {
    const points = days.value.map((d, i) => ({
      x: d.x,
      y: 240 - (s.values[i] / yMax.value) * 240,
    }));
    const path =
      "0,240 " +
      points.map((p) => `${p.x.toFixed(1)},${p.y.toFixed(1)}`).join(" ");
    return {
      ...s,
      points,
      path,
      lastX: points.at(-1)?.x ?? 0,
      lastY: points.at(-1)?.y ?? 240,
    };
  }),
);
const index = ref(-1);
const hover = computed(() => {
  if (index.value < 0 || !days.value[index.value]) return;
  const d = days.value[index.value];
  const vals = series.value.map((s) => ({
    id: s.id,
    name: s.name,
    color: s.color,
    value: s.values[index.value],
    y: s.points[index.value].y,
  }));
  const total = vals.reduce((sum, v) => sum + v.value, 0);
  return {
    x: d.x,
    y: vals.length ? Math.min(...vals.map((v) => v.y)) : 0,
    total,
    vals,
  };
});
const plot = ref<HTMLElement>(),
  root = ref<HTMLElement>(),
  bounds = ref({ left: 0, right: 0, top: 0, bottom: 0 }),
  pin = ref({ x: 0, y: 0 }),
  width = ref(900);
function highlight(i: number, y?: number) {
  if (!plot.value || !days.value.length) return;
  index.value = Math.max(0, Math.min(i, days.value.length - 1));
  const box = plot.value.getBoundingClientRect(),
    h = hover.value;
  if (!h) return;
  width.value = box.width;
  const outer = root.value?.getBoundingClientRect();
  if (outer) bounds.value = { left: outer.left, right: outer.right, top: outer.top, bottom: outer.bottom };
  pin.value = {
    x: box.left + (box.width * h.x) / 1000,
    y: y ?? box.top + (h.y * box.height) / 240,
  };
}
function inspect(e: PointerEvent) {
  if (!plot.value) return;
  const box = plot.value.getBoundingClientRect(),
    x = (1000 * (e.clientX - box.left)) / box.width;
  let d = Infinity,
    nearest = 0;
  days.value.forEach((p, i) => {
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
  <div class="member-chart" ref="root">
    <div
      class="plot"
      ref="plot"
      :tabindex="days.length ? 0 : -1"
      aria-label="用左右方向键查看每日成员用量"
      @pointermove="inspect"
      @pointerdown="inspect"
      @pointerleave="index = -1"
      @focus="highlight(days.length - 1)"
      @blur="index = -1"
      @keydown.left.prevent="
        highlight(index < 0 ? days.length - 1 : index - 1)
      "
      @keydown.right.prevent="highlight(index + 1)"
      @keydown.esc="index = -1"
    >
      <div
        v-for="n in [0, 50, 100]"
        class="axis"
        :style="{ bottom: n + '%' }"
        :key="n"
      >
        <span>{{ money((yMax * n) / 100) }}</span>
      </div>
      <template v-if="hasData">
        <svg
          viewBox="0 0 1000 240"
          preserveAspectRatio="none"
          role="img"
          aria-label="本周期成员用量累计走势"
        >
          <template v-for="s in series" :key="s.id">
            <polygon
              v-if="series.length === 1"
              :points="'0,240 ' + s.path + ' ' + s.lastX + ',240'"
              :fill="s.color"
              fill-opacity=".08"
            />
            <polyline
              :points="s.path"
              fill="none"
              :stroke="s.color"
              stroke-width="1.6"
              vector-effect="non-scaling-stroke"
            />
          </template>
        </svg>
        <div
          v-for="s in series"
          :key="'m-' + s.id"
          class="marker"
          :style="{
            left: s.lastX / 10 + '%',
            top: s.lastY / 2.4 + '%',
            borderColor: s.color,
          }"
        ></div>
        <div
          class="pointer"
          v-if="hover"
          :style="{ left: hover.x / 10 + '%' }"
        >
          <i
            v-for="v in hover.vals"
            :key="'p-' + v.id"
            class="marker"
            :style="{ top: v.y / 2.4 + '%', borderColor: v.color }"
          ></i>
          <Hint v-bind="pin" side :min="bounds.left" :max="bounds.right" :min-y="bounds.top" :max-y="bounds.bottom" @hide="index = -1">
            <div class="member-tip">
              <div class="hint-date">{{ weekday(days[index].at) }}</div>
              <template v-if="series.length === 1">
                <div class="hint-row lead single">
                  <i
                    class="tick"
                    :style="{ background: hover.vals[0].color }"
                  ></i
                  >{{ hover.vals[0].name
                  }}<b>{{ money(hover.total) }}</b>
                </div>
              </template>
              <template v-else>
                <div class="hint-row lead">
                  <i class="tick"></i>合计<b>{{ money(hover.total) }}</b>
                </div>
                <div class="hint-row" v-for="v in hover.vals" :key="v.id">
                  <i class="tick" :style="{ background: v.color }"></i
                  >{{ v.name }}<span>{{ money(v.value) }}</span>
                </div>
              </template>
            </div>
          </Hint>
        </div>
      </template>
      <div v-else class="nohistory">
        {{ series.length ? "本周期暂无成员用量" : "请选择至少一位成员" }}
      </div>
    </div>
    <div class="dates">
      <span
        v-for="i in [0, 1, 2, 3]"
        :key="i"
        :style="{ visibility: overlaps(i) ? 'hidden' : undefined }"
        >{{
          day(startLocal + ((end - startLocal) * i) / 3)
        }}</span
      >
      <b
        class="date-focus"
        v-if="hover"
        :style="{ '--focus': hover.x / 1000 }"
        >{{ day(days[index].at) }}</b
      >
    </div>
    <div class="legend" v-if="series.length > 1">
      <span
        v-for="s in series"
        :key="s.id"
        :style="{ '--legend-color': s.color }"
        >{{ s.name }}</span
      >
    </div>
  </div>
</template>
