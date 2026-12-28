<script setup lang="ts">
import { computed } from "vue";
import {
  Check,
  ChevronRight,
  CircleAlert,
  KeyRound,
  RefreshCw,
} from "@lucide/vue";
import {
  type Dashboard,
  countdown,
  dateTime,
  duration,
  epoch,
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
  monthly = computed(() => team.value.meters.monthly);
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
const syncTime = computed(() =>
  team.value.synced ? dateTime(team.value.synced) : "未同步",
);
const monthlyReset = computed(() =>
  monthly.value ? countdown(epoch(monthly.value.resetsAt)) : "—",
);
function meterSub(k: string) {
  const m = team.value.meters[k];
  if (!m) return "等待同步";
  if (k === "rolling" && m.percent === 0) return "首次使用时开始";
  return countdown(epoch(m.resetsAt));
}
</script>

<template>
  <div class="content crew-page subscription-page">
    <div class="log-heading crew-heading">
      <div>
        <h1>订阅</h1>
        <p>管理 OpenCode Go / Go Plus 订阅、密钥与官方额度同步。</p>
      </div>
      <div class="tools" v-if="mine">
        <button class="dark" :disabled="busy" @click="$emit('open', 'bind')">
          <KeyRound />{{ team.bound ? "更换密钥" : "绑定订阅" }}
        </button>
      </div>
    </div>

    <div class="crew-layout subscription-layout">
      <div class="invite-main">
        <section class="member-card subscription-hero">
          <div class="member-card-head">
            <div>
              <h2>{{ planLabel(team.plan) }}</h2>
            </div>
            <span class="usage-tag" :class="{ good: team.bound }">{{
              team.bound ? "已绑定" : "未绑定"
            }}</span>
          </div>
          <div class="subscription-body">
            <div class="subscription-status-row">
              <div class="invite-status-box" :class="{ muted: !team.bound }">
                <component :is="team.bound ? Check : CircleAlert" />
                <div v-if="team.bound">
                  <b>{{ paused ? "订阅已暂停" : "订阅运行中" }}</b>
                  <small>{{
                    paused
                      ? pauseMessage
                      : "官方额度已同步，全队成员共享同一组额度窗口。"
                  }}</small>
                </div>
                <div v-else>
                  <b>尚未绑定 Go / Go Plus 订阅</b>
                  <small
                    >使用车主的 Go / Go Plus API 密钥绑定，绑定后自动同步官方额度；建议先在官方后台关闭额外用量付费。</small
                  >
                </div>
              </div>
              <div v-if="mine" class="subscription-actions">
                <template v-if="team.bound">
                  <button
                    :disabled="busy"
                    @click="$emit('save', 'sync', {}, '已同步官方额度')"
                  >
                    <RefreshCw />立即同步
                  </button>
                  <button
                    class="red"
                    :disabled="busy"
                    @click="$emit('confirm', 'unbind')"
                  >
                    断开订阅
                  </button>
                </template>
                <button
                  v-else
                  class="dark"
                  :disabled="busy"
                  @click="$emit('open', 'bind')"
                >
                  <KeyRound />绑定 Go / Go Plus 订阅
                </button>
              </div>
            </div>
            <p v-if="!mine" class="policy-note">订阅由车主管理，成员无需单独绑定。</p>
          </div>
        </section>

        <section class="member-card subscription-quota">
          <div class="member-card-head">
            <div>
              <h2>
                官方额度
                <small class="usage-tag">全队共享</small>
              </h2>
              <p>5 小时、每周与每月窗口的官方用量百分比。</p>
            </div>
            <button
              v-if="mine"
              class="plain usage-link"
              @click="$emit('go', 'usage')"
            >
              查看用量<ChevronRight />
            </button>
          </div>
          <div v-if="team.bound" class="subscription-meters">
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
          <div v-else class="subscription-empty">
            绑定 Go / Go Plus 订阅后显示官方额度。
          </div>
        </section>
      </div>

      <div class="subscription-side">
        <section class="member-card">
          <div class="member-card-head">
            <div>
              <h2>订阅信息</h2>
            </div>
          </div>
          <div class="share-sub-body">
            <div class="share-row">
              <span>方案</span><b>{{ planLabel(team.plan) }}</b>
            </div>
            <div class="share-row">
              <span>状态</span><b>{{ team.bound ? "已绑定" : "未绑定" }}</b>
            </div>
            <div class="share-row">
              <span>上次同步</span><b>{{ syncTime }}</b>
            </div>
            <div class="share-row">
              <span>额度重置</span><b>{{ monthlyReset }}</b>
            </div>
            <div class="share-row">
              <span>自动同步</span>
              <b>{{ team.bound ? "已开启" : "未开启" }}</b>
            </div>
          </div>
        </section>

        <section class="member-card">
          <div class="member-card-head">
            <div>
              <h2>绑定说明</h2>
            </div>
          </div>
          <ul class="subscription-notes">
            <li>
              <KeyRound />
              <div>
                <b>加密保存密钥</b>
                <small>绑定前先验证密钥，保存后仅用于调用官方接口。</small>
              </div>
            </li>
            <li>
              <RefreshCw />
              <div>
                <b>自动同步额度</b>
                <small>每 2 分钟或窗口重置时刷新官方用量。</small>
              </div>
            </li>
            <li>
              <CircleAlert />
              <div>
                <b>断开前请确认</b>
                <small
                  >断开后全队请求暂停并清除官方额度快照，成员密钥与账本保留。</small
                >
              </div>
            </li>
          </ul>
        </section>
      </div>
    </div>
  </div>
</template>
