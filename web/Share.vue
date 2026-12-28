<script setup lang="ts">
import { computed } from "vue";
import MemberChart from "./MemberChart.vue";
import {
  type Dashboard,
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
</script>

<template>
  <div class="content crew-page share-page">
    <div class="log-heading crew-heading">
      <div>
        <h1>我的份额</h1>
        <p>{{ team.name }} · {{ mine ? "车主" : "成员" }}</p>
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
        <p class="usage-stat-value text">{{ myShare }}</p>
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
          {{
            monthlyRemaining != null ? money(monthlyRemaining) : "仅统计"
          }}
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
        <section class="usage-card share-windows" aria-label="我的额度">
          <div class="usage-card-head">
            <h2>
              <span>我的额度</span>
              <small>{{ modes[team.mode] || team.mode }}</small>
            </h2>
            <button class="plain usage-link" @click="$emit('go', 'members')">
              分配详情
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
              <div class="usage-progress" v-if="limit(k) != null">
                <i
                  :class="{ danger: percent(k) >= 100 }"
                  :style="{ width: percent(k) + '%' }"
                ></i>
              </div>
              <span v-else class="usage-unlimited">未设上限</span>
              <p class="usage-meter-value">
                {{ money(used(k)) }}
                <template v-if="limit(k) != null">
                  / {{ money(limit(k)!) }}</template
                >
              </p>
            </div>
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
            <div
              v-for="[k, label] in windows"
              :key="k"
              class="usage-meter-row"
            >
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
  </div>
</template>
