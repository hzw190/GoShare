<script setup lang="ts">
import { ref, computed } from "vue";
import { ChevronRight } from "@lucide/vue";
import {
  type Dashboard,
  type Log,
  day,
  timeOf,
  midnight,
  clock,
  seconds,
  units,
  modelPrice,
  quotaUsed,
} from "./data";
import Hint from "./Hint.vue";
const props = defineProps<{ data: Dashboard }>();
defineEmits<{ jump: [page: string]; detail: [row: Log] }>();
const recent = computed(() => props.data.requests.slice(0, 40));
const scale = computed(() => Math.max(1, ...recent.value.map((r) => r.ms)));
const active = ref<Log>(),
  pin = ref({ x: 0, y: 0, min: 0, max: 0 });
function inspect(e: Event, r: Log) {
  const el = e.currentTarget as HTMLElement,
    box = el.getBoundingClientRect(),
    outer = el.parentElement!.getBoundingClientRect();
  active.value = r;
  pin.value = {
    x: box.left + box.width / 2,
    y: box.top,
    min: outer.left,
    max: outer.right,
  };
}
const week = computed(() => {
  const now = clock(),
    start = midnight(now, -((new Date(now * 1000).getDay() + 6) % 7));
  return {
    count: props.data.auditDays
      .filter((a) => a.at >= start)
      .reduce((s, a) => s + a.calls, 0),
    recent: props.data.audit.filter((a) => a.at >= start).slice(0, 3),
  };
});
</script>
<template>
  <div class="side">
    <div class="heading">
      <div>
        <h2>请求</h2>
        <p>最近 {{ recent.length }} 条请求</p>
      </div>
      <button @click="$emit('jump', 'requests')">详情<ChevronRight /></button>
    </div>
    <div v-if="recent.length" class="spark" @pointerleave="active = undefined">
      <button
        v-for="r in recent.slice().reverse()"
        :key="r.id"
        :class="{ lit: active?.id === r.id }"
        :aria-label="r.model + ' · ' + timeOf(r.at) + ' · ' + r.code"
        @pointerenter="inspect($event, r)"
        @focus="inspect($event, r)"
        @blur="active = undefined"
        @keydown.esc="active = undefined"
        @click="$emit('detail', r)"
      >
        <i
          :class="{ fail: r.code >= 400 }"
          :style="{ height: Math.max(7, (r.ms / scale) * 100) + '%' }"
        ></i>
      </button>
      <Hint v-if="active" v-bind="pin" @hide="active = undefined">
        <div class="hint-date">
          {{ timeOf(active.at) }} · {{ day(active.at) }}
        </div>
        <div class="hint-row lead request-tip">
          <code>{{ active.code || "…" }}</code><strong class="clip">{{
            active.model
          }}</strong>
        </div>
        <div class="hint-row">
          耗时<span>{{ active.ms ? seconds(active.ms) : "—" }}</span>
        </div>
        <div class="hint-row">
          Tokens<span
            >{{ units(active.input) }} 输入 ·
            {{ units(active.output) }} 输出</span
          >
        </div>
        <div class="hint-row">
          模型计价金额<span>{{ modelPrice(active) }}</span>
        </div>
        <div class="hint-row">
          消耗额度<span>{{ quotaUsed(active) }}</span>
        </div>
      </Hint>
    </div>
    <p v-else class="empty">还没有请求记录。</p>
    <button
      class="plain reqrow"
      v-for="r in recent.slice(0, 4)"
      :key="r.id"
      @click="$emit('detail', r)"
    >
      <code>{{ r.code || "…" }}</code><b class="clip">{{ r.model }}</b
      ><span class="clip">·&nbsp; {{ r.name }}</span
      ><span>{{ day(r.at) }}</span>
    </button>
    <hr />
    <div class="heading">
      <div>
        <h2>审计</h2>
        <p>本周 {{ week.count }} 项更改</p>
      </div>
      <button @click="$emit('jump', 'audit')">详情<ChevronRight /></button>
    </div>
    <button
      v-for="e in week.recent"
      :key="e.id"
      class="plain event event-link"
      @click="$emit('jump', 'audit')"
    >
      <span class="clip"
        ><b>{{ e.name }}</b> {{ e.action }}</span
      ><small>{{ day(e.at) }}</small>
    </button>
    <p class="empty" v-if="!week.count">本周没有更改。</p>
  </div>
</template>
