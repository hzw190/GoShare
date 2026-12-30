<script setup lang="ts">
import { computed, onMounted, onUnmounted, ref } from "vue";
import {
  ChevronRight,
  CircleAlert,
  Clock,
  Copy,
  Link2,
  UserPlus,
} from "@lucide/vue";
import { type Dashboard, appBase, clock, countdown, dateTime } from "./data";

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
  copy: [text: string];
}>();

const team = computed(() => props.data.team!),
  me = computed(() => props.data.user),
  mine = computed(() => me.value.id === team.value.owner),
  members = computed(() => props.data.members ?? []),
  apps = computed(() => props.data.applications ?? []),
  expires = computed(() => props.data.expires || 0);
const now = ref(clock());
let timer = 0;
onMounted(() => {
  timer = window.setInterval(() => (now.value = clock()), 30000);
});
onUnmounted(() => clearInterval(timer));
const active = computed(() => expires.value > now.value),
  inviteStatus = computed(() =>
    active.value ? "有效" : expires.value ? "已过期" : "未生成",
  ),
  expiresText = computed(() => {
    void now.value;
    if (!expires.value) return "尚未生成";
    if (expires.value <= now.value) return "已过期";
    return countdown(expires.value).replace("后重置", "后过期");
  });
const inviteLink = computed(() =>
  active.value && props.data.invite
    ? location.origin + appBase + "/#join=" + props.data.invite
    : "",
);
</script>

<template>
  <div class="content crew-page invite-page">
    <div class="log-heading crew-heading">
      <div>
        <h1>邀请</h1>
        <p>管理邀请链接与入队申请。</p>
      </div>
      <div class="tools" v-if="mine">
        <button
          class="dark"
          :disabled="busy"
          @click="$emit('save', 'invite')"
        >
          <Link2 />{{ active ? "重新生成链接" : "生成邀请链接" }}
        </button>
      </div>
    </div>

    <template v-if="mine">
    <div class="usage-stats member-stats invite-stats">
      <div class="usage-stat">
        <p class="usage-stat-label">当前成员</p>
        <p class="usage-stat-value">{{ members.length }}</p>
        <p class="usage-stat-sub">已加入车队</p>
      </div>
      <div class="usage-stat">
        <p class="usage-stat-label">邀请状态</p>
        <p class="usage-stat-value text">{{ inviteStatus }}</p>
        <p class="usage-stat-sub">
          {{
            active
              ? dateTime(expires) + " 到期"
              : "有效期 7 天"
          }}
        </p>
      </div>
      <div class="usage-stat">
        <p class="usage-stat-label">待审核申请</p>
        <p class="usage-stat-value">{{ mine ? apps.length : "—" }}</p>
        <p class="usage-stat-sub">
          {{ mine ? (apps.length ? "待处理" : "暂无") : "仅车主可审核" }}
        </p>
      </div>
      <div class="usage-stat">
        <p class="usage-stat-label">邀请有效期</p>
        <p class="usage-stat-value">7 天</p>
        <p class="usage-stat-sub">有效期内可多人使用</p>
      </div>
    </div>

    <div class="crew-layout invite-layout">
      <div class="invite-main">
        <section class="member-card" v-if="mine">
          <div class="member-card-head">
            <div>
              <h2>
                邀请链接
                <small
                  class="usage-tag"
                  :class="{ good: active, warn: expires && !active }"
                  >{{ inviteStatus }}</small
                >
              </h2>
            </div>
          </div>
          <div class="invite-link-body">
            <div v-if="active" class="invite-status-box">
              <Clock />
              <div>
                <b>当前邀请有效至 {{ dateTime(expires) }}</b>
                <small>{{ expiresText }}</small>
              </div>
            </div>
            <div v-else-if="expires" class="invite-status-box muted">
              <CircleAlert />
              <div>
                <b>上一份邀请已过期</b>
                <small>请重新生成。</small>
              </div>
            </div>
            <div v-else class="invite-status-box muted">
              <Link2 />
              <div>
                <b>尚未生成邀请链接</b>
                <small>生成后发给成员，对方注册并申请加入。</small>
              </div>
            </div>
            <div v-if="active" class="invite-link-display">
              <code v-if="inviteLink">{{ inviteLink }}</code>
              <p v-else class="policy-note">旧链接无法恢复，请重新生成。</p>
              <div class="invite-link-actions">
                <button
                  type="button"
                  class="row-action red"
                  :disabled="busy"
                  @click="$emit('confirm', 'cancelInvite')"
                >
                  <span class="desktop-only">撤销链接</span
                  ><span class="mobile-only">撤销</span>
                </button>
                <button
                  v-if="inviteLink"
                  type="button"
                  class="dark"
                  @click="$emit('copy', inviteLink)"
                >
                  <Copy /><span class="desktop-only">复制链接</span
                  ><span class="mobile-only">复制</span>
                </button>
              </div>
            </div>
          </div>
        </section>

        <section class="member-card" v-if="mine">
          <div class="member-card-head">
            <div>
              <h2>
                入队申请
                <small class="usage-tag">{{ apps.length }} 条待审核</small>
              </h2>
            </div>
          </div>
          <div v-if="!apps.length" class="invite-empty">
            <UserPlus />
            <b>暂无待审核的申请</b>
          </div>
          <div v-else class="application-list">
            <div v-for="m in apps" :key="m.id" class="application-row">
              <div class="member-identity">
                <i class="avatar">{{ m.name.slice(0, 1) }}</i>
                <div class="clip">
                  <b>{{ m.name }}</b>
                  <small>{{ dateTime(m.at) }} 提交</small>
                </div>
              </div>
              <div class="application-actions">
                <button
                  :disabled="busy"
                  @click="$emit('confirm', 'reject', m.id)"
                >
                  拒绝
                </button>
                <button
                  class="dark"
                  :disabled="busy"
                  @click="$emit('save', 'approve', { id: m.id }, '成员已加入')"
                >
                  同意
                </button>
              </div>
            </div>
          </div>
        </section>

        <section class="member-card" v-if="mine">
          <div class="member-card-head">
            <div>
              <h2>加入其他车队</h2>
            </div>
            <button class="plain usage-link" @click="$emit('open', 'join')">
              <Link2 />输入邀请链接
            </button>
          </div>
        </section>
      </div>

      <div class="member-side">
        <section class="member-card">
          <div class="member-card-head">
            <div>
              <h2>车队成员</h2>
              <p>{{ members.length }} 位成员</p>
            </div>
            <button class="plain usage-link" @click="$emit('go', 'members')">
              查看成员<ChevronRight />
            </button>
          </div>
          <div class="invite-seats-body">
            <div class="seat-members">
              <div v-for="m in members" :key="m.id" class="seat-member">
                <i class="avatar">{{ m.name.slice(0, 1) }}</i>
                <span class="clip">{{ m.name }}</span>
                <small v-if="m.id === team.owner">车主</small>
              </div>
            </div>
          </div>
        </section>

        <section class="member-card">
          <div class="member-card-head">
            <div>
              <h2>邀请流程</h2>
            </div>
          </div>
          <ol class="invite-steps">
            <li>
              <b>生成邀请链接</b>
              <small>7 天有效，可多人使用</small>
            </li>
            <li>
              <b>对方注册并申请</b>
              <small>打开链接注册并提交申请</small>
            </li>
            <li>
              <b>车主审核通过</b>
              <small>同意后加入车队</small>
            </li>
          </ol>
        </section>
      </div>
    </div>
    </template>
    <section v-else class="member-card">
      <div class="member-card-head">
        <div><h2>仅车主可查看邀请管理</h2></div>
      </div>
    </section>
  </div>
</template>
