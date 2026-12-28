<script setup lang="ts">
import { ref, computed, watch, onMounted, onBeforeUnmount } from "vue";
import { ChevronLeft, ChevronRight, Ellipsis, X, Copy } from "@lucide/vue";
import {
  type Log,
  day,
  timeOf,
  seconds,
  units,
  modelPrice,
  quotaUsed,
  protocols,
  status,
} from "./data";
import ModelIcon from "./ModelIcon.vue";
const props = defineProps<{ row: Log; prev?: Log; next?: Log }>();
const emit = defineEmits<{ close: []; open: [r: Log]; copy: [s: string] }>();
const extra = ref(false),
  pane = ref<HTMLElement>(),
  body = ref<HTMLElement>();
const wasFocused = document.activeElement as HTMLElement | null;
onMounted(() => pane.value?.focus());
onBeforeUnmount(() => wasFocused?.focus?.({ preventScroll: true }));
watch(
  () => props.row.id,
  () => {
    extra.value = false;
    if (body.value) body.value.scrollTop = 0;
  },
);
function handle(e: KeyboardEvent) {
  if (e.key === "Escape") {
    if (extra.value) extra.value = false;
    else emit("close");
  }
  if (e.key === "ArrowLeft" && props.prev) emit("open", props.prev);
  if (e.key === "ArrowRight" && props.next) emit("open", props.next);
  if (e.key === "Tab") {
    const items = Array.from(
      pane.value!.querySelectorAll<HTMLButtonElement>("button:not(:disabled)"),
    );
    const n = items.indexOf(document.activeElement as HTMLButtonElement);
    if (n < 0 || (e.shiftKey ? n === 0 : n === items.length - 1)) {
      e.preventDefault();
      items[e.shiftKey ? items.length - 1 : 0]?.focus();
    }
  }
}
const reasons: Record<string, string> = {
  stop: "自然结束",
  length: "达到长度上限",
  tool_calls: "调用工具",
  content_filter: "内容过滤",
  function_call: "调用函数",
  stop_sequence: "停止序列",
  max_tokens: "达到 Token 上限",
  end_turn: "回合结束",
  tool_use: "使用工具",
  pause_turn: "回合暂停",
  refusal: "拒绝回答",
  completed: "已完成",
};
const sources: Record<string, string> = {
  go: "Go 订阅",
  "go-plus": "Go Plus 订阅",
  "go-teams": "Go Teams 订阅",
  balance: "账户余额",
  free: "免费",
};
const productName = (source: string) =>
  source === "go-plus"
    ? "OpenCode Go Plus"
    : source === "go-teams"
      ? "OpenCode Go Teams"
      : source === "go"
        ? "OpenCode Go"
        : "OpenCode Go / Go Plus";
const sections = computed(() => {
  const r = props.row;
  return [
    {
      title: "请求",
      fields: {
        "请求 ID": String(r.id),
        "HTTP 状态": r.code || "—",
        停止原因: reasons[r.stop || ""] || "—",
        端点: r.endpoint || "—",
        方法: "POST",
        流式: r.stream == null ? "—" : r.stream ? "是" : "否",
        协议: protocols[r.endpoint || ""] || "—",
        产品: productName(r.source),
        "首个 Token 耗时": seconds(r.ttft),
      },
    },
    { title: "模型", fields: { 模型: r.model, 服务商: "OpenCode" } },
    {
      title: "Tokens",
      fields: {
        输入: units(r.input),
        输出: units(r.output),
        推理: units(r.reasoning),
        缓存读取: units(r.cacheRead),
        缓存写入: units(r.cacheWrite),
        合计: r.tokens ? units(r.tokens) : "—",
      },
    },
    { title: "身份", fields: { 成员: r.name } },
    {
      title: "计量",
      fields: {
        状态: (
          {
            ok: "已结算",
            unknown: "待核对",
            running: "进行中",
            failed: "请求失败",
          } as Record<string, string>
        )[r.state],
        计费来源: sources[r.source] || "—",
        模型计价金额: modelPrice(r),
        消耗额度: quotaUsed(r),
      },
    },
  ];
});
</script>
<template>
  <div class="drawer-shade" @click.self="$emit('close')">
    <section
      class="drawer"
      role="dialog"
      aria-modal="true"
      aria-label="请求详情"
      ref="pane"
      tabindex="-1"
      @keydown.stop="handle"
      @click="extra = false"
    >
      <div class="drawer-head">
        <span class="status" :class="status(row.code)">{{
          row.code || (row.state === "running" ? "进行中" : "待核对")
        }}</span>
        <div class="spacer"></div>
        <button
          class="plain square"
          aria-label="上一条请求"
          :disabled="!prev"
          @click="prev && $emit('open', prev)"
        >
          <ChevronLeft />
        </button>
        <button
          class="plain square"
          aria-label="下一条请求"
          :disabled="!next"
          @click="next && $emit('open', next)"
        >
          <ChevronRight />
        </button>
        <button
          class="plain square"
          aria-label="更多操作"
          :aria-expanded="extra"
          @click.stop="extra = !extra"
        >
          <Ellipsis />
        </button>
        <button
          class="plain square"
          aria-label="关闭详情"
          @click="$emit('close')"
        >
          <X />
        </button>
        <div v-if="extra" class="menu">
          <button class="plain" @click="$emit('copy', String(row.id))">
            <Copy />复制请求 ID</button
          ><button
            class="plain"
            @click="$emit('copy', JSON.stringify(row, null, 2))"
          >
            <Copy />复制请求元数据
          </button>
        </div>
      </div>
      <div class="drawer-body" ref="body">
        <div class="drawer-intro">
          <h2 class="row"><ModelIcon :model="row.model" />{{ row.model }}</h2>
          <p>
            {{ new Date(row.at * 1000).getFullYear() }}年{{ day(row.at) }},
            {{ timeOf(row.at) }} · {{ row.ms ? seconds(row.ms) : "—" }}
          </p>
        </div>
        <section v-for="section in sections" :key="section.title">
          <h3>{{ section.title }}</h3>
          <dl>
            <template v-for="(value, name) in section.fields" :key="name">
              <dt>{{ name }}</dt>
              <dd v-if="name === '请求 ID'" class="id-text">
                {{ value
                }}<button
                  class="plain square"
                  aria-label="复制请求 ID"
                  @click="$emit('copy', String(value))"
                >
                  <Copy />
                </button>
              </dd>
              <dd v-else>{{ value }}</dd>
            </template>
          </dl>
        </section>
      </div>
    </section>
  </div>
</template>
