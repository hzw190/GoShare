<script setup lang="ts">
import {
  computed,
  onMounted,
  onUnmounted,
  reactive,
  shallowRef,
  ref,
  watch,
  nextTick,
} from "vue";
import {
  House,
  CircleGauge,
  ChartNoAxesCombined,
  File,
  Users,
  KeyRound,
  Settings,
  Search,
  Plus,
  ChevronDown,
  ChevronRight,
  PanelLeft,
  History,
  X,
  Copy,
  Check,
  RefreshCw,
  CircleAlert,
  Menu,
  LogOut,
  CircleHelp,
  CornerDownLeft,
  UserPlus,
  Link2,
  Monitor,
  Moon,
  Sun,
  Workflow,
} from "@lucide/vue";
import Logs from "./Logs.vue";
import Usage from "./Usage.vue";
import Members from "./Members.vue";
import Share from "./Share.vue";
import Invite from "./Invite.vue";
import Rules from "./Rules.vue";
import Subscription from "./Subscription.vue";
import RequestFeed from "./RequestFeed.vue";
import ModelIcon from "./ModelIcon.vue";
import Chart from "./Chart.vue";
import { loadCatalog, setCatalog } from "./models";
import {
  appBase,
  type Dashboard,
  type Log,
  api,
  sample,
  clock,
  windows,
  countdown,
  dateTime,
  num,
  compact,
  epoch,
  planLabel,
} from "./data";
const nav = [
  { id: "home", icon: House, title: "首页" },
  { id: "go", icon: CircleGauge, title: "我的份额" },
  { id: "usage", icon: ChartNoAxesCombined, title: "用量" },
  {
    id: "logs",
    icon: File,
    title: "日志",
    children: [
      ["requests", "请求"],
      ["errors", "错误"],
      ["audit", "审计"],
    ],
  },
  {
    id: "crew",
    icon: Users,
    title: "车队",
    children: [
      ["members", "成员"],
      ["rules", "规则"],
      ["invite", "邀请"],
      ["subscription", "订阅"],
    ],
  },
  {
    id: "api",
    icon: KeyRound,
    title: "API",
    children: [
      ["keys", "API 密钥"],
      ["guide", "接入指南"],
    ],
  },
  { id: "settings", icon: Settings, title: "设置" },
];
const pages = nav.flatMap((n) =>
  n.children
    ? n.children.map(([id, title]) => ({
        id,
        title,
        group: n.title,
        icon: n.icon,
      }))
    : [{ ...n, group: "" }],
);
const page = ref("home"),
  current = computed(() => pages.find((p) => p.id === page.value)!);
const collapsed = ref(false),
  mobile = ref(false),
  fold = reactive(new Set<string>());
const theme = ref(localStorage.getItem("theme") || "system");
watch(
  theme,
  (v) => {
    document.documentElement.dataset.theme = v;
    localStorage.setItem("theme", v);
  },
  { immediate: true },
);
let demo = sample(),
  demoDay = new Date().toDateString();
const data = shallowRef<Dashboard>(demo),
  preview = ref(true),
  loading = ref(true),
  failure = ref(""),
  busy = ref(false),
  demoNotice = ref(false);
const DEMO_NOTICE_KEY = "goshare:demo-notice-dismissed";
const DEMO_NOTICE_SESSION = "goshare:demo-notice-seen";
function maybeDemoNotice() {
  if (loading.value || !preview.value || page.value !== "home") {
    if (page.value !== "home") demoNotice.value = false;
    return;
  }
  if (
    localStorage.getItem(DEMO_NOTICE_KEY) === "1" ||
    sessionStorage.getItem(DEMO_NOTICE_SESSION) === "1"
  )
    return;
  demoNotice.value = true;
}
function dismissDemoNotice(forever = false) {
  demoNotice.value = false;
  if (forever) localStorage.setItem(DEMO_NOTICE_KEY, "1");
  else sessionStorage.setItem(DEMO_NOTICE_SESSION, "1");
}
function currentDemo() {
  const key = new Date().toDateString();
  if (key !== demoDay) {
    demoDay = key;
    demo = sample();
  }
  return demo;
}
watch([loading, preview, page], maybeDemoNotice, { immediate: true });
const team = computed(() => data.value.team),
  me = computed(() => data.value.user),
  mine = computed(() => me.value.id === team.value?.owner),
  currentNotice = computed(() =>
    preview.value ? undefined : data.value.notices?.[0],
  );
const visibleNav = computed(() =>
  nav
    .map((n) =>
      n.children
        ? {
            ...n,
            children: n.children.filter(
              ([id]) => id !== "invite" || mine.value,
            ),
          }
        : n,
    )
    .filter((n) => !n.children || n.children.length),
);
const members = computed(() => data.value.members ?? []);
const teamId = () => team.value?.id;
const pct = (n: number) => Number((n * 100).toFixed(1)) + "%";
const monthly = computed(() => team.value?.meters.monthly);
const paused = computed(() =>
  windows.find(
    ([k]) =>
      team.value?.meters[k]?.status === "rate-limited" ||
      (team.value?.meters[k]?.percent ?? 0) >= 100,
  ),
);
const modal = ref(""),
  menu = ref(""),
  msg = ref(""),
  toast = ref(""),
  q = ref(""),
  target = ref(0),
  person = ref(0);
const filtered = computed(() =>
  pages.filter(
    (n) =>
      (n.id !== "invite" || mine.value) &&
      (n.title + n.group + n.id)
        .toLowerCase()
        .includes(q.value.toLowerCase()),
  ),
);
const inviteCode = ref(
  location.hash.startsWith("#join=") ? location.hash.slice(6) : "",
);
const inviteInfo = ref<{ name: string; count: number }>(),
  link = ref(""),
  secret = ref(""),
  record = ref<Log>(),
  selected = ref(0);
const input = reactive({
  name: "",
  email: "",
  password: "",
  currentPassword: "",
  newPassword: "",
  secret: "",
  auth: false,
});
const errors = reactive<Record<string, string>>({});
function clearErrors() {
  for (const key of Object.keys(errors)) delete errors[key];
}
watch(input, clearErrors);
function validateForm() {
  clearErrors();
  const email = input.email.trim();
  if (modal.value === "login" || modal.value === "register") {
    if (modal.value === "register" && !input.name.trim())
      errors.name = "请输入昵称";
    if (!email) errors.email = "请输入邮箱";
    else if (!/^[^\s@]+@[^\s@]+\.[^\s@]+$/.test(email))
      errors.email = "请输入正确的邮箱地址";
    if (!input.password) errors.password = "请输入密码";
    else if (input.password.length > 72) errors.password = "密码不能超过 72 个字符";
    else if (modal.value === "register" && input.password.length < 10)
      errors.password = "密码至少需要 10 个字符";
  } else if (modal.value === "create") {
    if (!input.name.trim()) errors.name = "请输入车队名称";
  } else if (modal.value === "join") {
    if (!inviteCode.value.trim()) errors.invite = "请输入邀请链接或邀请码";
  } else if (modal.value === "bind") {
    if (!input.secret) errors.secret = "请输入 Go / Go Plus API 密钥";
    if (!input.auth) errors.auth = "请确认上游条款与必要的共享授权";
  } else if (modal.value === "password") {
    if (!input.currentPassword) errors.current = "请输入当前密码";
    if (!input.newPassword) errors.next = "请输入新密码";
    else if (input.newPassword.length < 10 || input.newPassword.length > 72)
      errors.next = "新密码需为 10 至 72 个字符";
  } else if (modal.value === "key") {
    if (!input.name.trim()) errors.name = "请输入密钥名称";
  }
  return Object.keys(errors).length === 0;
}
function submitAuth() {
  if (validateForm()) act(auth);
}
function submitCreate() {
  if (validateForm()) change("create", { name: input.name });
}
function submitBind() {
  if (validateForm())
    change("bind", { secret: input.secret }, "已绑定并同步官方额度");
}
function submitPassword() {
  if (validateForm())
    change(
      "password",
      { current: input.currentPassword, next: input.newPassword },
      "密码已修改",
    );
}
function submitKey() {
  if (validateForm()) change("key", { name: input.name });
}
const origin = location.origin + appBase;
const config = JSON.stringify(
  {
    $schema: "https://opencode.ai/config.json",
    providers: {
      goshare: {
        package: "@opencode/ai/providers/openai-compatible",
        env: ["GOSHARE_API_KEY"],
        name: "GoShare",
        settings: { baseURL: origin + "/v1", encoding: "none" },
        models: { "glm-5.3-flash": { name: "GLM-5.3 Flash" } },
      },
    },
  },
  null,
  2,
);
let timeout = 0,
  refreshTimer = 0,
  sequence = 0;
function notify(value: string) {
  toast.value = value;
  clearTimeout(timeout);
  timeout = window.setTimeout(() => (toast.value = ""), 3200);
}
async function copy(v: string, success = "已复制") {
  try {
    await navigator.clipboard.writeText(v);
    notify(success);
  } catch {
    notify("浏览器未允许复制，请手动选择文本");
  }
}
async function copyKey(k: { id: number }) {
  try {
    const res = await api("keySecret", { id: k.id });
    await copy(
      res.secret,
      res.rotated ? "旧密钥已重新生成，已复制新密钥" : "已复制完整密钥",
    );
    if (res.rotated) await load(teamId());
  } catch (e) {
    notify((e as Error).message);
  }
}
function close() {
  modal.value = "";
  menu.value = "";
  msg.value = "";
  input.password = "";
  input.currentPassword = "";
  input.newPassword = "";
  input.secret = "";
  secret.value = "";
  input.auth = false;
  link.value = "";
  clearErrors();
}
function open(v: string) {
  if (demoNotice.value) dismissDemoNotice(false);
  close();
  mobile.value = false;
  if (preview.value && !["login", "register", "search"].includes(v))
    v = "register";
  input.name = "";
  q.value = "";
  inviteInfo.value = undefined;
  modal.value = v;
  nextTick(() =>
    document
      .querySelector<HTMLInputElement>(".modal input:not([disabled])")
      ?.focus(),
  );
}
function address(replace = false) {
  const query = new URLSearchParams();
  if (page.value !== "home") query.set("page", page.value);
  if (target.value) query.set("log", String(target.value));
  if (current.value.group === "日志" && !preview.value && team.value)
    query.set("team", String(team.value.id));
  const url = location.pathname + (query.size ? "?" + query : "");
  if (url !== location.pathname + location.search)
    history[replace ? "replaceState" : "pushState"](null, "", url);
}
function selectLog(id: number) {
  const replace = !!target.value;
  target.value = id;
  address(replace);
}
function restore() {
  const params = new URLSearchParams(location.search);
  let id = params.get("page") || "home";
  if (id === "policy") id = "members";
  if (id === "invite" && !mine.value) id = "home";
  if (!pages.some((p) => p.id === id)) return;
  if (
    params.has("team") &&
    (preview.value || Number(params.get("team")) !== teamId())
  ) {
    go("home", false);
    address(true);
    return;
  }
  go(id, false);
  const n = Number(params.get("log"));
  if (id === "requests" && Number.isSafeInteger(n) && n > 0) target.value = n;
}
watch(
  current,
  (p) => {
    document.title = p.title + " · GoShare 控制台";
  },
  { immediate: true },
);
function go(id: string, push = true) {
  close();
  if (id === "invite" && !mine.value) id = "home";
  page.value = id;
  person.value = 0;
  record.value = undefined;
  target.value = 0;
  if (push) address();
  mobile.value = false;
  const group = nav.find((n) => n.title === current.value?.group);
  if (group) fold.delete(group.id);
  document.querySelector("main")?.scrollTo(0, 0);
}
function loginGuard() {
  if (preview.value) {
    open("register");
    return false;
  }
  return true;
}
function showRecord(r: Log) {
  go("requests", false);
  record.value = r;
  target.value = r.id;
  address();
}
function userLog(id: number) {
  go("requests");
  person.value = id;
}
async function load(t?: number, silent = false) {
  const currentSeq = ++sequence;
  const response = await api("state", {
    team: t || 0,
    offset: -new Date().getTimezoneOffset() * 60,
  });
  if (currentSeq !== sequence) return;
  const before = teamId(),
    previewData = currentDemo();
  preview.value = !response.user;
  data.value = response.user ? response : previewData;
  if (preview.value) {
    localStorage.removeItem("team");
    setCatalog(
      (previewData.availableModels ?? []).map((id) => ({ id, name: id })),
    );
    if (silent) {
      close();
      go("home");
      notify("登录已过期");
    }
  } else if (teamId()) {
    const id = teamId()!;
    localStorage.setItem("team", String(id));
    loadCatalog(id);
  }
  failure.value = "";
}
async function act(task: () => Promise<void>) {
  if (busy.value) return;
  busy.value = true;
  msg.value = "";
  try {
    await task();
  } catch (e) {
    const s = (e as Error).message;
    if (modal.value) msg.value = s;
    else notify(s);
  } finally {
    busy.value = false;
  }
}
async function start() {
  try {
    const last =
      Number(new URLSearchParams(location.search).get("team")) ||
      Number(localStorage.getItem("team")) ||
      0;
    try {
      await load(last);
    } catch {
      await load();
    }
    if (!inviteCode.value) restore();
    if (inviteCode.value) {
      open(preview.value ? "register" : "join");
      history.replaceState(null, "", location.pathname);
    }
  } catch {
    failure.value = "无法连接 GoShare 服务，请检查后重试";
  } finally {
    loading.value = false;
  }
}
function switchTeam(id: number) {
  act(async () => {
    await load(id);
    go("home");
  });
}
async function auth() {
  await api(modal.value, {
    name: input.name,
    email: input.email,
    password: input.password,
  });
  await load();
  go("home");
  if (inviteCode.value) open("join");
}
function change(op: string, fields: object = {}, success = "已保存") {
  return act(async () => {
    if (!loginGuard()) return;
    const res = await api(op, { team: teamId(), ...fields });
    await load(op === "leave" || op === "dissolve" ? 0 : res.team || teamId());
    close();
    if (op === "create") {
      go("home");
      notify("车队已创建，请绑定 Go / Go Plus 订阅或邀请成员");
    } else if (op === "bind") {
      const detected = typeof res.plan === "string" ? res.plan : "";
      notify(detected ? `已绑定 ${planLabel(detected)} 并同步官方额度` : success);
    } else if (op === "invite") {
      open("link");
      link.value = origin + "/#join=" + res.invite;
    } else if (op === "key") {
      open("showKey");
      secret.value = res.secret;
    } else {
      if (op === "leave" || op === "dissolve") go("home");
      notify(success);
    }
  });
}
function ackNotice(id: number) {
  return act(async () => {
    await api("notice", { id });
    data.value = {
      ...data.value,
      notices: (data.value.notices ?? []).filter((n) => n.id !== id),
    };
  });
}
function reload() {
  return act(async () => {
    await load(teamId());
  });
}
function submitJoin() {
  if (!validateForm()) return;
  act(async () => {
    const code = inviteCode.value.trim().split("#join=").pop();
    if (!inviteInfo.value) {
      inviteInfo.value = await api("preview", { invite: code });
      return;
    }
    await api("apply", { invite: code });
    inviteCode.value = "";
    await load(teamId());
    close();
    notify("申请已发送，等待车主审核");
  });
}
function confirm(v: string, id = 0) {
  selected.value = id;
  open(v);
}
const confirmations: Record<string, string> = {
  leave: "退出车队将撤销你在此车队的所有个人密钥。",
  remove: "该成员将失去车队访问权限，其个人密钥会立即失效。",
  revoke: "撤销后，使用此密钥的客户端将无法继续请求。",
  cancelInvite: "现有邀请链接会立即失效。已提交的申请会保留。",
  unbind: "全队的请求将暂停，官方额度快照将被清除。个人账本和成员密钥保留。",
  reject: "确认拒绝这次入队申请？",
  dissolve:
    "解散后所有成员将被移出车队，车队数据、邀请、个人密钥和额度规则将被删除，且无法恢复。",
};
async function logout() {
  await api("logout");
  input.email = "";
  inviteCode.value = "";
  await load();
  go("home");
}
function onKey(e: KeyboardEvent) {
  if (demoNotice.value) {
    if (e.key === "Escape") dismissDemoNotice(false);
    return;
  }
  if (currentNotice.value) return;
  if (e.key === "Escape") {
    if (!busy.value) close();
    mobile.value = false;
  }
  if ((e.ctrlKey || e.metaKey) && e.key.toLowerCase() === "k") {
    e.preventDefault();
    if (!modal.value) open("search");
  }
}
function invitationFromAddress() {
  if (!location.hash.startsWith("#join=") || busy.value) return;
  inviteCode.value = location.hash.slice(6);
  history.replaceState(null, "", location.pathname);
  open(preview.value ? "register" : "join");
}
onMounted(() => {
  start();
  window.addEventListener("popstate", restore);
  window.addEventListener("hashchange", invitationFromAddress);
  window.addEventListener("keydown", onKey);
  refreshTimer = window.setInterval(async () => {
    if (preview.value) {
      const next = currentDemo();
      if (data.value !== next) data.value = next;
      return;
    }
    if (busy.value || modal.value || document.hidden) return;
    try {
      await load(teamId(), true);
    } catch {
      try {
        await load();
        go("home");
      } catch {
        notify("刷新失败，正在显示上次数据");
      }
    }
  }, 20000);
});
onUnmounted(() => {
  clearInterval(refreshTimer);
  window.removeEventListener("popstate", restore);
  window.removeEventListener("hashchange", invitationFromAddress);
  window.removeEventListener("keydown", onKey);
});
</script>
<template>
  <div v-if="failure" class="center">
    {{ failure }} <button @click="start">重试</button>
  </div>
  <div v-else-if="loading" class="center">正在载入控制台…</div>
  <div v-else class="shell" :class="{ collapsed, mobile }" @click="menu = ''">
    <div v-if="mobile" class="scrim" @click="mobile = false"></div>
    <aside>
      <button
        class="workspace plain"
        @click.stop="menu = menu === 'teams' ? '' : 'teams'"
      >
        <i class="mark">{{
          (team?.name || "G").slice(0, 1).toUpperCase()
        }}</i><b>{{ team?.name || "GoShare" }}</b
        ><ChevronDown class="right" />
      </button>
      <div v-if="menu === 'teams'" class="menu spaces">
        <small>{{ preview ? "演示工作区" : "我的车队" }}</small>
        <button
          class="plain"
          v-for="t in data.teams"
          :key="t.id"
          @click="!preview && switchTeam(t.id)"
        >
          <span class="clip">{{ t.name }}</span><Check
            v-if="t.id === teamId()"
            class="right"
          />
        </button>
        <hr />
        <button class="plain" @click="open('create')"><Plus />创建车队</button>
        <button class="plain" @click="open('join')"><Link2 />加入车队</button>
      </div>
      <button class="search" @click="open('search')">
        <Search />搜索 <span class="right">Ctrl K</span>
      </button>
      <nav>
        <template v-for="n in visibleNav" :key="n.id">
          <button
            class="plain"
            :class="{ active: n.id === page }"
            @click="
              n.children
                ? fold.has(n.id)
                  ? fold.delete(n.id)
                  : fold.add(n.id)
                : go(n.id)
            "
          >
            <component :is="n.icon" />{{ n.title
            }}<ChevronDown
              v-if="n.children"
              class="right"
              :class="{ turn: fold.has(n.id) }"
            />
          </button>
          <div v-if="n.children && !fold.has(n.id)" class="tree">
            <button
              v-for="sub in n.children"
              :key="sub[0]"
              class="plain"
              :class="{ active: sub[0] === page }"
              @click="go(sub[0])"
            >
              {{ sub[1]
              }}<span
                v-if="sub[0] === 'invite' && data.applications?.length"
                class="right badge"
                >{{ data.applications.length }}</span
              >
            </button>
          </div>
        </template>
      </nav>
      <div class="spacer"></div>
      <div class="brand">
        <Workflow />GoShare <small class="right">v0.2</small>
      </div>
    </aside>
    <section class="surface">
      <header>
        <button
          class="plain square wide"
          aria-label="收起或展开侧栏"
          @click="collapsed = !collapsed"
        >
          <PanelLeft />
        </button>
        <button
          class="plain square narrow"
          aria-label="打开侧栏"
          @click="mobile = true"
        >
          <Menu />
        </button>
        <span class="crumb" v-if="current.group"
          >{{ current.group }} <ChevronRight /></span
        ><span class="crumb">{{ current.title }}</span>
        <div class="spacer"></div>
        <template v-if="preview">
          <span class="pill"><CircleHelp />示例数据</span>
          <button class="plain" @click="open('login')">登录</button
          ><button class="dark" @click="open('register')">注册</button>
        </template>
        <template v-else>
          <button
            v-if="team"
            class="pill"
            :class="{ warn: paused || !team.bound }"
            @click="go('go')"
          >
            <CircleAlert v-if="paused || !team.bound" /><span
              v-else
              class="dot"
            ></span>
            {{
              !team.bound
                ? "Go 未绑定"
                : paused
                  ? "Go 已暂停 · " +
                    countdown(epoch(team.meters[paused[0]].resetsAt))
                  : "Go 已绑定"
            }}
          </button>
          <button
            class="pill"
            aria-label="账号菜单"
            @click.stop="menu = menu === 'me' ? '' : 'me'"
          >
            <i class="mark">{{ me.name.slice(0, 1) }}</i><ChevronDown />
          </button>
          <div v-if="menu === 'me'" class="menu profile">
            <small>{{ me.email }}</small><button
              class="plain"
              @click="go('settings')"
            >
              <Settings />设置</button
            ><button class="plain" @click="act(logout)">
              <LogOut />退出登录
            </button>
          </div>
        </template>
      </header>
      <main>
        <div v-if="!team && page !== 'settings'" class="setup">
          <div class="logo"><Workflow /></div>
          <h1>欢迎使用 GoShare</h1>
          <p>创建你的 OpenCode Go / Go Plus 车队，或使用车主发来的邀请链接加入。</p>
          <div class="buttons">
            <button class="dark" @click="open('create')">
              <Plus />创建车队</button
            ><button @click="open('join')"><Link2 />加入车队</button>
          </div>
          <div v-if="data.pending.length" class="box">
            <h3>等待车主审核</h3>
            <div v-for="p in data.pending" class="row">
              {{ p.name
              }}<small class="right">{{ dateTime(p.at) }} 已申请</small>
            </div>
            <button @click="switchTeam(0)"><RefreshCw />刷新</button>
          </div>
        </div>
        <div v-else-if="team && page === 'home'" class="dashboard">
          <div class="primary">
            <div class="heading">
              <div>
                <h1>
                  {{
                    monthly
                      ? "月度额度已用 " + monthly.percent + "%"
                      : "月度额度尚未同步"
                  }}
                </h1>
                <p v-if="monthly">
                  Go 用量 · {{ countdown(epoch(monthly.resetsAt)) }}
                  <span v-if="paused" class="red">
                    · 已达到{{ paused[1] }}上限</span
                  >
                </p>
                <p v-else>
                  {{
                    mine
                      ? "绑定订阅后即可跟踪车队用量"
                      : "等待车主绑定 Go / Go Plus 订阅"
                  }}
                </p>
              </div>
              <button @click="go(monthly ? 'usage' : 'go')">
                {{ monthly ? "我的用量" : "我的份额" }}<ChevronRight />
              </button>
            </div>
            <Chart
              :start="team.start"
              :end="monthly ? epoch(monthly.resetsAt) : team.start + 2592000"
              :history="data.history"
              :dailyCalls="data.dailyCalls"
            />
            <div class="cards">
              <article
                class="linked-card"
                role="link"
                tabindex="0"
                @click="go('go')"
                @keydown.enter.prevent="go('go')"
                @keydown.space.prevent="go('go')"
              >
                <div class="cardtitle">
                  <span>限额</span><ChevronRight />
                </div>
                <p>该车队的 Go 用量何时重置</p>
                <div v-for="[k, label] in windows" :key="k" class="meter">
                  <div class="row">
                    <b>{{ label }}</b><span
                      >·
                      {{
                        team.meters[k]
                          ? "已用 " + team.meters[k].percent + "%"
                          : "未同步"
                      }}</span
                    >
                    <span
                      class="card-icon right meter-reset"
                      :data-tip="
                        team.meters[k]
                          ? countdown(epoch(team.meters[k].resetsAt))
                          : '未同步'
                      "
                    >
                      <History />
                    </span>
                  </div>
                  <div class="bar">
                    <i
                      :class="{ danger: team.meters[k]?.percent >= 100 }"
                      :style="{ width: (team.meters[k]?.percent || 0) + '%' }"
                    ></i>
                  </div>
                </div>
                <div class="spacer"></div>
                <div class="inset" :class="{ alert: paused }">
                  {{
                    paused
                      ? "已达到" + paused[1] + "上限。"
                      : team.bound
                        ? team.synced
                          ? "上次同步 · " + dateTime(team.synced)
                          : "请重新同步额度"
                        : "尚未绑定 Go / Go Plus 订阅"
                  }}
                  <span class="text link">
                    {{ team.bound ? "查看详情" : "前往设置" }}<ChevronRight />
                  </span>
                </div>
              </article>
              <article
                class="linked-card"
                role="link"
                tabindex="0"
                @click="go('usage')"
                @keydown.enter.prevent="go('usage')"
                @keydown.space.prevent="go('usage')"
              >
                <div class="cardtitle">
                  <span>模型</span><ChevronRight />
                </div>
                <p>本周期请求最多</p>
                <div
                  class="rank row rank-link"
                  v-for="(m, i) in data.models.slice(0, 3)"
                  :key="m.model"
                  @click.stop="go('usage')"
                >
                  <span class="model"
                    ><ModelIcon :model="m.model" /><img
                      class="rank-medal"
                      :src="`${appBase}/medals/rank-${i + 1}.svg`"
                      :alt="`第 ${i + 1}`"
                  /></span>
                  <b class="clip">{{ m.model }}</b
                  ><b class="right">{{ pct(m.calls / data.summary.calls) }}</b>
                </div>
                <p v-if="!data.models.length" class="empty">本周期暂无请求</p>
                <div class="spacer"></div>
                <div class="inset">
                  <div class="row">
                    请求<b class="right">{{ num(data.summary.calls) }}</b>
                  </div>
                  <hr />
                  <div class="row">
                    Tokens<b class="right">{{
                      compact(data.summary.tokens)
                    }}</b>
                  </div>
                </div>
              </article>
              <article
                class="linked-card"
                role="link"
                tabindex="0"
                @click="go('members')"
                @keydown.enter.prevent="go('members')"
                @keydown.space.prevent="go('members')"
              >
                <div class="cardtitle">
                  <span>车队成员</span><ChevronRight />
                </div>
                <p>本期消耗额度占比 · {{ members.length }} 位成员</p>
                <div
                  class="rank row rank-link"
                  v-for="m in members.slice(0, 3)"
                  :key="m.id"
                  @click.stop="go('members')"
                >
                  <i class="avatar">{{ m.name.slice(0, 1) }}</i><b
                    class="clip"
                    >{{ m.name }}</b
                  ><small v-if="m.id === team.owner" class="badge">车主</small
                  ><b class="right">{{
                    data.summary.used ? pct(m.used / data.summary.used) : "—"
                  }}</b>
                </div>
                <div class="spacer"></div>
                <button
                  class="inset linkrow"
                  @click.stop="go(mine ? 'invite' : 'members')"
                >
                  {{ mine ? "邀请成员" : "查看全部成员"
                  }}<component
                    :is="mine ? UserPlus : ChevronRight"
                    class="right"
                  />
                </button>
              </article>
            </div>
          </div>
          <RequestFeed :data="data" @jump="go" @detail="showRecord" />
        </div>
        <Usage
          v-else-if="team && page === 'usage'"
          :key="team.id"
          :data="data"
          :preview="preview"
          @go="go"
          @detail="showRecord"
          @person="userLog"
          @notice="notify"
        />
        <Logs
          v-else-if="team && current.group === '日志'"
          :key="team.id + '-' + page"
          :page="page"
          :data="data"
          :preview="preview"
          :person="person"
          :target="target"
          :initial="record"
          @select="selectLog"
          @notice="notify"
          @copy="copy"
        />
        <div v-else class="content">
          <template v-if="page === 'settings'">
            <h1>设置</h1>
            <p>管理个人偏好和工作空间</p>
            <div class="box">
              <div class="heading">
                <div>
                  <h2>{{ me.name }}</h2>
                  <p>{{ preview ? "示例账号" : me.email }}</p>
                </div>
                <div class="row">
                  <button v-if="!preview" @click="open('password')">
                    修改密码
                  </button>
                  <button @click="preview ? open('login') : act(logout)">
                    {{ preview ? "登录" : "退出登录" }}
                  </button>
                </div>
              </div>
              <hr />
              <h3>外观</h3>
              <div class="buttons">
                <button
                  v-for="opt in [
                    { v: 'light', title: '浅色', icon: Sun },
                    { v: 'dark', title: '深色', icon: Moon },
                    { v: 'system', title: '跟随系统', icon: Monitor },
                  ]"
                  :class="{ dark: theme === opt.v }"
                  @click="theme = opt.v"
                >
                  <component :is="opt.icon" />{{ opt.title }}
                </button>
              </div>
            </div>
            <div class="box">
              <h2>我的车队</h2>
              <div v-for="t in data.teams" class="rank row">
                {{ t.name
                }}<small>{{ t.owner === me.id ? "车主" : "成员" }}</small
                ><div class="right row">
                  <button
                    v-if="t.id === teamId() && t.owner === me.id"
                    class="red"
                    @click="confirm('dissolve', t.id)"
                  >
                    解散车队
                  </button>
                  <button @click="loginGuard() && switchTeam(t.id)">
                    {{ t.id === teamId() ? "当前车队" : "切换" }}
                  </button>
                </div>
              </div>
              <div class="buttons">
                <button @click="open('create')"><Plus />创建车队</button
                ><button @click="open('join')">加入车队</button>
              </div>
              <p v-for="p in data.pending">{{ p.name }} · 等待审核</p>
            </div>
          </template>
          <template v-else-if="team">
            <Share
              v-if="page === 'go'"
              :data="data"
              :preview="preview"
              :busy="busy"
              @save="change"
              @confirm="confirm"
              @open="open"
              @go="go"
            />
            <Members
              v-else-if="page === 'members'"
              :data="data"
              :preview="preview"
              :busy="busy"
              @save="change"
              @confirm="confirm"
              @go="go"
              @person="userLog"
            />
            <Invite
              v-else-if="page === 'invite'"
              :data="data"
              :preview="preview"
              :busy="busy"
              @save="change"
              @confirm="confirm"
              @open="open"
              @go="go"
              @copy="copy"
            />
            <Rules
              v-else-if="page === 'rules'"
              :data="data"
              :preview="preview"
              :busy="busy"
              @saved="reload"
              @notice="notify"
              @login="open('register')"
            />
            <Subscription
              v-else-if="page === 'subscription'"
              :data="data"
              :preview="preview"
              :busy="busy"
              @save="change"
              @confirm="confirm"
              @open="open"
              @go="go"
            />
            <template v-else>
              <div class="heading">
                <div>
                  <h1>{{ current.title }}</h1>
                  <p>{{ team.name }} · {{ mine ? "车主" : "成员" }}</p>
                </div>
                <button v-if="page === 'keys'" class="dark" @click="open('key')">
                  <Plus />创建密钥
                </button>
                <button
                  v-else
                  @click="loginGuard() && act(() => load(teamId()))"
                  :disabled="busy"
                >
                  <RefreshCw />刷新
                </button>
              </div>
            <template v-if="page === 'keys'">
              <div class="keys-layout">
                <section class="member-card keys-card">
                  <div class="member-card-head">
                    <div>
                      <h2>
                        个人 API 密钥
                        <small class="usage-tag"
                          >{{ data.keys.length }} / 10</small
                        >
                      </h2>
                      <p>密钥仅用于当前车队，所有密钥共用个人预算。</p>
                    </div>
                  </div>
                  <div v-if="data.keys.length" class="keys-table-wrap">
                    <table class="keys-table">
                      <thead>
                        <tr>
                          <th>名称</th>
                          <th>密钥</th>
                          <th>创建时间</th>
                          <th class="number">操作</th>
                        </tr>
                      </thead>
                      <tbody>
                        <tr v-for="k in data.keys" :key="k.id">
                          <td>
                            <div class="key-name">
                              <KeyRound /><b>{{ k.label }}</b>
                            </div>
                          </td>
                          <td>
                            <div class="key-cell">
                              <code class="key-prefix"
                                >{{ k.prefix }}…</code
                              >
                              <button
                                class="plain square key-copy"
                                type="button"
                                title="复制完整密钥"
                                aria-label="复制完整密钥"
                                @click="copyKey(k)"
                              >
                                <Copy />
                              </button>
                            </div>
                          </td>
                          <td class="key-date">{{ dateTime(k.at) }}</td>
                          <td class="number">
                            <button
                              type="button"
                              class="row-action red"
                              @click="confirm('revoke', k.id)"
                            >
                              撤销
                            </button>
                          </td>
                        </tr>
                      </tbody>
                    </table>
                  </div>
                  <div v-else class="keys-empty">
                    <KeyRound />
                    <b>尚未创建个人密钥</b>
                    <span>创建密钥后即可在客户端调用网关。</span>
                    <button class="dark" @click="open('key')">
                      <Plus />创建密钥
                    </button>
                  </div>
                  <div class="member-card-foot">
                    每个成员最多创建 10 个密钥 · 完整密钥加密保存，可随时复制
                  </div>
                </section>
                <div class="keys-side">
                  <section class="member-card">
                    <div class="member-card-head">
                      <div>
                        <h2>接入信息</h2>
                        <p>客户端使用以下地址与认证方式。</p>
                      </div>
                    </div>
                    <div class="keys-info-body">
                      <div class="key-info-row">
                        <span>API 基础地址</span>
                        <div class="key-url">
                          <code>{{ origin }}/v1</code>
                          <button
                            class="plain square key-copy"
                            type="button"
                            title="复制地址"
                            aria-label="复制地址"
                            @click="copy(origin + '/v1')"
                          >
                            <Copy />
                          </button>
                        </div>
                      </div>
                      <div class="key-info-row">
                        <span>认证方式</span>
                        <code class="key-auth"
                          >Authorization: Bearer &lt;密钥&gt;</code
                        >
                      </div>
                    </div>
                    <div class="keys-side-foot">
                      <button class="plain usage-link" @click="go('guide')">
                        查看接入指南<ChevronRight />
                      </button>
                    </div>
                  </section>
                  <section class="member-card">
                    <div class="member-card-head">
                      <div>
                        <h2>使用提示</h2>
                      </div>
                    </div>
                    <ul class="subscription-notes">
                      <li>
                        <KeyRound />
                        <div>
                          <b>按车队隔离</b>
                          <small
                            >每个密钥仅在所属车队内有效，所有密钥共用个人预算。</small
                          >
                        </div>
                      </li>
                      <li>
                        <CircleAlert />
                        <div>
                          <b>谨慎保管</b>
                          <small
                            >密钥加密保存，请勿分享给他人；泄露后请立即撤销。</small
                          >
                        </div>
                      </li>
                    </ul>
                  </section>
                </div>
              </div>
            </template>
            <template v-if="page === 'guide'">
              <div class="box">
                <h2>连接 OpenCode</h2>
                <p>
                  1. 请车主绑定 Go / Go Plus 订阅，在「API
                  密钥」创建个人密钥，保存到客户端环境变量 GOSHARE_API_KEY。
                </p>
                <p>
                  2. 将以下示例合并到 OpenCode v2 的
                  opencode.json。根据订阅可用模型调整
                  ID，下方示例适用于聊天补全接口。
                </p>
                <pre>{{ config }}</pre>
                <button @click="copy(config)"><Copy />复制配置</button>
              </div>
              <div class="box">
                <h2>支持的接口</h2>
                <div class="guide-endpoints">
                  <div
                    class="guide-endpoint"
                    v-for="e in [
                      { method: 'GET', path: '/v1/models', label: '模型列表' },
                      {
                        method: 'POST',
                        path: '/v1/chat/completions',
                        label: '聊天补全',
                      },
                      {
                        method: 'POST',
                        path: '/v1/responses',
                        label: 'Responses',
                      },
                      {
                        method: 'POST',
                        path: '/v1/messages',
                        label: 'Anthropic Messages',
                      },
                    ]"
                    :key="e.path"
                  >
                    <span class="method">{{ e.method }}</span>
                    <code>{{ e.path }}</code>
                    <small>{{ e.label }}</small>
                  </div>
                </div>
                <p>
                  认证使用 Authorization: Bearer &lt;个人密钥&gt; 或
                  x-api-key。不同模型使用各自的原生协议，网关不转换协议。
                </p>
              </div>
            </template>
            </template>
          </template>
        </div>
      </main>
    </section>
    <div v-if="modal" class="overlay" @click.self="!busy && close()">
      <section role="dialog" aria-modal="true" class="modal">
        <button
          class="plain square dismiss"
          aria-label="关闭"
          :disabled="busy"
          @click="close"
        >
          <X />
        </button>
        <form
          v-if="modal === 'login' || modal === 'register'"
          novalidate
          @submit.prevent="submitAuth"
        >
          <h1>{{ modal === "login" ? "登录 GoShare" : "注册 GoShare" }}</h1>
          <p>
            {{
              inviteCode
                ? "登录后即可查看车队邀请。"
                : "管理你的 OpenCode Go / Go Plus 工作空间。"
            }}
          </p>
          <label v-if="modal === 'register'"
            >昵称<input
              v-model.trim="input.name"
              maxlength="24"
              required
              :aria-invalid="!!errors.name"
              autocomplete="nickname"
            /><small class="field-error" v-if="errors.name">{{
              errors.name
            }}</small></label
          >
          <label
            >邮箱<input
              v-model.trim="input.email"
              type="email"
              required
              :aria-invalid="!!errors.email"
              autocomplete="email"
            /><small class="field-error" v-if="errors.email">{{
              errors.email
            }}</small></label
          >
          <label
            >密码<input
              type="password"
              v-model="input.password"
              minlength="10"
              placeholder="至少 10 位"
              required
              :aria-invalid="!!errors.password"
              :autocomplete="
                modal === 'login' ? 'current-password' : 'new-password'
              "
            /><small class="field-error" v-if="errors.password">{{
              errors.password
            }}</small></label
          >
          <div class="buttons">
            <button class="dark" :disabled="busy">
              {{ modal === "login" ? "登录" : "创建账号" }}</button><button
              class="text right"
              type="button"
              @click="open(modal === 'login' ? 'register' : 'login')"
            >
              {{ modal === "login" ? "注册账号" : "已有账号，去登录" }}
            </button>
          </div>
        </form>
        <template v-else-if="modal === 'search'">
          <h2>搜索控制台</h2>
          <input
            placeholder="输入页面名称"
            v-model="q"
            @keyup.enter="filtered.length && go(filtered[0].id)"
          />
          <div class="options">
            <button class="plain" v-for="n in filtered" @click="go(n.id)">
              <component :is="n.icon" />{{ n.group }} {{ n.title
              }}<CornerDownLeft class="right" />
            </button>
            <p v-if="!filtered.length">没有匹配的页面。</p>
          </div>
        </template>
        <form
          v-else-if="modal === 'create'"
          novalidate
          @submit.prevent="submitCreate"
        >
          <h2>创建车队</h2>
          <label
            >车队名称<input
              v-model.trim="input.name"
              maxlength="32"
              required
              :aria-invalid="!!errors.name"
              placeholder="例如，研发小组"
            /><small class="field-error" v-if="errors.name">{{
              errors.name
            }}</small></label
          >
          <p>创建完成后可到车队页面进行用量分配。</p>
          <div class="modal-actions">
            <button class="dark" :disabled="busy">创建车队</button>
          </div>
        </form>
        <form
          v-else-if="modal === 'join'"
          novalidate
          @submit.prevent="submitJoin"
        >
          <h2>加入车队</h2>
          <label
            >邀请链接或邀请码<input
              required
              v-model.trim="inviteCode"
              :aria-invalid="!!errors.invite"
              @input="inviteInfo = undefined"
            /><small class="field-error" v-if="errors.invite">{{
              errors.invite
            }}</small></label
          >
          <p v-if="inviteInfo">
            申请加入「{{ inviteInfo.name }}」 · 当前 {{ inviteInfo.count }}
            位成员。加入后其他成员可查看你的用量汇总，车主可查看请求元数据。
          </p>
          <button class="dark" :disabled="busy">
            {{ inviteInfo ? "确认申请加入" : "查看邀请" }}
          </button>
        </form>
        <form
          v-else-if="modal === 'bind'"
          novalidate
          @submit.prevent="submitBind"
        >
          <h2>绑定 OpenCode Go / Go Plus</h2>
          <p>添加前建议在官方关闭额外用量扣费。</p>
          <label
            >Go / Go Plus API 密钥<input
              type="password"
              required
              autocomplete="off"
              :aria-invalid="!!errors.secret"
              v-model.trim="input.secret"
            /><small class="field-error" v-if="errors.secret">{{
              errors.secret
            }}</small></label
          >
          <label class="consent"
            ><input
              type="checkbox"
              v-model="input.auth"
              required
              :aria-invalid="!!errors.auth" /><span
              >我已确认<a
                href="https://opencode.ai/legal/terms-of-service"
                target="_blank"
                rel="noreferrer"
                >上游条款</a
              >与必要的共享授权。</span
            ></label
          >
          <p class="field-error consent-error" v-if="errors.auth">
            {{ errors.auth }}
          </p>
          <div class="modal-actions">
            <button class="dark" :disabled="busy">
              {{ busy ? "正在验证…" : "验证并绑定" }}
            </button>
          </div>
        </form>
        <form
          v-else-if="modal === 'password'"
          novalidate
          @submit.prevent="submitPassword"
        >
          <h2>修改密码</h2>
          <label
            >当前密码<input
              type="password"
              required
              autocomplete="current-password"
              :aria-invalid="!!errors.current"
              v-model="input.currentPassword"
            /><small class="field-error" v-if="errors.current">{{
              errors.current
            }}</small></label
          >
          <label
            >新密码<input
              type="password"
              required
              minlength="10"
              autocomplete="new-password"
              :aria-invalid="!!errors.next"
              v-model="input.newPassword"
            /><small class="field-error" v-if="errors.next">{{
              errors.next
            }}</small></label
          >
          <p>新密码需为 10 至 72 个字符。</p>
          <div class="modal-actions">
            <button class="dark" :disabled="busy">更新密码</button>
          </div>
        </form>
        <form
          v-else-if="modal === 'key'"
          novalidate
          @submit.prevent="submitKey"
        >
          <h2>创建个人密钥</h2>
          <label
            >密钥名称<input
              v-model.trim="input.name"
              required
              maxlength="32"
              :aria-invalid="!!errors.name"
              placeholder="例如，工作电脑"
            /><small class="field-error" v-if="errors.name">{{
              errors.name
            }}</small></label
          >
          <div class="modal-actions">
            <button class="dark" :disabled="busy">生成密钥</button>
          </div>
        </form>
        <template v-else-if="modal === 'showKey' || modal === 'link'">
          <h2>{{ secret ? "个人密钥" : "车队邀请" }}</h2>
          <p>
            {{
              secret
                ? "请立即复制并妥善保管。关闭后无法再次查看。"
                : "链接 7 天内有效。关闭后如需新链接，请重新生成。"
            }}
          </p>
          <textarea
            readonly
            :value="secret || link"
            @focus="($event.target as HTMLTextAreaElement).select()"
          ></textarea>
          <div class="buttons">
            <button class="dark" @click="copy(secret || link)">
              <Copy />{{ secret ? "复制密钥" : "复制链接" }}</button
            ><button v-if="link" @click="copy(link.split('#join=')[1])">
              复制邀请码</button
            ><button v-else @click="go('guide')">接入指南</button>
          </div></template
        >
        <template v-else-if="confirmations[modal]">
          <h2>确认操作</h2>
          <p>{{ confirmations[modal] }}</p>
          <div class="buttons">
            <button @click="close">取消</button
            ><button
              class="dark"
              @click="change(modal, { id: selected }, '操作已完成')"
              :disabled="busy"
            >
              确认
            </button>
          </div>
        </template>
        <p role="alert" class="red" v-if="msg">{{ msg }}</p>
      </section>
    </div>
    <div
      v-if="demoNotice"
      class="overlay demo-notice-overlay"
      @click.self="dismissDemoNotice(false)"
    >
      <section
        role="dialog"
        aria-modal="true"
        aria-labelledby="demo-notice-title"
        class="modal demo-notice-modal"
      >
        <h2 id="demo-notice-title">您好</h2>
        <p>当前为示例数据，加入或创建车队请先登录。</p>
        <div class="modal-actions demo-notice-actions">
          <button type="button" @click="dismissDemoNotice(true)">不再提醒</button>
          <button type="button" class="dark" @click="dismissDemoNotice(false)">
            确认
          </button>
        </div>
      </section>
    </div>
    <div v-if="currentNotice && !modal" class="overlay notice-overlay">
      <section
        role="alertdialog"
        aria-modal="true"
        aria-labelledby="notice-title"
        class="modal notice-modal"
      >
        <h2 id="notice-title">{{ currentNotice.title }}</h2>
        <p>{{ currentNotice.body }}</p>
        <div class="modal-actions">
          <button
            class="dark"
            :disabled="busy"
            @click="ackNotice(currentNotice.id)"
          >
            我知道了
          </button>
        </div>
      </section>
    </div>
    <div v-if="toast" class="toast" role="status">{{ toast }}</div>
  </div>
</template>
