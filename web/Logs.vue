<script setup lang="ts">
import {
  ref,
  nextTick,
  computed,
  onBeforeUnmount,
  watch,
  onMounted,
} from "vue";
import {
  ArrowDownWideNarrow,
  CalendarDays,
  Download,
  RotateCw,
  Search,
  X,
  Check,
  Plus,
  Info,
  ArrowRight,
} from "@lucide/vue";
import {
  type Dashboard,
  type Log,
  type Audit,
  type Bucket,
  dateTime,
  timeOf,
  day,
  clock,
  midnight,
  seconds,
  compact,
  modelPrice,
  quotaUsed,
  protocols,
  status,
} from "./data";
import {
  brief,
  downloadLogs,
  fetchPage,
  formatAudit,
  names,
  operations,
  outcomes,
} from "./logs";
import { catalog, modelName } from "./models";
import RequestDrawer from "./RequestDrawer.vue";
import Picker from "./Picker.vue";
import ErrorsChart from "./ErrorsChart.vue";
import ModelIcon from "./ModelIcon.vue";
const props = defineProps<{
  page: string;
  data: Dashboard;
  preview: boolean;
  person: number;
  target?: number;
  initial?: Log;
}>();
const emit = defineEmits<{
  copy: [s: string];
  select: [id: number];
  notice: [msg: string];
}>();
const isAudit = props.page === "audit",
  isErrors = props.page === "errors",
  mine = props.data.user.id === props.data.team?.owner;
const title = isAudit ? "审计" : isErrors ? "错误" : "请求";
const subtitle = isAudit
  ? "此工作区的所有配置变更，按时间从新到旧排列。日志保留 30 天。"
  : isErrors
    ? "按 HTTP 状态统计最近 30 天内的请求结果。"
    : (mine ? "此工作区的所有推理请求" : "你在此工作区的推理请求") +
      "，按时间从新到旧排列。日志保留 30 天。";
const person = ref(props.person),
  outcome = ref(""),
  httpCode = ref(0),
  model = ref(""),
  protocol = ref(""),
  query = ref(""),
  term = ref("");
const models = ref<string[]>([]);
const now = ref(clock());
const days = ref(
  isAudit
    ? 0
    : isErrors
      ? 30
      : props.initial && props.initial.at < midnight(clock(), -6)
        ? 30 * 86400
        : 7 * 86400,
);
const dateOptions = computed(() =>
  isErrors
    ? [1, 7, 14, 30].map((value) => ({
        value,
        label: value === 1 ? "今天" : "近 " + value + " 天",
      }))
    : isAudit
      ? [0, 1, 7, 14, 30].map((value) => ({
          value,
          label:
            value === 0
              ? "不限时间"
              : value === 1
                ? "今天"
                : "近 " + value + " 天",
        }))
      : [
          { value: 3600, label: "近 1 小时" },
          { value: 86400, label: "近 24 小时" },
          { value: 7 * 86400, label: "近 7 天" },
          { value: 30 * 86400, label: "近 30 天" },
        ],
);
const protocolOptions = [
  { value: "", label: "推理" },
  ...Object.entries(protocols).map(([value, label]) => ({ value, label })),
];
const statusOptions = [
  ...(isAudit
    ? Object.entries(operations).map(([value, label]) => ({ value, label }))
    : outcomes),
];
const people = computed(() => [
  { id: 0, name: "全部成员" },
  ...props.data.members,
]);
const filtersOn = computed(
  () =>
    Number(!!person.value) +
    Number(!!outcome.value) +
    Number(!!httpCode.value) +
    Number(!!model.value) +
    Number(!!term.value && !isAudit),
);
const today = ref(midnight(now.value));
const filters = computed(() => ({
  team: props.data.team!.id,
  action: props.page,
  person: person.value,
  outcome: outcome.value,
  code: httpCode.value,
  model: model.value,
  protocol: protocol.value,
  name: term.value,
  from:
    isErrors || isAudit
      ? days.value
        ? midnight(today.value, 1 - days.value)
        : 0
      : days.value
        ? now.value - days.value
        : 0,
  offset: -new Date().getTimezoneOffset() * 60,
}));
const demo = props.preview ? props.data : undefined;
const rows = ref<(Audit | Log)[]>([]),
  buckets = ref<Bucket[]>([]),
  busy = ref(false),
  more = ref(false),
  exporting = ref(false),
  error = ref("");
const requests = computed(() => rows.value as Log[]);
const events = computed(() => (rows.value as Audit[]).map(formatAudit));
const field = ref<HTMLElement>(),
  view = ref(false);
const search = ref<HTMLInputElement>();
const httpStatusOptions = [
  { value: 400, label: "请求错误" },
  { value: 402, label: "需要付款" },
  { value: 429, label: "请求限流" },
  { value: 500, label: "服务器错误" },
  { value: 502, label: "网关错误" },
  { value: 200, label: "" },
];
const modelOptions = computed(() =>
  models.value.map((value) => {
    const info = catalog.value.find((m) => m.id === value);
    return { value, label: info?.name || value };
  }),
);
const filterBar = ref<HTMLElement>(),
  menuStyle = ref<Record<string, string>>({});
function toggleView(e?: MouseEvent) {
  if (view.value) {
    view.value = false;
    return;
  }
  if (e) {
    const rect = (e.currentTarget as HTMLElement).getBoundingClientRect();
    const width = Math.min(260, Math.max(180, innerWidth - 16));
    const left = Math.max(8, Math.min(innerWidth - width - 8, rect.left));
    menuStyle.value = {
      position: "fixed",
      left: left + "px",
      top: rect.bottom + 5 + "px",
      right: "auto",
      bottom: "auto",
      width: width + "px",
    };
  }
  view.value = true;
  nextTick(() => search.value?.focus({ preventScroll: true }));
}
function selectOutcome(key: string) {
  outcome.value = outcome.value === key ? "" : key;
  httpCode.value = 0;
  view.value = false;
}
function selectCode(code: number) {
  httpCode.value = httpCode.value === code ? 0 : code;
  outcome.value = "";
  view.value = false;
}
function selectModel(value: string) {
  model.value = model.value === value ? "" : value;
  view.value = false;
}
const focus = ref<Log | undefined>(props.initial);
const idx = computed(() =>
  requests.value.findIndex((r) => r.id === focus.value?.id),
);
let sequence = 0,
  searchTimer = 0;
const cancel = new AbortController();
function dismiss(e: Event) {
  if (
    view.value &&
    !field.value?.contains(e.target as Node) &&
    !filterBar.value?.contains(e.target as Node)
  )
    view.value = false;
}
function reset() {
  query.value = term.value = outcome.value = "";
  person.value = 0;
  httpCode.value = 0;
  model.value = "";
  view.value = false;
}
const activeFilters = computed(() => {
  const out: {
    key: string;
    label: string;
    value: string;
    remove: () => void;
  }[] = [];
  if (!isErrors && outcome.value) {
    const item = statusOptions.find((o) => o.value === outcome.value);
    out.push({
      key: "outcome",
      label: isAudit ? "操作" : "状态",
      value: item?.label ?? outcome.value,
      remove: () => (outcome.value = ""),
    });
  }
  if (!isErrors && !isAudit && httpCode.value) {
    const item = httpStatusOptions.find((o) => o.value === httpCode.value);
    out.push({
      key: "code",
      label: "HTTP 状态",
      value: item
        ? `${item.value}${item.label ? " " + item.label : ""}`
        : String(httpCode.value),
      remove: () => (httpCode.value = 0),
    });
  }
  if (!isErrors && !isAudit && model.value) {
    out.push({
      key: "model",
      label: "模型",
      value: modelName(model.value),
      remove: () => (model.value = ""),
    });
  }
  if (person.value) {
    const p = people.value.find((x) => x.id === person.value);
    if (p)
      out.push({
        key: "person",
        label: "成员",
        value: p.name,
        remove: () => (person.value = 0),
      });
  }
  if (term.value) {
    out.push({
      key: "term",
      label: "搜索",
      value: term.value,
      remove: () => {
        term.value = "";
        query.value = "";
      },
    });
  }
  return out;
});
const rangeLabel = computed(
  () => dateOptions.value.find((o) => o.value === days.value)?.label ?? "",
);
const emptySubtitle = computed(
  () =>
    (isAudit && days.value === 0 ? "所选时间内" : `“${rangeLabel.value}”内`) +
    "没有匹配的结果。",
);
async function refresh(append = false) {
  const seq = ++sequence;
  busy.value = true;
  error.value = "";
  try {
    const result = await fetchPage(
      demo,
      filters.value,
      append ? rows.value.at(-1)?.id : 0,
    );
    if (seq !== sequence) return;
    rows.value = [...(append ? rows.value : []), ...(result.rows ?? [])];
    more.value = !!result.more;
    buckets.value = result.buckets ?? [];
    models.value = result.models ?? [];
    if (props.target && !isAudit && !isErrors) {
      const id = props.target;
      const found = requests.value.find((r) => r.id === id);
      if (found) focus.value = found;
      else if (!focus.value || focus.value.id !== id) {
        const log = await fetchPage(
          demo,
          {
            ...filters.value,
            from: 0,
            person: 0,
            outcome: "",
            code: 0,
            protocol: "",
            name: "",
          },
          0,
          id,
        );
        if (seq !== sequence || id !== props.target) return;
        focus.value = log.rows?.[0] as Log | undefined;
        if (!focus.value) {
          emit("notice", "未找到此请求或无权查看");
          emit("select", 0);
        }
      }
    }
  } catch (e) {
    if (seq === sequence) error.value = (e as Error).message;
  } finally {
    if (seq === sequence) busy.value = false;
  }
}
function choose(r?: Log) {
  view.value = false;
  focus.value = r;
  emit("select", r?.id ?? 0);
}
async function download() {
  exporting.value = true;
  try {
    await downloadLogs(demo, filters.value, cancel.signal);
  } catch (e) {
    emit("notice", (e as Error).message);
  } finally {
    exporting.value = false;
  }
}
function manualRefresh() {
  view.value = false;
  now.value = clock();
  today.value = midnight(now.value);
  refresh();
}
watch(query, (q) => {
  clearTimeout(searchTimer);
  searchTimer = window.setTimeout(() => (term.value = q.trim()), 180);
});
watch(
  filters,
  () => {
    rows.value = [];
    more.value = false;
    buckets.value = [];
    refresh();
  },
  { immediate: true },
);
watch(
  () => props.target,
  (id) => {
    if (!id) focus.value = undefined;
    else if (focus.value?.id !== id) refresh();
  },
);
watch(
  () => props.data,
  () => {
    if (!busy.value && !focus.value && !view.value && rows.value.length <= 250)
      manualRefresh();
  },
);
onMounted(() => document.addEventListener("pointerdown", dismiss));
onBeforeUnmount(() => {
  sequence++;
  cancel.abort();
  clearTimeout(searchTimer);
  document.removeEventListener("pointerdown", dismiss);
});
</script>
<template>
  <div class="content log-page">
    <div class="log-heading">
      <div>
        <h1>{{ title }}</h1>
        <p>{{ subtitle }}</p>
      </div>
      <div class="tools">
        <div v-if="isAudit" class="searchbox">
          <Search /><input
            type="search"
            v-model="query"
            placeholder="搜索成员和资源"
            aria-label="搜索成员和资源"
            maxlength="100"
          />
        </div>
        <Picker
          v-if="!isAudit && !isErrors"
          v-model="protocol"
          :options="protocolOptions"
          label="推理协议"
          compact
        />
        <div class="view-anchor" ref="field" @keydown.esc.stop="view = false">
          <button @click="toggleView" :aria-expanded="view">
            <ArrowDownWideNarrow />视图
          </button>
          <div v-if="view" class="view-menu filter-menu" :style="menuStyle">
            <div v-if="!isAudit && !isErrors" class="searchbox">
              <Search /><input
                ref="search"
                type="search"
                v-model="query"
                maxlength="100"
                placeholder="状态、模型、成员…"
                aria-label="搜索请求"
                @keydown.enter="view = false"
              />
            </div>
            <div v-if="filtersOn || isAudit || isErrors" class="row">
              <button class="plain" @click="reset">重置筛选</button>
              <button
                class="plain square right"
                aria-label="关闭筛选"
                @click="view = false"
              >
                <X />
              </button>
            </div>
            <template v-if="!isErrors">
              <small>{{ isAudit ? "操作" : "请求状态" }}</small>
              <button
                class="plain"
                v-for="o in statusOptions"
                :key="o.value"
                @click="selectOutcome(o.value)"
              >
                <span
                  class="status"
                  :class="o.value"
                  v-if="o.value && o.value !== 'unknown'"
                ></span
                >{{ o.label }}<Check v-if="outcome === o.value" class="right" />
              </button>
            </template>
            <template v-if="!isErrors && !isAudit">
              <small>HTTP 状态</small>
              <button
                class="plain"
                v-for="o in httpStatusOptions"
                :key="o.value"
                @click="selectCode(o.value)"
              >
                {{ o.value }} {{ o.label
                }}<Check v-if="httpCode === o.value" class="right" />
              </button>
              <template v-if="modelOptions.length">
                <small>模型</small>
                <button
                  class="plain view-option model-option"
                  v-for="m in modelOptions"
                  :key="m.value"
                  @click="selectModel(m.value)"
                >
                  <ModelIcon :model="m.value" />
                  <span class="clip">{{ m.label }}</span>
                  <Check v-if="model === m.value" class="right" />
                </button>
              </template>
            </template>
            <small>成员</small>
            <button
              class="plain"
              v-for="p in mine || isAudit ? people : [data.user]"
              :key="p.id"
              @click="
                person = p.id;
                view = false;
              "
            >
              <span class="clip">{{ p.name }}</span><Check
                v-if="p.id === person || (!mine && !isAudit)"
                class="right"
              />
            </button>
          </div>
        </div>
        <Picker
          v-model="days"
          :options="dateOptions"
          label="时间范围"
          compact
          hide-chevron
          ><CalendarDays
        /></Picker>
        <button
          v-if="!isErrors"
          :disabled="busy || exporting || !rows.length"
          @click="download"
        >
          <Download />{{ exporting ? "导出中" : "导出" }}
        </button>
        <button
          class="refresh"
          aria-label="刷新"
          title="刷新"
          @click="manualRefresh"
          :disabled="busy"
        >
          <RotateCw :class="{ spin: busy }" />
        </button>
      </div>
    </div>
    <div v-if="activeFilters.length" class="filter-bar" ref="filterBar">
      <div class="filter-chips">
        <span v-for="f in activeFilters" :key="f.key" class="filter-pair">
          <span class="filter-pill filter-label">{{ f.label }}</span>
          <button
            type="button"
            class="filter-pill filter-value"
            :aria-label="'移除筛选：' + f.label"
            :title="'移除筛选：' + f.label"
            @click="f.remove()"
          >
            {{ f.value }}
          </button>
        </span>
        <button
          type="button"
          class="plain filter-add"
          aria-label="添加筛选"
          title="添加筛选"
          :aria-expanded="view"
          @click="toggleView"
        >
          <Plus />
        </button>
      </div>
      <button
        v-if="activeFilters.length"
        type="button"
        class="plain filter-clear"
        @click="reset"
      >
        清除
      </button>
    </div>
    <p v-if="error" role="alert" class="red">{{ error }}</p>
    <ErrorsChart
      v-if="isErrors"
      :days="days"
      :from="filters.from"
      :buckets="buckets"
    />
    <div class="log-frame" v-else :aria-busy="busy">
      <div v-if="!rows.length" class="log-empty">
        <template v-if="busy">
          <p class="empty-sub">正在载入…</p>
        </template>
        <template v-else-if="error">
          <p class="empty-sub">载入失败</p>
        </template>
        <template v-else>
          <Info />
          <b>{{ isAudit ? "没有匹配的记录" : "没有匹配的请求" }}</b>
          <p>{{ emptySubtitle }}</p>
          <button
            v-if="activeFilters.length"
            type="button"
            class="plain empty-clear"
            @click="reset"
          >
            清除筛选
          </button>
        </template>
      </div>
      <template v-else>
      <table v-if="isAudit" class="log-table audit-table">
        <colgroup>
          <col style="width: 124px" />
          <col style="width: 80px" />
          <col />
          <col />
          <col />
        </colgroup>
        <thead>
          <tr>
            <th>时间</th>
            <th>操作</th>
            <th>资源</th>
            <th>变更</th>
            <th>修改人</th>
          </tr>
        </thead>
        <tbody>
          <tr v-for="a in events" :key="a.id">
            <td class="time">{{ dateTime(a.at) }}</td>
            <td>
              <span class="status" :class="a.operation">{{
                operations[a.operation]
              }}</span>
            </td>
            <td>
              <div class="clip" :title="a.resource">{{ a.resource }}</div>
              <small>{{ a.kind }}</small>
            </td>
            <td :title="a.changes" class="change">
              <div class="row">
                <span class="clip">{{
                  a.changes.split(" → ")[0]
                }}</span><template v-if="a.changes.includes(' → ')"
                  ><ArrowRight /><span class="clip">{{
                    a.changes.split(" → ")[1]
                  }}</span></template
                >
              </div>
            </td>
            <td>
              <div class="row">
                <i class="avatar">{{ a.name[0] }}</i><span class="clip">{{
                  a.name
                }}</span>
              </div>
            </td>
          </tr>
        </tbody>
      </table>
      <table v-else class="log-table request-table">
        <colgroup>
          <col style="width: 148px" />
          <col style="width: 120px" />
          <col />
          <col />
          <col style="width: 105px" />
          <col style="width: 85px" />
          <col style="width: 132px" />
          <col style="width: 112px" />
        </colgroup>
        <thead>
          <tr>
            <th>时间</th>
            <th>状态</th>
            <th>模型</th>
            <th>用户</th>
            <th class="number" title="首个 Token 耗时">首个 Token</th>
            <th class="number">Tokens</th>
            <th class="number" title="模型原价（与官方控制台「费用」一致）">模型原价</th>
            <th class="number" title="Go 订阅价口径：官方已用额度 ÷ 6（Go 完整月度额度 $10）">消耗额度</th>
          </tr>
        </thead>
        <tbody>
          <tr
            v-for="r in requests"
            :key="r.id"
            tabindex="0"
            class="clickable"
            :aria-label="'查看请求 ' + r.id"
            @click="choose(r)"
            @keydown.enter.prevent="choose(r)"
            @keydown.space.prevent="choose(r)"
          >
            <td class="time">
              <span>{{ day(r.at) }}<i>, </i></span>{{ timeOf(r.at) }}
            </td>
            <td>
              <span
                class="status"
                :class="r.state === 'running' ? 'cancelled' : status(r.code)"
                >{{
                  r.code === 499
                    ? "已取消"
                    : r.code || (r.state === "running" ? "进行中" : "待核对")
                }}
                <i>{{ brief[r.code] }}</i></span
              >
              <small
                class="clip"
                v-if="r.code >= 400 || r.state === 'unknown'"
                >{{
                  r.code === 429
                    ? "已达到速率限制"
                    : names[r.code] || "计量待核对"
                }}</small
              >
            </td>
            <td>
              <div class="row">
                <ModelIcon :model="r.model" />
                <div class="clip" :title="modelName(r.model)">
                  {{ modelName(r.model) }}<small class="provider">OpenCode</small
                  ><small class="compact-user">{{ r.name }}</small>
                </div>
              </div>
            </td>
            <td>
              <div class="row">
                <i class="avatar">{{ r.name[0] }}</i><span class="clip">{{
                  r.name
                }}</span>
              </div>
            </td>
            <td class="number">{{ seconds(r.ttft) }}</td>
            <td class="number" :title="String(r.tokens)">
              {{ r.tokens ? compact(r.tokens) : "—" }}
            </td>
            <td class="number">{{ modelPrice(r) }}</td>
            <td class="number">{{ quotaUsed(r) }}</td>
          </tr>
        </tbody>
      </table>
      <div class="log-footer">
        {{ rows.length }} {{ isAudit ? "项变更" : "条请求"
        }}<button
          v-if="more"
          class="right"
          :disabled="busy"
          @click="refresh(true)"
        >
          {{ busy ? "加载中…" : "加载更多" }}
        </button>
      </div>
      </template>
    </div>
    <RequestDrawer
      v-if="focus"
      :row="focus"
      :prev="idx > 0 ? requests[idx - 1] : undefined"
      :next="idx >= 0 ? requests[idx + 1] : undefined"
      @copy="$emit('copy', $event)"
      @open="choose"
      @close="choose()"
    />
  </div>
</template>
