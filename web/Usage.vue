<script setup lang="ts">
import { computed, onMounted, onUnmounted, ref, watch } from "vue";
import {
  CalendarDays,
  ChevronRight,
  RefreshCw,
  SlidersHorizontal,
} from "@lucide/vue";
import UsageChart from "./UsageChart.vue";
import ModelIcon from "./ModelIcon.vue";
import Picker from "./Picker.vue";
import {
  type Dashboard,
  type Log,
  type UsageMember,
  type UsageModel,
  type UsagePoint,
  clock,
  countdown,
  dateTime,
  day,
  duration,
  epoch,
  compact,
  modes,
  money,
  moneyFine,
  num,
  seconds,
  status,
  timeOf,
  windows,
} from "./data";
import { brief, names } from "./logs";
import { emptySummary, fetchUsage, usageRanges } from "./usage";

const props = defineProps<{ data: Dashboard; preview: boolean }>();
const emit = defineEmits<{
  go: [page: string];
  detail: [row: Log];
  person: [id: number];
  notice: [msg: string];
}>();

type SortKey =
  | "model"
  | "calls"
  | "input"
  | "cacheRead"
  | "cacheWrite"
  | "output"
  | "allowance";
const modelColumns: { key: SortKey; label: string; number?: boolean }[] = [
  { key: "model", label: "模型" },
  { key: "calls", label: "请求", number: true },
  { key: "input", label: "输入", number: true },
  { key: "cacheRead", label: "缓存读取", number: true },
  { key: "cacheWrite", label: "缓存写入", number: true },
  { key: "output", label: "输出", number: true },
  { key: "allowance", label: "消耗额度", number: true },
];
const pausedShort: Record<string, string> = {
  rolling: "5 小时",
  weekly: "每周",
  monthly: "每月",
};

const range = ref(14),
  metric = ref<"allowance" | "tokens">("allowance"),
  usage = ref<Awaited<ReturnType<typeof fetchUsage>>>(),
  loading = ref(true),
  failure = ref(""),
  sortKey = ref<SortKey>("calls"),
  sortDir = ref<"asc" | "desc">("desc");
let sequence = 0;
const offset = -new Date().getTimezoneOffset() * 60;
const team = computed(() => props.data.team!),
  me = computed(() => props.data.user),
  mine = computed(() => me.value.id === team.value.owner),
  members = computed(() => props.data.members ?? []),
  monthly = computed(() => team.value.meters.monthly),
  paused = computed(() =>
    windows.find(
      ([k]) =>
        team.value.meters[k]?.status === "rate-limited" ||
        (team.value.meters[k]?.percent ?? 0) >= 100,
    ),
  );
const pauseMessage = computed(() => {
  const p = paused.value;
  if (!p) return "";
  const d = duration(epoch(team.value.meters[p[0]].resetsAt));
  return (
    "已达到" +
    pausedShort[p[0]] +
    "上限。Go 将于 " +
    (d || "不久") +
    (d ? "后" : "") +
    "恢复。"
  );
});
const summary = computed(() => usage.value?.summary ?? emptySummary());
const points = computed<UsagePoint[]>(() => {
  const u = usage.value;
  if (!u) return [];
  const count = u.range === 1 ? 24 : u.range;
  const map = new Map(u.series.map((p) => [p.at, p]));
  return Array.from({ length: count }, (_, i) => {
    const at = u.from + i * u.bucket;
    return map.get(at) ?? { at, ...emptySummary() };
  });
});
const sortedModels = computed(() => {
  const key = sortKey.value,
    dir = sortDir.value === "asc" ? 1 : -1;
  return [...(usage.value?.models ?? [])].sort((a, b) => {
    const x = modelValue(a, key),
      y = modelValue(b, key);
    const d = typeof x === "string" ? x.localeCompare(y as string) : x - (y as number);
    return d * dir;
  });
});
function modelValue(m: UsageModel, key: SortKey): number | string {
  switch (key) {
    case "model":
      return m.model;
    case "calls":
      return m.calls;
    case "input":
      return m.input;
    case "cacheRead":
      return m.cacheRead;
    case "cacheWrite":
      return m.cacheWrite;
    case "output":
      return m.output;
    case "allowance":
      return m.allowance;
  }
}
function sortBy(key: SortKey) {
  if (sortKey.value === key) sortDir.value = sortDir.value === "desc" ? "asc" : "desc";
  else {
    sortKey.value = key;
    sortDir.value = key === "model" ? "asc" : "desc";
  }
}
function arrow(key: SortKey) {
  return sortKey.value === key ? (sortDir.value === "desc" ? "↓" : "↑") : "↕";
}
function metricCell(n: number) {
  return n ? compact(n) : "—";
}
function meterSub(k: string) {
  const m = team.value.meters[k];
  if (!m) return "等待同步";
  if (k === "rolling" && m.percent === 0) return "首次使用时开始";
  return countdown(epoch(m.resetsAt));
}
function weight(id: number) {
  return team.value.mode === "custom"
    ? members.value.find((m) => m.id === id)?.weight ?? 1
    : 1;
}
function fraction(id: number) {
  const total = members.value.reduce((s, m) => s + weight(m.id), 0);
  return total ? weight(id) / total : 0;
}
const pct = (n: number) => Number((n * 100).toFixed(1)) + "%";
function allocated(id: number) {
  return team.value.mode === "free" ? "不限" : pct(fraction(id));
}
function memberShare(m: UsageMember) {
  return summary.value.allowance > 0
    ? pct(m.allowance / summary.value.allowance)
    : "—";
}
const hasBudget = computed(
    () => team.value.budget > 0 && team.value.mode !== "free",
  ),
  budgetUsed = computed(() => props.data.summary.used),
  overBudget = computed(
    () => hasBudget.value && budgetUsed.value > team.value.budget,
  ),
  budgetPercent = computed(() =>
    hasBudget.value
      ? Math.min(100, (budgetUsed.value / team.value.budget) * 100)
      : 0,
  ),
  budgetLabel = computed(() =>
    hasBudget.value ? money(team.value.budget) : "未设上限",
  ),
  budgetSub = computed(() => {
    if (!hasBudget.value) return "未设置本地月度预算，仅统计用量";
    if (overBudget.value)
      return "本月消耗额度已超出 " + money(budgetUsed.value - team.value.budget);
    return (
      "本月消耗额度 " +
      money(budgetUsed.value) +
      " · 剩余 " +
      money(team.value.budget - budgetUsed.value)
    );
  }),
  unattributed = computed(() =>
    Math.max(
      0,
      props.data.summary.used -
        members.value.reduce((sum, m) => sum + m.used, 0),
    ),
  );
const shareDesc = computed(
  () =>
    (team.value.mode === "free"
      ? "自由使用"
      : modes[team.value.mode] || team.value.mode) +
    " · " +
    members.value.length +
    " 人",
);
const myShareLabel = computed(() =>
  team.value.mode === "free" ? "不限" : allocated(me.value.id),
);
function codeLabel(r: Log) {
  return r.code === 499
    ? "已取消"
    : r.code || (r.state === "running" ? "进行中" : "待核对");
}
async function load(clear = false) {
  const id = ++sequence;
  if (clear) usage.value = undefined;
  loading.value = true;
  failure.value = "";
  try {
    const result = await fetchUsage(
      props.preview ? props.data : undefined,
      range.value,
      offset,
      team.value.id,
    );
    if (id === sequence) usage.value = result;
  } catch (e) {
    if (id === sequence) failure.value = (e as Error).message;
  } finally {
    if (id === sequence) loading.value = false;
  }
}
watch(range, () => load(true));
watch(
  () => props.data,
  () => load(),
);
onMounted(() => load());
onUnmounted(() => sequence++);
</script>

<template>
  <div class="content usage-page" :aria-busy="loading">
    <div class="log-heading usage-heading">
      <div>
        <h1>用量</h1>
        <p>查看车队请求、Tokens 用量、消耗额度和本地预算。</p>
      </div>
      <div class="tools">
        <Picker
          v-model="range"
          :options="usageRanges"
          label="时间范围"
          compact
          hide-chevron
          ><CalendarDays
        /></Picker>
        <button @click="$emit('go', 'members')">
          <SlidersHorizontal />额度设置
        </button>
      </div>
    </div>
    <p v-if="failure" role="alert" class="red usage-error">
      {{ failure }}
      <button class="text" @click="load(true)"><RefreshCw />重试</button>
    </p>

    <div class="usage-top">
      <section class="usage-card" aria-label="Go 用量">
        <div class="usage-card-head">
          <h2>
            <span>Go</span>
            <small
              :title="
                monthly ? dateTime(epoch(monthly.resetsAt)) : '等待同步官方额度'
              "
              >{{
                monthly ? countdown(epoch(monthly.resetsAt)) : "未同步"
              }}</small
            >
          </h2>
          <button class="plain usage-link" @click="$emit('go', 'go')">
            管理
          </button>
        </div>
        <div class="usage-card-body">
          <div v-for="[k, label] in windows" :key="k" class="usage-meter-row">
            <div class="usage-meter-label">
              <p>{{ label }}</p>
              <small
                :title="
                  team.meters[k]
                    ? dateTime(epoch(team.meters[k].resetsAt))
                    : undefined
                "
                >{{ meterSub(k) }}</small
              >
            </div>
            <div
              class="usage-progress"
              role="progressbar"
              :aria-label="label + ' Go 用量'"
              aria-valuemin="0"
              aria-valuemax="100"
              :aria-valuenow="team.meters[k]?.percent ?? 0"
              :aria-valuetext="
                '已用 ' + (team.meters[k]?.percent ?? 0) + '%'
              "
            >
              <i
                :class="{ danger: (team.meters[k]?.percent ?? 0) >= 100 }"
                :style="{ width: (team.meters[k]?.percent || 0) + '%' }"
              ></i>
            </div>
            <p class="usage-meter-value">
              {{
                team.meters[k]
                  ? "已用 " + team.meters[k].percent + "%"
                  : "未同步"
              }}
            </p>
          </div>
        </div>
        <div v-if="paused" class="usage-alert" role="status">
          <span class="usage-alert-dot"></span>{{ pauseMessage }}
        </div>
        <div v-else-if="!team.bound" class="usage-alert neutral">
          尚未绑定 Go / Go Plus 订阅，绑定后显示官方额度。
        </div>
        <div v-if="team.bound && !paused" class="usage-card-foot">
          {{
            team.synced
              ? "官方用量为整数百分比 · 上次同步 " + dateTime(team.synced)
              : "上游状态变化，请前往我的份额重新同步"
          }}
        </div>
      </section>

      <section class="usage-card" aria-label="车队预算">
        <div class="usage-card-head">
          <h2>
            <span>车队预算</span><small>{{ team.name }}</small>
          </h2>
          <button class="dark usage-manage" @click="$emit('go', 'members')">
            管理预算
          </button>
        </div>
        <div class="usage-card-body usage-budget">
          <div>
            <p class="usage-big" :class="{ text: !hasBudget }">
              {{ budgetLabel }}
            </p>
            <p class="usage-sub" :class="{ danger: overBudget }">
              {{ budgetSub }}
            </p>
          </div>
          <div
            v-if="hasBudget"
            class="usage-progress"
            role="progressbar"
            aria-label="车队月度预算"
            aria-valuemin="0"
            aria-valuemax="100"
            :aria-valuenow="Math.round(budgetPercent)"
          >
            <i
              :class="{ danger: overBudget }"
              :style="{ width: budgetPercent + '%' }"
            ></i>
          </div>
        </div>
        <div class="usage-card-row">
          <div>
            <p>我的份额</p>
            <small>{{ shareDesc }}</small>
          </div>
          <b>{{ myShareLabel }}</b>
        </div>
        <div class="usage-card-row">
          <div>
            <p>成员席位</p>
            <small>{{ members.length }} 位成员</small>
          </div>
          <button
            class="plain usage-link"
            @click="$emit('go', mine ? 'invite' : 'members')"
          >
            {{ mine ? "邀请成员" : "查看成员" }}
          </button>
        </div>
        <div v-if="unattributed > 0" class="usage-card-row">
          <div>
            <p>未归属消耗</p>
            <small>离队成员或站外用量</small>
          </div>
          <b>{{ money(unattributed) }}</b>
        </div>
        <div class="usage-card-foot usage-row-foot">
          <span>本地预算与官方额度独立</span>
          <button class="text" @click="$emit('go', 'members')">设置</button>
        </div>
      </section>
    </div>

    <div class="usage-stats">
      <div class="usage-stat" title="按回执中的 10 刀 Go 订阅消耗额度汇总">
        <p class="usage-stat-label">消耗额度</p>
        <p class="usage-stat-value">{{ money(summary.allowance) }}</p>
      </div>
      <div class="usage-stat">
        <p class="usage-stat-label">请求</p>
        <p class="usage-stat-value">{{ num(summary.calls) }}</p>
      </div>
      <div class="usage-stat" title="输入、输出、推理与缓存 Token 合计">
        <p class="usage-stat-label">Tokens</p>
        <p class="usage-stat-value">{{ compact(summary.tokens) }}</p>
      </div>
    </div>

    <section class="usage-section">
      <div class="usage-section-head">
        <div>
          <h2>{{ range === 1 ? "每小时消耗额度" : "每日消耗额度" }}</h2>
          <p>所选范围内的消耗额度与 tokens 用量。</p>
        </div>
        <div class="usage-seg" role="group" aria-label="图表指标">
          <button
            :class="{ active: metric === 'allowance' }"
            :aria-pressed="metric === 'allowance'"
            @click="metric = 'allowance'"
          >
            消耗额度
          </button>
          <button
            :class="{ active: metric === 'tokens' }"
            :aria-pressed="metric === 'tokens'"
            @click="metric = 'tokens'"
          >
            Tokens
          </button>
        </div>
      </div>
      <UsageChart
        v-if="usage"
        :points="points"
        :metric="metric"
        :bucket="usage.bucket"
      />
      <div v-else class="usage-chart-card usage-loading">正在载入用量…</div>
    </section>

    <section class="usage-section">
      <div class="usage-section-head">
        <div>
          <h2>
            按模型统计用量
            <small class="usage-tag"
              >{{ usage?.models.length ?? 0 }} 个模型 · 1 个服务商</small
            >
          </h2>
          <p>所选时间范围内按模型的明细。</p>
        </div>
      </div>
      <div class="usage-table-wrap">
        <table class="usage-table usage-model-table">
          <thead>
            <tr>
              <th
                v-for="c in modelColumns"
                :key="c.key"
                :class="['col-' + c.key, { number: c.number }]"
              >
                <button
                  class="plain usage-sort"
                  :aria-label="'按' + c.label + '排序'"
                  @click="sortBy(c.key)"
                >
                  {{ c.label }}<span aria-hidden="true">{{ arrow(c.key) }}</span>
                </button>
              </th>
            </tr>
          </thead>
          <tbody>
            <tr v-for="m in sortedModels" :key="m.model">
              <td class="col-model">
                <b class="usage-model" :title="m.model">{{ m.model }}</b>
              </td>
              <td class="number col-calls">{{ num(m.calls) }}</td>
              <td class="number col-input">{{ metricCell(m.input) }}</td>
              <td class="number col-cacheRead">{{ metricCell(m.cacheRead) }}</td>
              <td class="number col-cacheWrite">{{ metricCell(m.cacheWrite) }}</td>
              <td class="number col-output">{{ metricCell(m.output) }}</td>
              <td class="number col-allowance">{{ money(m.allowance) }}</td>
            </tr>
            <tr v-if="!sortedModels.length">
              <td colspan="7" class="empty">
                {{ loading ? "正在载入…" : "此时间段内没有模型用量。" }}
              </td>
            </tr>
          </tbody>
        </table>
      </div>
    </section>

    <section class="usage-section">
      <div class="usage-section-head">
        <div>
          <h2>
            成员用量
            <small class="usage-tag"
              >{{ members.length }} 位成员 ·
              {{ modes[team.mode] || team.mode }}</small
            >
          </h2>
          <p>所选范围内各成员的消耗汇总，成员之间可见；金额按 10 刀 Go 订阅消耗额度计算。</p>
        </div>
      </div>
      <div class="usage-table-wrap">
        <table class="usage-table usage-member-table">
          <thead>
            <tr>
              <th class="col-member">成员</th>
              <th class="col-share">分配</th>
              <th class="number col-requests">请求</th>
              <th class="number col-tokens">Tokens</th>
              <th class="number col-allowance">消耗额度</th>
              <th class="number col-ratio">占车队</th>
              <th class="number col-action">操作</th>
            </tr>
          </thead>
          <tbody>
            <tr v-for="m in usage?.members ?? []" :key="m.id">
              <td class="col-member">
                <div class="row">
                  <i class="avatar">{{ m.name.slice(0, 1) }}</i
                  ><b class="clip">{{ m.name }}</b
                  ><small v-if="m.id === me.id">我</small
                  ><small v-if="m.id === team.owner" class="badge">车主</small>
                </div>
              </td>
              <td class="col-share">{{ allocated(m.id) }}</td>
              <td class="number col-requests">{{ num(m.calls) }}</td>
              <td class="number col-tokens">
                {{ m.tokens ? compact(m.tokens) : "—" }}
              </td>
              <td class="number col-allowance">{{ money(m.allowance) }}</td>
              <td class="number col-ratio">{{ memberShare(m) }}</td>
              <td class="number col-action">
                <button
                  type="button"
                  v-if="usage?.owner || m.id === me.id"
                  class="row-action"
                  @click="$emit('person', m.id)"
                >
                  请求
                </button>
              </td>
            </tr>
            <tr v-if="!(usage?.members.length)">
              <td colspan="7" class="empty">
                {{ loading ? "正在载入…" : "暂无成员。" }}
              </td>
            </tr>
          </tbody>
        </table>
      </div>
    </section>

    <section class="usage-section">
      <div class="usage-section-head">
        <div>
          <h2>请求日志</h2>
          <p>
            {{
              usage?.owner
                ? "所选范围内的全队详细请求活动。"
                : "所选范围内你的详细请求活动。"
            }}
          </p>
        </div>
        <button class="plain usage-link" @click="$emit('go', 'requests')">
          查看全部<ChevronRight />
        </button>
      </div>
      <div class="usage-table-wrap">
        <table class="usage-table usage-request-table">
          <thead>
            <tr>
              <th class="col-time">时间</th>
              <th class="col-status">状态</th>
              <th class="col-model">模型</th>
              <th v-if="usage?.owner" class="col-member">成员</th>
              <th class="number col-duration">耗时</th>
              <th class="number col-allowance">消耗额度</th>
            </tr>
          </thead>
          <tbody>
            <tr
              v-for="r in usage?.requests ?? []"
              :key="r.id"
              class="clickable"
              tabindex="0"
              :aria-label="'查看请求 ' + r.id"
              @click="$emit('detail', r)"
              @keydown.enter.prevent="$emit('detail', r)"
              @keydown.space.prevent="$emit('detail', r)"
            >
              <td class="time col-time">
                <span class="time-date">{{ day(r.at) }}, </span
                >{{ timeOf(r.at) }}
              </td>
              <td class="col-status">
                <span
                  class="status"
                  :class="
                    r.state === 'running' ? 'cancelled' : status(r.code)
                  "
                  >{{ codeLabel(r) }}<i>{{ brief[r.code] }}</i></span
                >
                <small
                  v-if="r.code >= 400 || r.state === 'unknown'"
                  class="clip"
                  >{{
                    r.code === 429
                      ? "已达到速率限制"
                      : names[r.code] || "计量待核对"
                  }}</small
                >
              </td>
              <td class="col-model">
                <div class="row">
                  <ModelIcon :model="r.model" />
                  <span class="clip" :title="r.model">{{ r.model }}</span>
                </div>
              </td>
              <td v-if="usage?.owner" class="col-member">
                <div class="row">
                  <i class="avatar">{{ r.name.slice(0, 1) }}</i
                  ><span class="clip">{{ r.name }}</span>
                </div>
              </td>
              <td class="number col-duration">
                {{ r.ms ? seconds(r.ms) : "—" }}
              </td>
              <td class="number col-allowance">
                {{ r.state === "ok" ? moneyFine(r.allowance) : "—" }}
              </td>
            </tr>
            <tr v-if="!(usage?.requests.length)">
              <td :colspan="usage?.owner ? 6 : 5" class="empty">
                {{ loading ? "正在载入…" : "此时间段内没有请求。" }}
              </td>
            </tr>
          </tbody>
        </table>
      </div>
    </section>
  </div>
</template>
