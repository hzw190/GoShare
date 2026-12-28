<script setup lang="ts">
import { computed, ref } from "vue";
import { type Bucket, day, weekday, num, status, midnight } from "./data";
import { outcomes, names } from "./logs";
import Hint from "./Hint.vue";
const props = defineProps<{ buckets: Bucket[]; from: number; days: number }>();
function blank(at: number) {
  return { at, success: 0, failed: 0, rejected: 0, cancelled: 0, total: 0 };
}
const result = computed(() => {
  const days = Array.from({ length: props.days }, (_, i) =>
    blank(midnight(props.from, i)),
  );
  const sums = blank(0),
    byStatus = new Map<number, number>();
  for (const b of props.buckets) {
    const key = status(b.code);
    const d = days.find((d) => d.at === midnight(b.at));
    if (!d) continue;
    d[key] += b.calls;
    d.total += b.calls;
    sums[key] += b.calls;
    sums.total += b.calls;
    const id = key === "success" ? 200 : b.code;
    byStatus.set(id, (byStatus.get(id) || 0) + b.calls);
  }
  const max = Math.max(3, ...days.map((d) => d.total)),
    base = Math.pow(10, Math.floor(Math.log10(max / 3)));
  const step = base * [1, 2, 2.5, 5, 10].find((n) => n * base >= max / 3)!;
  return {
    days,
    sums,
    step: Math.ceil(step),
    rows: Array.from(byStatus).sort(([a], [b]) =>
      a === 200 ? -1 : b === 200 ? 1 : a - b,
    ),
  };
});
const rate = (n: number, total: number) =>
  total ? Math.round((n / total) * 1000) / 10 + "%" : "—";
const index = ref(-1),
  root = ref<HTMLElement>(),
  bounds = ref({ left: 0, right: 0, top: 0, bottom: 0 }),
  pin = ref({ x: 0, y: 0 });
const current = computed(() => result.value.days[index.value]);
function show(e: Event, i: number) {
  index.value = i;
  const box = (e.currentTarget as HTMLElement).getBoundingClientRect();
  const outer = root.value?.getBoundingClientRect();
  if (outer)
    bounds.value = {
      left: outer.left,
      right: outer.right,
      top: outer.top,
      bottom: outer.bottom,
    };
  const d = result.value.days[i];
  const ratio = Math.min(1, d.total / (result.value.step * 3));
  pin.value = { x: box.left + box.width / 2, y: box.bottom - box.height * ratio };
}
const dates = computed(() =>
  result.value.days.filter((_, i) =>
    [0, 1, 2, 3, 4].some((j) => i === Math.floor(((props.days - 1) * j) / 4)),
  ),
);
</script>
<template>
  <div class="outcomes" ref="root">
    <div
      class="columns"
      @pointerleave="index = -1"
      :class="{ inspecting: !!current }"
    >
      <div
        class="axis"
        v-for="n in [0, 1, 2, 3]"
        :key="n"
        :style="{ bottom: (n / 3) * 100 + '%' }"
      >
        <span>{{ result.step * n }}</span>
      </div>
      <button
        v-for="(d, i) in result.days"
        :key="d.at"
        class="column"
        :class="{ lit: index === i }"
        :aria-label="weekday(d.at) + ' · ' + d.total + ' 条请求'"
        @pointerenter="show($event, i)"
        @focus="show($event, i)"
        @blur="index = -1"
        @keydown.esc="index = -1"
        @click="show($event, i)"
      >
        <span class="stack"
          ><i
            v-for="o in outcomes"
            :key="o.value"
            :class="o.value"
            :style="{
              height: (100 * d[o.value]) / (result.step * 3) + '%',
              minHeight: d[o.value] ? '1px' : '0',
            }"
          ></i
        ></span>
      </button>
      <Hint
        v-if="current"
        v-bind="pin"
        side
        :min="bounds.left"
        :max="bounds.right"
        :min-y="bounds.top"
        :max-y="bounds.bottom"
        @hide="index = -1"
      >
        <div class="outcome-tip">
          <div class="hint-date">{{ weekday(current.at) }}</div>
          <div class="hint-row lead">
            成功率<b>{{ rate(current.success, current.total) }}</b>
          </div>
          <div class="hint-row">
            请求<span>{{ num(current.total) }}</span>
          </div>
          <div class="hint-row" v-for="o in outcomes" :key="o.value">
            <i class="tick" :class="o.value"></i>{{ o.label
            }}<span>{{ num(current[o.value]) }}</span>
          </div>
        </div>
      </Hint>
    </div>
    <div class="dates">
      <span v-for="d in dates" :key="d.at">{{ day(d.at) }}</span>
    </div>
    <div class="breakdown">
      <span v-for="o in outcomes" :key="o.value"
        ><i class="tick" :class="o.value"></i>{{ o.label
        }}<b>{{ num(result.sums[o.value]) }}</b></span
      >
    </div>
  </div>
  <div class="log-frame">
    <table class="log-table outcome-table">
      <thead>
        <tr>
          <th>状态</th>
          <th class="number">请求数</th>
          <th class="number">占比</th>
        </tr>
      </thead>
      <tbody>
        <tr v-for="[code, count] in result.rows" :key="code">
          <td>
            <div class="row">
              <i
                class="tick"
                :class="status(code)"
                :style="{
                  background: (
                    {
                      400: '#f8c867',
                      429: '#f58d64',
                      503: '#8466ff',
                    } as Record<number, string>
                  )[code],
                }"
              ></i
              >{{
                code === 200
                  ? "成功"
                  : (code || "") + " " + (names[code] || "其他错误")
              }}
            </div>
          </td>
          <td class="number">{{ num(count) }}</td>
          <td class="number">{{ rate(count, result.sums.total) }}</td>
        </tr>
        <tr v-if="!result.rows.length">
          <td colspan="3" class="empty">此期间暂无已完成的请求。</td>
        </tr>
      </tbody>
    </table>
  </div>
</template>
