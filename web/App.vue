<script setup lang="ts">
import {
  computed,
  defineComponent,
  h,
  onMounted,
  onUnmounted,
  reactive,
  shallowRef,
  ref,
  watch,
  nextTick,
} from "vue";
import {
  KeyRound,
  Plus,
  ChevronDown,
  ChevronRight,
  History,
  X,
  Copy,
  Check,
  RefreshCw,
  CircleAlert,
  Menu,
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
  isEnglish,
  language,
  languageChoices,
  languageLabel,
  setLanguage,
} from "./i18n";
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
  longDate,
  monthlyOutlook,
} from "./data";
function makeIcon(
  name: string,
  attrs: Record<string, string>,
  ...paths: Record<string, string>[]
) {
  return defineComponent({
    name,
    render: () =>
      h(
        "svg",
        {
          class: "side-icon",
          viewBox: "0 0 16 16",
          "aria-hidden": "true",
          ...attrs,
        },
        paths.map((p) => h("path", p)),
      ),
  });
}
const HomeIcon = makeIcon(
  "HomeIcon",
  { fill: "currentColor" },
  {
    "fill-rule": "evenodd",
    "clip-rule": "evenodd",
    d: "M13.7949 5.11328L14 5.2627V15H9.05567V10.5361H6.94434V15H2.00001V5.2627L2.20509 5.11328L8.00001 0.880859L13.7949 5.11328ZM3.00001 5.77051V14H5.94434V9.53613H10.0557V14H13V5.77051L8.00001 2.11816L3.00001 5.77051Z",
  },
);
const GoIcon = makeIcon(
  "GoIcon",
  { fill: "currentColor" },
  {
    "fill-rule": "evenodd",
    "clip-rule": "evenodd",
    d: "M15.3529 5.5521C16.6744 9.51626 14.6053 13.8431 10.6507 15.2826C7.60542 16.3909 4.31736 15.4712 2.26497 13.2162L3.00521 12.5423C4.79406 14.5078 7.65797 15.308 10.3089 14.3431C13.7526 13.0896 15.5553 9.32052 14.4046 5.86851L15.3529 5.5521Z",
  },
  {
    "fill-rule": "evenodd",
    "clip-rule": "evenodd",
    d: "M10.5003 5.50034H6.50032V10.5003H9.50032V8.50034H8.00032V7.50034H10.5003V11.5003H5.50032V4.50034H10.5003V5.50034Z",
  },
  {
    "fill-rule": "evenodd",
    "clip-rule": "evenodd",
    d: "M5.34896 0.71714C8.39433 -0.391283 11.6823 0.529427 13.7347 2.78452L12.9954 3.45737C11.2066 1.49186 8.34175 0.692687 5.69075 1.65757C2.24746 2.91122 0.444658 6.67949 1.59505 10.1312L0.646808 10.4476C-0.674522 6.48361 1.39454 2.15657 5.34896 0.71714Z",
  },
);
const UsageIcon = makeIcon(
  "UsageIcon",
  { fill: "currentColor" },
  {
    "fill-rule": "evenodd",
    "clip-rule": "evenodd",
    d: "M2.6084 5.44336L2.43262 5.91113C2.18896 6.56013 2.05568 7.26418 2.05566 8C2.05566 9.68334 2.75486 11.203 3.87988 12.2852L4.24023 12.6318L3.54688 13.3525L3.18652 13.0059C1.87363 11.743 1.05566 9.96638 1.05566 8C1.05568 7.1423 1.21187 6.31922 1.49707 5.55957L1.67285 5.0918L2.6084 5.44336Z",
  },
  {
    "fill-rule": "evenodd",
    "clip-rule": "evenodd",
    d: "M8 1.05566C11.8352 1.05573 14.9443 4.16484 14.9443 8C14.9443 9.96634 14.1263 11.743 12.8135 13.0059L12.4531 13.3525L11.7598 12.6318L12.1201 12.2852C13.2451 11.203 13.9443 9.68331 13.9443 8C13.9443 4.71712 11.2829 2.05573 8 2.05566C7.26414 2.05568 6.56011 2.18898 5.91113 2.43262L5.44336 2.6084L5.0918 1.67285L5.55957 1.49707C6.31918 1.21189 7.14225 1.05568 8 1.05566Z",
  },
  {
    "fill-rule": "evenodd",
    "clip-rule": "evenodd",
    d: "M7.27148 6.56348C7.49033 6.45222 7.73779 6.38869 8 6.38867C8.88942 6.38874 9.61133 7.11057 9.61133 8C9.61133 8.88944 8.88942 9.61126 8 9.61133C7.11058 9.61126 6.38867 8.88943 6.38867 8C6.38867 7.7376 6.45307 7.49045 6.56445 7.27148L3.09863 3.80469L2.74414 3.45117L3.45215 2.74414L7.27148 6.56348Z",
  },
);
const LogsIcon = makeIcon(
  "LogsIcon",
  { fill: "none", stroke: "currentColor", "stroke-linecap": "square" },
  { d: "M8.66664 2.66667V6H12M3.3333 2H8.66664L12.6666 6V14H3.3333V2Z" },
);
const TeamIcon = makeIcon(
  "TeamIcon",
  { fill: "none", stroke: "currentColor", "stroke-linecap": "square" },
  {
    d: "M9.00794 13.0614V11.0577C6.54626 9.72935 3.55297 9.72935 1.09128 11.0577V13.0614M14.9087 11.923V10.5089C13.6582 9.74574 12.2216 9.50871 10.8555 9.79776M7.82045 5.34237C7.82045 6.87266 6.57988 8.1132 5.04962 8.1132C3.51933 8.1132 2.27879 6.87266 2.27879 5.34237C2.27879 3.81208 3.51933 2.57153 5.04962 2.57153C6.57988 2.57153 7.82045 3.81208 7.82045 5.34237ZM14.0337 5.56291C14.0337 6.69049 13.1196 7.60457 11.992 7.60457C10.8644 7.60457 9.95036 6.69049 9.95036 5.56291C9.95036 4.43533 10.8644 3.52124 11.992 3.52124C13.1196 3.52124 14.0337 4.43533 14.0337 5.56291Z",
  },
);
const ApiIcon = makeIcon(
  "ApiIcon",
  {
    fill: "none",
    stroke: "currentColor",
    "stroke-linecap": "square",
    "stroke-linejoin": "round",
  },
  {
    d: "M7.29597 8.704L14.25 1.75M13 3L15 5M11 5L13 7M8.24997 11C8.24997 12.7949 6.7949 14.25 4.99997 14.25C3.20504 14.25 1.74997 12.7949 1.74997 11C1.74997 9.20507 3.20504 7.75 4.99997 7.75C6.7949 7.75 8.24997 9.20507 8.24997 11Z",
  },
);
const SettingsIcon = makeIcon(
  "SettingsIcon",
  { fill: "none", stroke: "currentColor" },
  {
    d: "M6.09998 3.56666L4.04165 3.09166L3.09165 4.04166L3.56665 6.09998L1.66665 7.36666V8.63334L3.56665 9.89998L3.09165 11.9583L4.04165 12.9083L6.09998 12.4333L7.36665 14.3333H8.63329L9.90001 12.4333L11.9583 12.9083L12.9083 11.9583L12.4333 9.89998L14.3333 8.63334V7.36666L12.4333 6.09998L12.9083 4.04166L11.9583 3.09166L9.90001 3.56666L8.63329 1.66666H7.36665L6.09998 3.56666ZM10.0001 8.00003C10.0001 9.10459 9.10462 10 8.00006 10C6.89546 10 6.00002 9.10459 6.00002 8.00003C6.00002 6.89546 6.89546 6.00003 8.00006 6.00003C9.10462 6.00003 10.0001 6.89546 10.0001 8.00003Z",
  },
);
const SearchIcon = makeIcon(
  "SearchIcon",
  { fill: "none", stroke: "currentColor", "stroke-linecap": "round" },
  {
    d: "M11.5 7C11.5 9.48528 9.48528 11.5 7 11.5C4.51472 11.5 2.5 9.48528 2.5 7C2.5 4.51472 4.51472 2.5 7 2.5C9.48528 2.5 11.5 4.51472 11.5 7Z",
  },
  { d: "M13.5 13.5L10.5 10.5" },
);
const ChevronDownIcon = makeIcon(
  "ChevronDownIcon",
  { fill: "none", stroke: "currentColor" },
  {
    d: "M4.5 9.5L8 6.5L11.5 9.5",
    transform: "rotate(180 8 8)",
    "stroke-linecap": "round",
    "stroke-linejoin": "round",
  },
);
const TriangleDownIcon = makeIcon(
  "TriangleDownIcon",
  { fill: "currentColor" },
  {
    d: "M5.37624 6.75194C5.18184 6.41861 5.42224 6 5.80814 6H10.1921C10.578 6 10.8184 6.41861 10.624 6.75194L8.43203 10.5096C8.23909 10.8404 7.76119 10.8404 7.56825 10.5096L5.37624 6.75194Z",
  },
);
const nav = [
  { id: "home", icon: HomeIcon, title: "首页" },
  { id: "go", icon: GoIcon, title: "我的份额" },
  { id: "usage", icon: UsageIcon, title: "用量" },
  {
    id: "logs",
    icon: LogsIcon,
    title: "日志",
    children: [
      ["requests", "请求"],
      ["errors", "错误"],
      ["audit", "审计"],
    ],
  },
  {
    id: "crew",
    icon: TeamIcon,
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
    icon: ApiIcon,
    title: "API",
    children: [
      ["keys", "API 密钥"],
      ["guide", "接入指南"],
    ],
  },
  { id: "settings", icon: SettingsIcon, title: "设置" },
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
const rail = computed(() => collapsed.value && !mobile.value);
const flyout = ref("");
const flyoutPos = reactive({ left: 0, top: 0 });
const tip = ref<{ text: string; left: number; top: number } | null>(null);
function hideTip() {
  tip.value = null;
}
function showTip(e: MouseEvent, text: string) {
  if (!rail.value) return;
  const el = e.currentTarget as HTMLElement;
  const r = el.getBoundingClientRect();
  tip.value = { text, left: r.right + 8, top: r.top + r.height / 2 - 12 };
}
function closeFlyout() {
  flyout.value = "";
}
function toggleRailGroup(e: MouseEvent, id: string) {
  hideTip();
  if (flyout.value === id) {
    flyout.value = "";
    return;
  }
  const r = (e.currentTarget as HTMLElement).getBoundingClientRect();
  flyoutPos.left = r.right + 8;
  flyoutPos.top = r.top;
  flyout.value = id;
}
function navClick(e: MouseEvent, n: { id: string; children?: string[][] }) {
  hideTip();
  if (!n.children) {
    go(n.id);
    return;
  }
  if (rail.value) {
    toggleRailGroup(e, n.id);
    return;
  }
  if (fold.has(n.id)) fold.delete(n.id);
  else fold.add(n.id);
}
function treeOpen(id: string) {
  return !rail.value && !fold.has(id);
}
function onDocPointerDown(e: Event) {
  if (!flyout.value) return;
  const target = e.target as Element | null;
  if (
    target?.closest?.(".side-flyout") ||
    target?.closest?.("[data-rail-group]")
  )
    return;
  closeFlyout();
}
watch([collapsed, mobile], () => {
  closeFlyout();
  hideTip();
});
const theme = ref(localStorage.getItem("theme") || "system");
watch(
  theme,
  (v) => {
    document.documentElement.dataset.theme = v;
    localStorage.setItem("theme", v);
  },
  { immediate: true },
);
const themeLabel = computed(() =>
  theme.value === "light"
    ? "浅色"
    : theme.value === "dark"
      ? "深色"
      : "跟随系统",
);
const themeChoices = [
  { v: "system", label: "跟随系统" },
  { v: "light", label: "浅色" },
  { v: "dark", label: "深色" },
];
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
const flyoutNav = computed(() =>
  visibleNav.value.find((n) => n.id === flyout.value && n.children),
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
const monthlyEnd = computed(() =>
  monthly.value
    ? epoch(monthly.value.resetsAt)
    : team.value
      ? team.value.start + 2592000
      : 0,
);
const monthlyOutlookValue = computed(() =>
  monthly.value && team.value
    ? monthlyOutlook(team.value.start, monthlyEnd.value, data.value.history)
    : undefined,
);
const expiryCaption = computed(() => {
  if (!monthly.value) return "";
  const date = longDate(epoch(monthly.value.resetsAt));
  return isEnglish() ? `Expires ${date}` : `${date}到期`;
});
const paceCaption = computed(() => {
  const o = monthlyOutlookValue.value;
  if (!o || o.forecast === undefined || (monthly.value?.percent ?? 0) >= 100)
    return "";
  if (o.runsOut !== undefined)
    return isEnglish()
      ? `Hits the limit ${longDate(o.runsOut)}`
      : `按当前速度，将于 ${longDate(o.runsOut)}达到上限`;
  return isEnglish()
    ? `On pace for ${Math.round(o.forecast)}%`
    : `按当前速度，将达到 ${Math.round(o.forecast)}%`;
});
const paceWarning = computed(() => monthlyOutlookValue.value?.runsOut !== undefined);
const modal = ref(""),
  menu = ref(""),
  accountSub = ref(""),
  msg = ref(""),
  toast = ref(""),
  q = ref(""),
  target = ref(0),
  person = ref(0);
watch(menu, () => {
  accountSub.value = "";
});
const filtered = computed(() =>
  pages.filter(
    (n) =>
      (n.id !== "invite" || mine.value) &&
      (n.title + n.group + n.id).toLowerCase().includes(q.value.toLowerCase()),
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
    else if (input.password.length > 72)
      errors.password = "密码不能超过 72 个字符";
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
function toggleKey(k: { id: number; disabled: number }) {
  change(
    k.disabled ? "enableKey" : "disableKey",
    { id: k.id },
    k.disabled ? "密钥已恢复" : "密钥已禁用",
  );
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
  closeFlyout();
  hideTip();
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
    document.title = p.title;
  },
  { immediate: true },
);
function go(id: string, push = true) {
  close();
  closeFlyout();
  hideTip();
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
      notify(
        detected ? `已绑定 ${planLabel(detected)} 并同步官方额度` : success,
      );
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
  revoke: "删除后，使用此密钥的客户端将无法继续请求，且无法恢复。",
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
  if (e.key === "Escape" && flyout.value) {
    closeFlyout();
    hideTip();
    return;
  }
  if (e.key === "Escape" && accountSub.value) {
    accountSub.value = "";
    return;
  }
  if (e.key === "Escape" && menu.value) {
    menu.value = "";
    return;
  }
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
  document.addEventListener("pointerdown", onDocPointerDown, true);
  document.addEventListener("click", onDocPointerDown, true);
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
  document.removeEventListener("pointerdown", onDocPointerDown, true);
  document.removeEventListener("click", onDocPointerDown, true);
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
        aria-haspopup="true"
        :aria-expanded="menu === 'teams'"
        :title="'切换车队：' + (team?.name || 'GoShare')"
        @click.stop="
          hideTip();
          menu = menu === 'teams' ? '' : 'teams';
        "
        @mouseenter="showTip($event, team?.name || 'GoShare')"
        @mouseleave="hideTip"
      >
        <i class="mark">{{
          (team?.name || "G").slice(0, 1).toUpperCase()
        }}</i><b class="side-label">{{ team?.name || "GoShare" }}</b
        ><ChevronDownIcon class="right side-chevron" />
      </button>
      <div
        v-if="menu === 'teams'"
        class="menu spaces"
        role="menu"
        aria-label="切换车队"
      >
        <button
          v-for="t in data.teams"
          :key="t.id"
          class="space-item"
          role="menuitemradio"
          :aria-checked="t.id === teamId()"
          @click="!preview && switchTeam(t.id)"
        >
          <i class="mark">{{ (t.name || "G").slice(0, 1).toUpperCase() }}</i>
          <span class="clip">{{ t.name }}</span>
          <svg
            v-if="t.id === teamId()"
            class="menu-check"
            width="14"
            height="14"
            viewBox="0 0 16 16"
            fill="none"
            aria-hidden="true"
          >
            <path
              d="M3.53564 8.17857L6.39279 11.75L12.4642 4.25"
              stroke="currentColor"
              stroke-width="1"
              stroke-linecap="round"
              stroke-linejoin="round"
            />
          </svg>
        </button>
        <hr />
        <button class="plain" role="menuitem" @click="open('create')">
          创建车队…
        </button>
        <button class="plain" role="menuitem" @click="open('join')">
          加入车队…
        </button>
      </div>
      <button
        class="search"
        @click="open('search')"
        @mouseenter="showTip($event, '搜索')"
        @mouseleave="hideTip"
      >
        <SearchIcon /><span class="side-label">搜索</span>
        <span class="right side-kbd">Ctrl K</span>
      </button>
      <nav @scroll="hideTip">
        <template v-for="n in visibleNav" :key="n.id">
          <div class="nav-entry">
            <button
              class="plain"
              :class="{
                active:
                  n.id === page ||
                  (rail && !!n.children?.some(([id]) => id === page)),
              }"
              :aria-current="n.id === page ? 'page' : undefined"
              :data-rail-group="n.children ? n.id : undefined"
              @click="navClick($event, n)"
              @mouseenter="showTip($event, n.title)"
              @mouseleave="hideTip"
            >
              <component :is="n.icon" /><span class="side-label">{{
                n.title
              }}</span
              ><TriangleDownIcon
                v-if="n.children"
                class="right side-chevron"
                :class="{ turn: fold.has(n.id) }"
              />
            </button>
            <div
              v-if="n.children"
              class="side-tree"
              :class="{ open: treeOpen(n.id) }"
              :inert="treeOpen(n.id) ? undefined : true"
            >
              <div class="side-tree-inner">
                <div class="tree">
                  <button
                    v-for="sub in n.children"
                    :key="sub[0]"
                    class="plain"
                    :class="{ active: sub[0] === page }"
                    :aria-current="sub[0] === page ? 'page' : undefined"
                    @click="go(sub[0])"
                  >
                    <span class="side-label">{{ sub[1] }}</span><span
                      v-if="sub[0] === 'invite' && data.applications?.length"
                      class="right badge"
                      >{{ data.applications.length }}</span
                    >
                  </button>
                </div>
              </div>
            </div>
          </div>
        </template>
      </nav>
      <div class="spacer"></div>
      <div class="brand">
        <Workflow /><span class="side-label">GoShare</span
        ><small class="right side-kbd">v0.2</small>
      </div>
    </aside>
    <section class="surface">
      <header>
        <button
          class="plain square wide"
          :aria-label="collapsed ? '展开侧栏' : '收起侧栏'"
          :aria-expanded="!collapsed"
          @click="collapsed = !collapsed"
        >
          <svg
            v-if="!collapsed"
            aria-hidden="true"
            viewBox="0 0 16 16"
            fill="none"
          >
            <path
              d="M4.75 11V5M14.25 13.5H1.75V2.5H14.25L14.25 13.5Z"
              stroke="currentColor"
              stroke-width="1"
            />
          </svg>
          <svg
            v-else
            aria-hidden="true"
            viewBox="0 0 16 16"
            fill="currentColor"
          >
            <path d="M7.501 11H4.501V5H7.501V11Z" />
            <path
              fill-rule="evenodd"
              clip-rule="evenodd"
              d="M14.75 14H1.25002V2H14.75V14ZM2.25002 13H13.75V3H2.25002V13Z"
            />
          </svg>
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
            aria-haspopup="true"
            :aria-expanded="menu === 'me'"
            @click.stop="menu = menu === 'me' ? '' : 'me'"
          >
            <i class="mark">{{ me.name.slice(0, 1) }}</i><ChevronDown />
          </button>
          <div
            v-if="menu === 'me'"
            class="menu profile account-menu"
            role="menu"
            aria-label="账号菜单"
            @click.stop
          >
            <div class="account-head">
              <i class="mark">{{ me.name.slice(0, 1) }}</i>
              <span class="account-email">{{ me.email }}</span>
            </div>
            <hr />
            <button
              class="plain account-item"
              role="menuitem"
              @click="
                go('settings');
                menu = '';
              "
            >
              设置
            </button>
            <div class="account-row">
              <button
                class="plain account-item"
                :class="{ open: accountSub === 'theme' }"
                role="menuitem"
                aria-haspopup="menu"
                :aria-expanded="accountSub === 'theme'"
                @click="accountSub = accountSub === 'theme' ? '' : 'theme'"
              >
                <span>主题</span
                ><span class="account-value">{{ themeLabel }}</span
                ><ChevronRight class="account-arrow" />
              </button>
              <div
                v-if="accountSub === 'theme'"
                class="account-submenu"
                role="menu"
                aria-label="主题"
              >
                <button
                  v-for="opt in themeChoices"
                  :key="opt.v"
                  class="plain"
                  role="menuitemradio"
                  :aria-checked="theme === opt.v"
                  @click="theme = opt.v"
                >
                  <span>{{ opt.label }}</span>
                  <svg
                    v-if="theme === opt.v"
                    class="menu-check"
                    width="14"
                    height="14"
                    viewBox="0 0 16 16"
                    fill="none"
                    aria-hidden="true"
                  >
                    <path
                      d="M3.53564 8.17857L6.39279 11.75L12.4642 4.25"
                      stroke="currentColor"
                      stroke-width="1"
                      stroke-linecap="round"
                      stroke-linejoin="round"
                    />
                  </svg>
                </button>
              </div>
            </div>
            <div class="account-row">
              <button
                class="plain account-item"
                :class="{ open: accountSub === 'language' }"
                role="menuitem"
                aria-haspopup="menu"
                :aria-expanded="accountSub === 'language'"
                @click="
                  accountSub = accountSub === 'language' ? '' : 'language'
                "
              >
                <span>语言</span
                ><span class="account-value">{{ languageLabel }}</span
                ><ChevronRight class="account-arrow" />
              </button>
              <div
                v-if="accountSub === 'language'"
                class="account-submenu"
                role="menu"
                aria-label="语言"
              >
                <button
                  v-for="opt in languageChoices"
                  :key="opt.v"
                  class="plain"
                  role="menuitemradio"
                  :aria-checked="language === opt.v"
                  @click="setLanguage(opt.v)"
                >
                  <span>{{ opt.label }}</span>
                  <svg
                    v-if="language === opt.v"
                    class="menu-check"
                    width="14"
                    height="14"
                    viewBox="0 0 16 16"
                    fill="none"
                    aria-hidden="true"
                  >
                    <path
                      d="M3.53564 8.17857L6.39279 11.75L12.4642 4.25"
                      stroke="currentColor"
                      stroke-width="1"
                      stroke-linecap="round"
                      stroke-linejoin="round"
                    />
                  </svg>
                </button>
              </div>
            </div>
            <hr />
            <button
              class="plain account-item"
              role="menuitem"
              @click="
                menu = '';
                act(logout);
              "
            >
              退出登录
            </button>
          </div>
        </template>
      </header>
      <main>
        <div v-if="!team && page !== 'settings'" class="setup">
          <div class="logo"><Workflow /></div>
          <h1>欢迎使用 GoShare</h1>
          <p>
            创建你的 OpenCode Go / Go Plus 车队，或使用车主发来的邀请链接加入。
          </p>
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
                      ? "月度额度已用 " + Math.round(monthly.percent) + "%"
                      : "月度额度尚未同步"
                  }}
                </h1>
                <p v-if="monthly" class="usage-caption">
                  {{ isEnglish() ? "Go usage" : "Go 用量" }}<span
                    class="usage-caption-dot"
                    aria-hidden="true"
                    >·</span
                  >{{ expiryCaption
                  }}<template v-if="paceCaption"
                    ><span class="usage-caption-dot" aria-hidden="true">·</span
                    ><strong v-if="paceWarning" class="text-warning">{{
                      paceCaption
                    }}</strong
                    ><span v-else>{{ paceCaption }}</span></template
                  ><span v-if="paused" class="red">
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
                <div class="cardtitle"><span>限额</span><ChevronRight /></div>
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
                <div class="cardtitle"><span>模型</span><ChevronRight /></div>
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
                  <b class="clip">{{ m.model }}</b><b class="right">{{
                    pct(m.calls / data.summary.calls)
                  }}</b>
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
              <hr />
              <h3>语言</h3>
              <div class="buttons">
                <button
                  v-for="opt in languageChoices"
                  :key="opt.v"
                  :class="{ dark: language === opt.v }"
                  @click="setLanguage(opt.v)"
                >
                  {{ opt.label }}
                </button>
              </div>
            </div>
            <div class="box">
              <h2>我的车队</h2>
              <div v-for="t in data.teams" class="rank row">
                {{ t.name
                }}<small>{{ t.owner === me.id ? "车主" : "成员" }}</small>
                <div class="right row">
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
                  <p v-if="page === 'keys'">
                    管理个人 API 密钥并查看接入信息。
                  </p>
                  <p v-else-if="page === 'guide'">
                    查看接入配置、支持的接口与调用方式。
                  </p>
                  <p v-else>{{ team.name }} · {{ mine ? "车主" : "成员" }}</p>
                </div>
                <button
                  v-if="page === 'keys'"
                  class="dark"
                  @click="open('key')"
                >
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
                            <th>状态</th>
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
                                <code class="key-prefix">{{ k.prefix }}…</code>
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
                            <td>
                              <span
                                class="usage-tag"
                                :class="k.disabled ? 'warn' : 'good'"
                                >{{ k.disabled ? "禁用" : "正常" }}</span
                              >
                            </td>
                            <td class="number">
                              <div class="key-actions">
                                <button
                                  type="button"
                                  class="row-action"
                                  @click="toggleKey(k)"
                                >
                                  {{ k.disabled ? "恢复" : "禁用" }}
                                </button>
                                <button
                                  type="button"
                                  class="row-action red"
                                  @click="confirm('revoke', k.id)"
                                >
                                  删除
                                </button>
                              </div>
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
                              >密钥加密保存，请勿分享给他人；泄露后请立即删除。</small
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
                        {
                          method: 'GET',
                          path: '/v1/models',
                          label: '模型列表',
                        },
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
              :aria-invalid="!!errors.auth"
            /><span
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
          <button type="button" @click="dismissDemoNotice(true)">
            不再提醒
          </button>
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
    <Teleport to="body">
      <div
        v-if="flyoutNav"
        class="side-flyout"
        role="group"
        :aria-label="flyoutNav.title"
        :style="{ left: flyoutPos.left + 'px', top: flyoutPos.top + 'px' }"
        @click.stop
      >
        <p aria-hidden="true">{{ flyoutNav.title }}</p>
        <button
          v-for="sub in flyoutNav.children || []"
          :key="sub[0]"
          type="button"
          class="plain"
          :class="{ active: sub[0] === page }"
          @click="go(sub[0])"
        >
          <span class="clip">{{ sub[1] }}</span><span
            v-if="sub[0] === 'invite' && data.applications?.length"
            class="right badge"
            >{{ data.applications.length }}</span
          >
        </button>
      </div>
      <div
        v-if="tip"
        class="side-tooltip"
        role="tooltip"
        :style="{ left: tip.left + 'px', top: tip.top + 'px' }"
      >
        {{ tip.text }}
      </div>
    </Teleport>
    <div v-if="toast" class="toast" role="status">{{ toast }}</div>
  </div>
</template>
