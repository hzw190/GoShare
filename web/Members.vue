<script setup lang="ts">
import {
  computed,
  onMounted,
  onUnmounted,
  ref,
  watch,
} from "vue";
import { ArrowDownWideNarrow, ChevronRight, UserPlus } from "@lucide/vue";
import MemberChart from "./MemberChart.vue";
import {
  type Dashboard,
  clock,
  compact,
  memberColor,
  modes,
  money,
  num,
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
  go: [page: string];
  person: [id: number];
}>();

const team = computed(() => props.data.team!),
  me = computed(() => props.data.user),
  mine = computed(() => me.value.id === team.value.owner),
  members = computed(() => props.data.members ?? []),
  self = computed(() => members.value.find((m) => m.id === me.value.id));
const mode = ref(team.value.mode || "equal"),
  budget = ref((team.value.budget ?? 0) / 1e9),
  weights = ref<Record<number, number>>({});
function reset() {
  mode.value = team.value.mode || "equal";
  budget.value = (team.value.budget ?? 0) / 1e9;
  weights.value = Object.fromEntries(
    members.value.map((m) => [m.id, m.weight]),
  );
}
watch(
  () =>
    [
      team.value.id,
      team.value.mode,
      team.value.budget,
      members.value.map((m) => m.id + ":" + m.weight).join(","),
    ].join("|"),
  reset,
  { immediate: true },
);
function weight(id: number) {
  return mode.value === "custom" ? (weights.value[id] ?? 1) : 1;
}
function fraction(id: number) {
  const total = members.value.reduce((sum, m) => sum + weight(m.id), 0);
  return total ? weight(id) / total : 0;
}
function savedFraction(id: number) {
  const custom = team.value.mode === "custom";
  const total = members.value.reduce(
    (sum, m) => sum + (custom ? m.weight : 1),
    0,
  );
  const own = members.value.find((m) => m.id === id);
  return total ? (custom ? (own?.weight ?? 1) : 1) / total : 0;
}
const pct = (n: number) => Number((n * 100).toFixed(1)) + "%";
function allocated(id: number) {
  return mode.value === "free" ? "不限" : pct(fraction(id));
}
const savedShare = computed(() =>
  team.value.mode === "free" ? "不限" : pct(savedFraction(me.value.id)),
);
const used = computed(() => props.data.summary.used),
  hasBudget = computed(
    () => team.value.budget > 0 && team.value.mode !== "free",
  ),
  overBudget = computed(() => hasBudget.value && used.value > team.value.budget),
  remaining = computed(() => Math.max(0, team.value.budget - used.value));
const selfUsed = (k: string) =>
  k === "monthly"
    ? (self.value?.used ?? 0)
    : k === "weekly"
      ? (self.value?.week ?? 0)
      : (self.value?.rolling ?? 0);
function selfLimit(k: string) {
  if (!team.value.budget || mode.value === "free") return null;
  return Math.floor(
    team.value.budget *
      fraction(me.value.id) *
      (k === "weekly" ? 0.5 : k === "rolling" ? 0.2 : 1),
  );
}
function selfPercent(k: string) {
  const limit = selfLimit(k);
  return limit && limit > 0 ? Math.min(100, (selfUsed(k) / limit) * 100) : 0;
}
const policyError = ref("");
watch([mode, budget, weights], () => (policyError.value = ""), { deep: true });
function savePolicy() {
  policyError.value = "";
  if (mode.value !== "free") {
    const b = Number(budget.value);
    if (!Number.isFinite(b) || b < 0 || b > 1000000) {
      policyError.value = "请输入 0 至 1000000 的月度预算";
      return;
    }
  }
  if (mode.value === "custom") {
    for (const m of members.value) {
      const w = Number(weights.value[m.id]);
      if (!Number.isInteger(w) || w < 1 || w > 10000) {
        policyError.value = "请为每位成员填写 1 至 10000 的整数权重";
        return;
      }
    }
  }
  emit(
    "save",
    "policy",
    {
      mode: mode.value,
      budget: Math.round(Number(budget.value) * 1e9),
      weights: weights.value,
    },
    "已更新额度分配",
  );
}

const selected = ref<number[]>(members.value.map((m) => m.id)),
  viewOpen = ref(false),
  viewField = ref<HTMLElement>();
watch(
  () => members.value.map((m) => m.id).join(","),
  (next, prev) => {
    const ids = members.value.map((m) => m.id);
    const prevIds = prev ? prev.split(",").map(Number) : [];
    if (prev && selected.value.length >= prevIds.length) selected.value = ids;
    else selected.value = selected.value.filter((id) => ids.includes(id));
  },
);
watch(
  () => team.value.id,
  () => {
    selected.value = members.value.map((m) => m.id);
  },
);
function toggleMember(id: number) {
  selected.value = selected.value.includes(id)
    ? selected.value.filter((x) => x !== id)
    : [...selected.value, id];
}
function selectAll() {
  selected.value =
    selected.value.length === members.value.length
      ? []
      : members.value.map((m) => m.id);
}
function dismissView(e: Event) {
  if (viewOpen.value && !viewField.value?.contains(e.target as Node))
    viewOpen.value = false;
}
function closeOnEsc(e: KeyboardEvent) {
  if (e.key === "Escape") viewOpen.value = false;
}
onMounted(() => {
  document.addEventListener("pointerdown", dismissView);
  window.addEventListener("keydown", closeOnEsc);
});
onUnmounted(() => {
  document.removeEventListener("pointerdown", dismissView);
  window.removeEventListener("keydown", closeOnEsc);
});
</script>

<template>
  <div class="content crew-page members-page">
    <div class="log-heading crew-heading">
      <div>
        <h1>成员</h1>
        <p>管理成员、消耗额度与额度分配。</p>
      </div>
      <div class="tools">
        <button
          class="dark"
          v-if="mine"
          :disabled="busy"
          @click="$emit('go', 'invite')"
        >
          <UserPlus />邀请成员
        </button>
        <button
          v-else
          class="red"
          :disabled="busy"
          @click="$emit('confirm', 'leave')"
        >
          退出车队
        </button>
      </div>
    </div>

    <div class="usage-stats member-stats">
      <div class="usage-stat">
        <p class="usage-stat-label">成员席位</p>
        <p class="usage-stat-value">{{ members.length }}</p>
        <p class="usage-stat-sub">成员数量不限</p>
      </div>
      <div class="usage-stat">
        <p class="usage-stat-label">本地月预算</p>
        <p class="usage-stat-value" :class="{ text: !hasBudget }">
          {{ hasBudget ? money(team.budget) : "未设上限" }}
        </p>
        <p class="usage-stat-sub">
          {{
            hasBudget
              ? overBudget
                ? "已超出 " + money(used - team.budget)
                : "剩余 " + money(remaining)
              : "仅统计用量"
          }}
        </p>
      </div>
      <div class="usage-stat">
        <p class="usage-stat-label">本期消耗额度</p>
        <p class="usage-stat-value">{{ money(used) }}</p>
        <p class="usage-stat-sub">
          {{ compact(props.data.summary.tokens) }} Tokens
        </p>
      </div>
      <div class="usage-stat">
        <p class="usage-stat-label">分配方式</p>
        <p class="usage-stat-value text">
          {{ modes[team.mode] || team.mode }}
        </p>
        <p class="usage-stat-sub">我的份额 {{ savedShare }}</p>
      </div>
    </div>

    <section class="member-card chart-section">
      <div class="member-card-head">
        <div>
          <h2>
            消耗额度
            <small class="usage-tag">本周期</small>
          </h2>
        </div>
        <div class="view-anchor" ref="viewField">
          <button
            type="button"
            :aria-expanded="viewOpen"
            @click="viewOpen = !viewOpen"
          >
            <ArrowDownWideNarrow />视图<span
              v-if="selected.length !== members.length"
              class="badge"
              >{{ selected.length }}</span
            >
          </button>
          <div
            v-if="viewOpen"
            class="view-menu member-view-menu"
            @keydown.esc.stop="viewOpen = false"
          >
            <div class="row member-view-head">
              <span>显示成员</span>
              <button type="button" class="plain" @click="selectAll">
                {{
                  selected.length === members.length ? "清空" : "全选"
                }}
              </button>
            </div>
            <label
              v-for="(m, i) in members"
              :key="m.id"
              class="member-view-option"
            >
              <input
                type="checkbox"
                :checked="selected.includes(m.id)"
                @change="toggleMember(m.id)"
              />
              <i
                class="avatar"
                :style="{ background: memberColor(i), color: '#fff' }"
                >{{ m.name.slice(0, 1) }}</i
              >
              <span class="clip">{{ m.name }}</span>
              <small v-if="m.id === team.owner">车主</small>
            </label>
          </div>
        </div>
      </div>
      <div class="member-chart-body">
        <MemberChart
          :start="team.start"
          :end="clock()"
          :members="members"
          :daily="data.memberDaily ?? []"
          :selected="selected"
        />
      </div>
    </section>

    <div class="member-lower">
      <form
        class="member-card policy-card"
        novalidate
        @submit.prevent="savePolicy"
      >
        <div class="member-card-head">
          <div>
            <h2>额度分配</h2>
          </div>
          <span class="usage-tag">{{ modes[mode] || mode }}</span>
        </div>
        <div class="policy-body">
          <div class="policy-top">
            <div class="policy-field">
              <span class="policy-label">分配方式</span>
              <div
                class="usage-seg policy-seg"
                role="group"
                aria-label="分配方式"
              >
                <button
                  v-for="(label, value) in modes"
                  :key="value"
                  type="button"
                  :disabled="!mine"
                  :class="{ active: mode === value }"
                  :aria-pressed="mode === value"
                  @click="mode = value"
                >
                  {{ label }}
                </button>
              </div>
            </div>
            <label v-if="mode !== 'free'" class="policy-field policy-budget-field">
              <span class="policy-label">车队月度预算（美元）</span>
              <input
                type="number"
                min="0"
                max="1000000"
                step="0.000001"
                required
                :disabled="!mine"
                :aria-invalid="!!policyError"
                v-model.number="budget"
              />
            </label>
          </div>
          <div class="policy-table">
            <div class="policy-table-head">
              <span>成员</span>
              <span>权重</span>
              <span class="number">占比</span>
              <span class="number">月预算</span>
            </div>
            <div v-for="m in members" :key="m.id" class="policy-table-row">
              <div class="member-identity">
                <i class="avatar">{{ m.name.slice(0, 1) }}</i>
                <div class="clip">
                  <b>{{ m.name }}</b>
                  <small v-if="m.id === team.owner || m.id === me.id">
                    <span v-if="m.id === team.owner">车主</span>
                    <span v-if="m.id === me.id">我</span>
                  </small>
                </div>
              </div>
              <span class="policy-weight-cell">
                <input
                  v-if="mode === 'custom'"
                  class="weight"
                  type="number"
                  min="1"
                  max="10000"
                  required
                  :disabled="!mine"
                  :aria-invalid="!!policyError"
                  :aria-label="m.name + ' 权重'"
                  v-model.number="weights[m.id]"
                />
                <span v-else class="policy-muted">—</span>
              </span>
              <span class="number">{{ allocated(m.id) }}</span>
              <span class="number">{{
                team.budget > 0 && mode !== "free"
                  ? money(Math.floor(team.budget * fraction(m.id)))
                  : "—"
              }}</span>
            </div>
          </div>
          <div class="policy-footer">
            <p class="field-error" role="alert" v-if="policyError">
              {{ policyError }}
            </p>
            <p class="policy-note">
              5 小时与每周预算为月预算的 20% / 50%。
            </p>
            <button class="dark" v-if="mine" :disabled="busy">
              保存额度分配
            </button>
            <p v-else class="policy-note">仅车主可以修改。</p>
          </div>
        </div>
      </form>

      <section class="member-card quota-card" v-if="self">
        <div class="member-card-head">
          <div>
            <h2>我的额度</h2>
          </div>
          <span class="usage-tag">{{ allocated(me.id) }}</span>
        </div>
        <div class="quota-summary">
          <div>
            <p class="quota-big">{{ money(selfUsed("monthly")) }}</p>
            <p class="quota-sub">
              本月消耗 /
              {{
                selfLimit("monthly") != null
                  ? money(selfLimit("monthly")!)
                  : "未设个人上限"
              }}
            </p>
          </div>
          <span class="quota-percent">{{
            selfLimit("monthly") != null
              ? Math.round(selfPercent("monthly")) + "%"
              : "—"
          }}</span>
        </div>
        <div class="self-meters">
          <div v-for="[k, label] in windows" :key="k" class="self-meter">
            <div class="row">
              <b>{{ label }}</b>
              <span class="right"
                >{{ money(selfUsed(k)) }} /
                {{
                  selfLimit(k) != null
                    ? money(selfLimit(k)!)
                    : "未设个人上限"
                }}</span
              >
            </div>
            <div class="usage-progress" v-if="selfLimit(k) != null">
              <i
                :class="{ danger: selfPercent(k) >= 100 }"
                :style="{ width: selfPercent(k) + '%' }"
              ></i>
            </div>
          </div>
        </div>
      </section>
    </div>

    <section class="member-card members-main">
      <div class="member-card-head">
        <div>
          <h2>
            车队成员
            <small class="usage-tag">{{ members.length }} 位成员</small>
          </h2>
        </div>
        <button class="plain usage-link" @click="$emit('go', 'rules')">
          模型规则<ChevronRight />
        </button>
      </div>
      <div class="member-table-wrap">
        <table class="member-table">
          <thead>
            <tr>
              <th>成员</th>
              <th>分配</th>
              <th class="number">5 小时消耗</th>
              <th class="number">周消耗</th>
              <th class="number">月消耗</th>
              <th class="number">请求</th>
              <th class="number">Tokens</th>
              <th class="number">操作</th>
            </tr>
          </thead>
          <tbody>
            <tr v-for="m in members" :key="m.id">
              <td>
                <div class="member-identity">
                  <i class="avatar">{{ m.name.slice(0, 1) }}</i>
                  <div class="clip">
                    <b>{{ m.name }}</b>
                    <small v-if="m.id === team.owner || m.id === me.id">
                      <span v-if="m.id === team.owner">车主</span>
                      <span v-if="m.id === me.id">我</span>
                    </small>
                  </div>
                </div>
              </td>
              <td>{{ allocated(m.id) }}</td>
              <td class="number">{{ money(m.rolling) }}</td>
              <td class="number">{{ money(m.week) }}</td>
              <td class="number">{{ money(m.used) }}</td>
              <td class="number">{{ num(m.calls) }}</td>
              <td class="number">{{ compact(m.tokens) }}</td>
              <td class="number member-actions">
                <button
                  type="button"
                  class="row-action"
                  v-if="mine || m.id === me.id"
                  @click="$emit('person', m.id)"
                >
                  请求
                </button>
                <button
                  type="button"
                  class="row-action red"
                  v-if="mine && m.id !== me.id"
                  @click="$emit('confirm', 'remove', m.id)"
                >
                  移除
                </button>
              </td>
            </tr>
          </tbody>
        </table>
      </div>
    </section>
  </div>
</template>
