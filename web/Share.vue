<script setup lang="ts">
import { computed, nextTick, onMounted, onUnmounted, ref, watch } from "vue";
import { ChevronDown, ChevronRight, ChevronUp, Globe } from "@lucide/vue";
import MemberChart from "./MemberChart.vue";
import MeterDrawer from "./MeterDrawer.vue";
import {
  type Dashboard,
  api,
  clock,
  compact,
  countdown,
  dateTime,
  duration,
  epoch,
  modes,
  money,
  num,
  planLabel,
  windows,
} from "./data";
import { catalog, loadCatalog, modelName } from "./models";
import {
  buildMeterDetail,
  type MeterDetail,
  type MeterDetailRow,
  quotaRows as buildQuotaRows,
  quotaScaleX,
  quotaTiers,
  quotaTicks,
  requestsText,
  usageText,
} from "./quota";

const props = defineProps<{
  data: Dashboard;
  preview: boolean;
  busy: boolean;
}>();
const emit = defineEmits<{
  save: [op: string, fields?: object, success?: string];
  confirm: [kind: string, id?: number];
  open: [kind: string];
  go: [page: string];
}>();

const team = computed(() => props.data.team!),
  me = computed(() => props.data.user),
  mine = computed(() => me.value.id === team.value.owner),
  members = computed(() => props.data.members ?? []),
  self = computed(
    () =>
      members.value.find((m) => m.id === me.value.id) ?? {
        id: me.value.id,
        name: me.value.name,
        weight: 1,
        used: 0,
        week: 0,
        rolling: 0,
        calls: 0,
        tokens: 0,
      },
  );
const pausedShort: Record<string, string> = {
  rolling: "5 小时",
  weekly: "每周",
  monthly: "每月",
};
const paused = computed(() =>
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
function fraction(id: number) {
  const custom = team.value.mode === "custom";
  const total = members.value.reduce(
    (sum, m) => sum + (custom ? m.weight : 1),
    0,
  );
  const own = members.value.find((m) => m.id === id);
  return total ? (custom ? (own?.weight ?? 1) : 1) / total : 0;
}
const pct = (n: number) => Number((n * 100).toFixed(1)) + "%";
const myShare = computed(() =>
  team.value.mode === "free" ? "不限" : pct(fraction(me.value.id)),
);
function used(k: string) {
  return k === "monthly"
    ? self.value.used
    : k === "weekly"
      ? self.value.week
      : self.value.rolling;
}
function limit(k: string) {
  if (!team.value.budget || team.value.mode === "free") return null;
  return Math.floor(
    team.value.budget *
      fraction(me.value.id) *
      (k === "weekly" ? 0.5 : k === "rolling" ? 0.2 : 1),
  );
}
function percent(k: string) {
  const cap = limit(k);
  return cap && cap > 0 ? Math.min(100, (used(k) / cap) * 100) : 0;
}
function percentInt(k: string) {
  return Math.min(100, Math.floor(percent(k)));
}
function limitBadge(k: string) {
  return limit(k) == null ? "未设上限" : "已用 " + percentInt(k) + "%";
}
const monthlyLimit = computed(() => limit("monthly")),
  monthlyUsed = computed(() => self.value.used),
  overMonthly = computed(
    () => monthlyLimit.value != null && monthlyUsed.value > monthlyLimit.value!,
  ),
  monthlyRemaining = computed(() =>
    monthlyLimit.value != null
      ? Math.max(0, monthlyLimit.value - monthlyUsed.value)
      : null,
  ),
  monthlyPercent = computed(() =>
    monthlyLimit.value != null
      ? Math.min(100, (monthlyUsed.value / monthlyLimit.value) * 100)
      : 0,
  );
function meterSub(k: string) {
  const m = team.value.meters[k];
  if (!m) return "等待同步";
  if (k === "rolling" && m.percent === 0) return "首次使用时开始";
  return countdown(epoch(m.resetsAt));
}

// Window detail drawer (official "每月详情" style).
const detailTitles: Record<string, string> = {
  rolling: "5 小时窗口详情",
  weekly: "每周详情",
  monthly: "每月详情",
};
const detailOpen = ref(false),
  detailTitle = ref(""),
  detailRows = ref<MeterDetailRow[]>([]),
  detailTotal = ref({ allowance: 0, tenths: 0 }),
  detailLoading = ref(false),
  detailError = ref("");
let detailSeq = 0;

function windowStart(k: string) {
  if (k === "monthly") return team.value.start;
  const m = team.value.meters[k];
  const reset = m
    ? epoch(m.resetsAt)
    : clock() + (k === "weekly" ? 7 * 86400 : 5 * 3600);
  return k === "weekly" ? reset - 7 * 86400 : reset - 5 * 3600;
}
function previewDetail(k: string): MeterDetail {
  const start = windowStart(k);
  const map = new Map<
    string,
    { model: string; requests: number; cost: number; allowance: number }
  >();
  for (const r of props.data.requests ?? []) {
    if (r.uid !== me.value.id || r.at < start) continue;
    let row = map.get(r.model);
    if (!row) {
      row = { model: r.model, requests: 0, cost: 0, allowance: 0 };
      map.set(r.model, row);
    }
    row.requests++;
    row.cost += r.price || 0;
    row.allowance += r.allowance || 0;
  }
  return buildMeterDetail([...map.values()], limit(k) ?? 0);
}
async function openDetail(k: string) {
  const seq = ++detailSeq;
  detailTitle.value = detailTitles[k] || "详情";
  detailRows.value = [];
  detailTotal.value = { allowance: 0, tenths: 0 };
  detailError.value = "";
  detailLoading.value = true;
  detailOpen.value = true;
  if (props.preview) {
    const res = previewDetail(k);
    if (seq !== detailSeq) return;
    detailRows.value = res.rows;
    detailTotal.value = res.total;
    detailLoading.value = false;
    return;
  }
  try {
    const res = (await api("meterDetail", {
      team: team.value.id,
      window: k,
    })) as MeterDetail;
    if (seq !== detailSeq) return;
    detailRows.value = res.rows ?? [];
    detailTotal.value = res.total ?? { allowance: 0, tenths: 0 };
  } catch (e) {
    if (seq !== detailSeq) return;
    detailError.value = (e as Error).message;
  } finally {
    if (seq === detailSeq) detailLoading.value = false;
  }
}
function closeDetail() {
  detailSeq++;
  detailOpen.value = false;
}

// Official "额度" model table (bottom of 我的份额 page).
const quotaAll = computed(() => buildQuotaRows(catalog.value));
const quotaPlan = computed<"go" | "go-plus">(() =>
  team.value.plan === "go-plus" ? "go-plus" : "go",
);
const myAllocation = computed(() =>
  team.value.mode === "free" ? null : fraction(me.value.id),
);
function shareUsageText(v: number | undefined) {
  if (myAllocation.value == null || v === undefined) return "—";
  if (!Number.isFinite(v)) return "∞";
  return (
    "US$" +
    (v * myAllocation.value).toLocaleString("en-US", {
      minimumFractionDigits: 1,
      maximumFractionDigits: 1,
    })
  );
}
const isDeepSeekModel = (r: { id: string; name: string }) =>
  /deepseek/i.test(r.name) || /deepseek/i.test(r.id);
const quotaRowsSorted = computed(() => {
  const p = quotaPlan.value;
  return quotaAll.value
    .filter((r) => r.limits[p])
    .slice()
    .sort((a, b) => {
      const ad = isDeepSeekModel(a),
        bd = isDeepSeekModel(b);
      if (ad !== bd) return ad ? -1 : 1;
      const ar = a.limits[p]?.requests,
        br = b.limits[p]?.requests;
      const av = ar === null || ar === undefined ? Infinity : ar;
      const bv = br === null || br === undefined ? Infinity : br;
      return av !== bv
        ? av - bv
        : a.name.localeCompare(b.name, "en", { numeric: true });
    });
});
const quotaExpanded = ref(false);
const quotaFeatured = computed(() => {
  const featured = quotaRowsSorted.value.filter((r) => r.featured);
  return featured.length ? featured : quotaRowsSorted.value.slice(0, 9);
});
const quotaVisibleRows = computed(() =>
  quotaExpanded.value ? quotaRowsSorted.value : quotaFeatured.value,
);
const quotaWrap = ref<HTMLElement | null>(null);
const quotaFadeLeft = ref(false);
const quotaFadeRight = ref(false);
function updateQuotaFade() {
  const el = quotaWrap.value;
  if (!el) return;
  quotaFadeLeft.value = el.scrollLeft > 1;
  quotaFadeRight.value = el.scrollLeft + el.clientWidth < el.scrollWidth - 1;
}
const quotaMax = computed(() => {
  const p = quotaPlan.value;
  let max = 1000;
  for (const r of quotaAll.value) {
    const q = r.limits[p]?.requests;
    if (typeof q === "number" && Number.isFinite(q) && q > max) max = q;
  }
  return max;
});
const quotaTickList = computed(() => quotaTicks(quotaMax.value));
const quotaX = (v: number | null | undefined) => quotaScaleX(v, quotaMax.value);

onMounted(() => {
  if (!props.preview && !catalog.value.length) loadCatalog(team.value.id);
  window.addEventListener("resize", updateQuotaFade);
  nextTick(updateQuotaFade);
});
onUnmounted(() => window.removeEventListener("resize", updateQuotaFade));
watch(
  [quotaRowsSorted, quotaExpanded],
  async () => {
    await nextTick();
    updateQuotaFade();
  },
  { flush: "post" },
);
</script>

<template>
  <div class="content crew-page share-page">
    <div class="log-heading crew-heading">
      <div>
        <h1>我的份额</h1>
        <p>查看个人额度分配、消耗进度与用量明细。</p>
      </div>
      <div class="tools" v-if="mine">
        <button class="dark" @click="$emit('go', 'subscription')">
          管理订阅
        </button>
      </div>
    </div>

    <div class="usage-stats member-stats">
      <div class="usage-stat">
        <p class="usage-stat-label">我的份额</p>
        <p class="usage-stat-value">{{ myShare }}</p>
        <p class="usage-stat-sub">
          {{ modes[team.mode] || team.mode }} · {{ members.length }} 人
        </p>
      </div>
      <div class="usage-stat">
        <p class="usage-stat-label">本月消耗额度</p>
        <p class="usage-stat-value">{{ money(monthlyUsed) }}</p>
        <p class="usage-stat-sub">
          {{
            monthlyLimit != null
              ? "个人月预算 " + money(monthlyLimit)
              : "未设个人上限"
          }}
        </p>
      </div>
      <div class="usage-stat">
        <p class="usage-stat-label">本月剩余</p>
        <p class="usage-stat-value" :class="{ red: overMonthly }">
          {{ monthlyRemaining != null ? money(monthlyRemaining) : "仅统计" }}
        </p>
        <p class="usage-stat-sub">
          {{
            overMonthly
              ? "已超出 " + money(monthlyUsed - (monthlyLimit ?? 0))
              : monthlyLimit != null
                ? "已用 " + Math.round(monthlyPercent) + "%"
                : "按消耗额度记录"
          }}
        </p>
      </div>
      <div class="usage-stat">
        <p class="usage-stat-label">本期请求</p>
        <p class="usage-stat-value">{{ num(self.calls) }}</p>
        <p class="usage-stat-sub">{{ compact(self.tokens) }} Tokens</p>
      </div>
    </div>

    <div class="share-layout">
      <div class="share-main">
        <section
          class="usage-card share-windows usage-limits"
          aria-label="我的额度"
        >
          <div class="limits-head">
            <div class="limits-title">
              <h2>我的额度</h2>
              <small>{{ modes[team.mode] || team.mode }}</small>
            </div>
            <button class="plain usage-link" @click="$emit('go', 'members')">
              分配详情
            </button>
          </div>
          <div
            v-for="[k, label] in windows"
            :key="k"
            class="limit-row"
            role="button"
            tabindex="0"
            aria-haspopup="dialog"
            :aria-label="label + '详情'"
            @click="openDetail(k)"
            @keydown.enter.prevent="openDetail(k)"
            @keydown.space.prevent="openDetail(k)"
          >
            <div class="limit-body">
              <div class="limit-top">
                <p class="limit-label">
                  <span class="limit-name">{{ label }}</span>
                  <span class="limit-badge">{{ limitBadge(k) }}</span>
                </p>
                <span
                  class="limit-reset"
                  :title="
                    team.meters[k]
                      ? dateTime(epoch(team.meters[k].resetsAt))
                      : undefined
                  "
                  >{{ meterSub(k) }}</span
                >
              </div>
              <div
                v-if="limit(k) != null"
                class="limit-progress"
                role="progressbar"
                :aria-label="label"
                :aria-valuenow="percentInt(k)"
                aria-valuemin="0"
                aria-valuemax="100"
                :aria-valuetext="'已用 ' + percentInt(k) + '%'"
              >
                <i
                  class="limit-fill"
                  :class="{ danger: percent(k) >= 100 }"
                  :style="{
                    flexGrow: Math.min(100, percent(k)),
                    flexBasis: 0,
                  }"
                ></i>
                <i
                  class="limit-remainder"
                  :style="{
                    flexGrow: Math.max(0, 100 - Math.min(100, percent(k))),
                    flexBasis: 0,
                  }"
                ></i>
              </div>
              <div v-else class="limit-progress">
                <i class="limit-remainder" style="flex: 1 1 0%"></i>
              </div>
            </div>
            <ChevronRight class="limit-chevron" :size="14" />
          </div>
          <div v-if="overMonthly" class="usage-alert" role="status">
            <span class="usage-alert-dot"></span>已达到个人月度预算上限。
          </div>
          <div v-else class="usage-card-foot">
            {{
              monthlyLimit != null
                ? "个人 5 小时预算为月预算的 20%，每周为 50%。"
                : "当前未设置个人预算，仅统计用量。"
            }}
          </div>
        </section>

        <section class="member-card chart-section">
          <div class="member-card-head">
            <div>
              <h2>
                我的消耗额度走势
                <small class="usage-tag">本周期</small>
              </h2>
            </div>
          </div>
          <div class="member-chart-body">
            <MemberChart
              :start="team.start"
              :end="clock()"
              :members="members"
              :daily="data.memberDaily ?? []"
              :selected="[me.id]"
            />
          </div>
        </section>

        <section
          v-if="quotaRowsSorted.length"
          class="quota-section"
          aria-label="Go 模型请求额度"
        >
          <div class="quota-head">
            <div class="quota-head-text">
              <h2>额度</h2>
              <p>
                每个模型都有各自的每月美元额度，且所有 Go
                模型共用相同的指标，因此使用一个模型会减少其他模型的可用额度。<br />下表中的「车队用量」和「你的份额」口径均为模型原价，实际拼车消耗额度请以用量中的「消耗额度」为准。
              </p>
            </div>
            <div class="quota-legend" role="list" aria-label="产品">
              <span
                role="listitem"
                class="quota-legend-item"
                :class="{ muted: quotaPlan !== 'go' }"
              >
                <i class="quota-swatch go" aria-hidden="true"></i>
                <span
                  >Go<span v-if="quotaPlan === 'go'" class="quota-plan-tag">
                    · 车队套餐</span
                  ></span
                >
              </span>
              <span
                role="listitem"
                class="quota-legend-item"
                :class="{ muted: quotaPlan !== 'go-plus' }"
              >
                <i class="quota-swatch plus" aria-hidden="true"></i>
                <span
                  >Go Plus<span
                    v-if="quotaPlan === 'go-plus'"
                    class="quota-plan-tag"
                  >
                    · 车队套餐</span
                  ></span
                >
              </span>
            </div>
          </div>
          <div
            ref="quotaWrap"
            class="quota-table-wrap"
            :class="{
              'fade-left': quotaFadeLeft,
              'fade-right': quotaFadeRight,
            }"
            @scroll="updateQuotaFade"
          >
            <table class="quota-table" aria-label="Go 模型用量">
              <colgroup>
                <col class="quota-col-model" />
                <col class="quota-col-bars" />
                <col class="quota-col-req" />
                <col class="quota-col-usage" />
                <col class="quota-col-share" />
              </colgroup>
              <thead>
                <tr>
                  <th>模型</th>
                  <th colspan="2">预估请求数 / 5 小时</th>
                  <th>车队用量</th>
                  <th>你的份额</th>
                </tr>
              </thead>
              <tbody>
                <tr v-for="row in quotaVisibleRows" :key="row.id">
                  <th scope="row">
                    <span class="quota-model">
                      <span translate="no">{{ row.name }}</span>
                      <span v-if="row.fresh" class="quota-new">新</span>
                      <Globe
                        v-if="row.regions"
                        class="quota-region"
                        :size="13"
                        :stroke-width="1.5"
                      />
                    </span>
                  </th>
                  <td class="quota-bars" aria-hidden="true">
                    <span
                      v-for="t in quotaTickList"
                      :key="t.value"
                      class="quota-grid"
                      :style="{ insetInlineStart: t.left + '%' }"
                    ></span>
                    <div class="quota-bar-group">
                      <div
                        v-for="tier in quotaTiers"
                        :key="tier"
                        class="quota-bar-line"
                        :class="{ dim: tier !== quotaPlan }"
                      >
                        <span
                          class="quota-bar-fill"
                          :class="tier"
                          :style="{
                            width: quotaX(row.limits[tier]?.requests) + '%',
                          }"
                        ></span>
                        <span class="quota-bar-track"></span>
                      </div>
                    </div>
                  </td>
                  <td class="quota-num">
                    <div class="quota-stack">
                      <span>{{ requestsText(row.limits.go?.requests) }}</span>
                      <span class="muted">{{
                        requestsText(row.limits["go-plus"]?.requests)
                      }}</span>
                    </div>
                  </td>
                  <td class="quota-num">
                    <div class="quota-stack">
                      <span>{{ usageText(row.limits.go?.monthly) }}</span>
                      <span class="muted">{{
                        usageText(row.limits["go-plus"]?.monthly)
                      }}</span>
                    </div>
                  </td>
                  <td class="quota-num">
                    <div class="quota-stack">
                      <span>{{ shareUsageText(row.limits.go?.monthly) }}</span>
                      <span class="muted">{{
                        shareUsageText(row.limits["go-plus"]?.monthly)
                      }}</span>
                    </div>
                  </td>
                </tr>
              </tbody>
              <tfoot aria-hidden="true">
                <tr>
                  <td></td>
                  <td class="quota-axis">
                    <div class="quota-axis-inner">
                      <span
                        v-for="t in quotaTickList"
                        :key="t.value"
                        :style="{ left: t.left + '%' }"
                        >{{ t.label }}</span
                      >
                    </div>
                  </td>
                  <td colspan="3"></td>
                </tr>
              </tfoot>
            </table>
          </div>
          <div class="quota-collapse">
            <button
              class="plain"
              type="button"
              @click="quotaExpanded = !quotaExpanded"
            >
              {{
                quotaExpanded
                  ? "收起"
                  : `查看全部 ${quotaRowsSorted.length} 个对话模型`
              }}
              <ChevronUp v-if="quotaExpanded" :size="14" />
              <ChevronDown v-else :size="14" />
            </button>
          </div>
        </section>
      </div>

      <div class="share-side">
        <section class="usage-card share-official" aria-label="车队官方额度">
          <div class="usage-card-head">
            <h2>
              <span>车队官方额度</span>
              <small>全队共享</small>
            </h2>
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
                :aria-label="label + ' 车队 Go 用量'"
                aria-valuemin="0"
                aria-valuemax="100"
                :aria-valuenow="team.meters[k]?.percent ?? 0"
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
            尚未绑定 Go / Go Plus 订阅。
          </div>
          <div v-else-if="team.synced" class="usage-card-foot">
            上次同步 · {{ dateTime(team.synced) }}
          </div>
        </section>

        <section class="member-card">
          <div class="member-card-head">
            <div>
              <h2>订阅管理</h2>
            </div>
            <button
              class="plain usage-link"
              @click="$emit('go', 'subscription')"
            >
              管理
            </button>
          </div>
          <div class="share-sub-body">
            <div class="share-row">
              <span>{{ planLabel(team.plan) }}</span>
              <b>{{ team.bound ? "已绑定" : "未绑定" }}</b>
            </div>
            <div class="share-row">
              <span>上次同步</span>
              <b>{{ team.synced ? dateTime(team.synced) : "—" }}</b>
            </div>
            <p v-if="!mine" class="policy-note">订阅由车主管理。</p>
            <p v-else-if="!team.bound" class="policy-note">
              绑定后全队成员共享官方额度。
            </p>
          </div>
        </section>

        <section class="member-card">
          <div class="member-card-head">
            <div>
              <h2>分配规则</h2>
            </div>
            <button class="plain usage-link" @click="$emit('go', 'members')">
              管理
            </button>
          </div>
          <div class="share-rules-body">
            <div class="share-row">
              <span>分配方式</span>
              <b>{{ modes[team.mode] || team.mode }}</b>
            </div>
            <div class="share-row" v-if="team.mode === 'custom'">
              <span>我的权重</span><b>{{ self.weight }}</b>
            </div>
            <div class="share-row">
              <span>车队月预算</span>
              <b>{{ team.budget > 0 ? money(team.budget) : "未设上限" }}</b>
            </div>
            <div class="share-row">
              <span>个人月预算</span>
              <b>{{
                monthlyLimit != null ? money(monthlyLimit) : "未设上限"
              }}</b>
            </div>
          </div>
        </section>
      </div>
    </div>

    <MeterDrawer
      :open="detailOpen"
      :title="detailTitle"
      :rows="detailRows"
      :total="detailTotal"
      :loading="detailLoading"
      :error="detailError"
      @close="closeDetail"
    />
  </div>
</template>
