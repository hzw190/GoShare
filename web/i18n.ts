import { computed, ref } from "vue";

export type LanguagePref = "auto" | "zh" | "en";

function readPref(): LanguagePref {
  try {
    const v = localStorage.getItem("language");
    return v === "zh" || v === "en" || v === "auto" ? v : "zh";
  } catch {
    return "zh";
  }
}

function systemLanguage(): "zh" | "en" {
  const nav = typeof navigator !== "undefined" ? navigator.language || "" : "";
  return nav.toLowerCase().startsWith("zh") ? "zh" : "en";
}

function resolve(pref: LanguagePref): "zh" | "en" {
  return pref === "auto" ? systemLanguage() : pref;
}

export const language = ref<LanguagePref>(readPref());

export const languageLabel = computed(() =>
  language.value === "zh"
    ? "简体中文"
    : language.value === "en"
      ? "English"
      : "自动",
);

export const languageChoices: { v: LanguagePref; label: string }[] = [
  { v: "auto", label: "自动" },
  { v: "zh", label: "简体中文" },
  { v: "en", label: "English" },
];

export function isEnglish(): boolean {
  return resolve(language.value) === "en";
}

export function setLanguage(value: string) {
  if (value !== "auto" && value !== "zh" && value !== "en") return;
  try {
    localStorage.setItem("language", value);
  } catch {
    // Storage may be unavailable in private mode; still apply this session.
  }
  language.value = value;
  location.reload();
}

const en: Record<string, string> = {
  首页: "Home",
  我的份额: "My Share",
  用量: "Usage",
  日志: "Logs",
  请求: "Requests",
  错误: "Errors",
  审计: "Audit",
  车队: "Crew",
  成员: "Members",
  规则: "Rules",
  邀请: "Invite",
  订阅: "Subscription",
  "API 密钥": "API Keys",
  接入指南: "Integration Guide",
  设置: "Settings",
  搜索: "Search",
  搜索控制台: "Search console",
  账号菜单: "Account menu",
  主题: "Theme",
  语言: "Language",
  跟随系统: "System",
  浅色: "Light",
  深色: "Dark",
  自动: "Auto",
  简体中文: "Chinese",
  English: "English",
  切换车队: "Switch crew",
  "切换车队：": "Switch crew: ",
  退出登录: "Sign out",
  示例数据: "Sample data",
  示例账号: "Sample account",
  登录: "Log in",
  注册: "Sign up",
  "登录 GoShare": "Log in to GoShare",
  "注册 GoShare": "Sign up for GoShare",
  创建账号: "Create account",
  "已有账号，去登录": "Already have an account? Log in",
  创建团队: "Create team",
  "创建团队：": "Create team: ",
  创建车队: "Create crew",
  "创建车队…": "Create crew…",
  加入车队: "Join crew",
  "加入车队…": "Join crew…",
  加入其他车队: "Join another crew",
  切换: "Switch",
  当前车队: "Current crew",
  管理: "Manage",
  管理预算: "Manage budget",
  管理订阅: "Manage subscription",
  查看成员: "View members",
  邀请成员: "Invite members",
  查看详情: "Details",
  查看用量: "View usage",
  查看全部: "View all",
  查看邀请: "View invite",
  查看接入指南: "View integration guide",
  刷新: "Refresh",
  "保存中…": "Saving…",
  "加载中…": "Loading…",
  "删除中…": "Deleting…",
  导出中: "Exporting",
  "正在载入…": "Loading…",
  "正在载入控制台…": "Loading console…",
  "正在载入用量…": "Loading usage…",
  "正在验证…": "Verifying…",
  "正在获取官方模型列表…": "Loading official model list…",
  载入失败: "Failed to load",
  重试: "Retry",
  关闭: "Close",
  取消: "Cancel",
  确认: "Confirm",
  删除: "Delete",
  移除: "Remove",
  编辑: "Edit",
  复制: "Copy",
  已复制: "Copied",
  已复制完整密钥: "Full key copied",
  复制密钥: "Copy key",
  复制完整密钥: "Copy full key",
  复制地址: "Copy address",
  复制链接: "Copy link",
  复制邀请码: "Copy invite code",
  复制配置: "Copy config",
  "复制请求 ID": "Copy request ID",
  复制请求元数据: "Copy request metadata",
  保存: "Save",
  保存规则: "Save rule",
  更换密钥: "Replace key",
  重新生成链接: "Regenerate link",
  生成邀请链接: "Generate invite link",
  生成密钥: "Generate key",
  创建个人密钥: "Create personal key",
  创建密钥: "Create key",
  "创建密钥后即可在客户端调用网关。":
    "Create a key to call the gateway from your client.",
  创建了个人密钥: "created a personal key",
  创建了车队: "Created crew",
  立即同步: "Sync now",
  自动同步: "Auto sync",
  自动同步额度: "Auto-sync quota",
  更新密码: "Update password",
  修改密码: "Change password",
  确认操作: "Confirm action",
  确认删除: "Confirm delete",
  "确认删除这条规则？删除后该对象恢复使用团队默认。":
    "Delete this rule? This target will fall back to the team default.",
  再次确认: "Confirm again",
  我知道了: "Got it",
  不再提醒: "Don't show again",
  登录已过期: "Session expired",
  "刷新失败，正在显示上次数据": "Refresh failed. Showing the last data.",
  请求失败: "Request failed",
  "服务响应异常，请刷新后重试": "Service error. Please refresh and try again.",
  "无法连接 GoShare 服务，请检查后重试":
    "Cannot reach the GoShare service. Check your connection and try again.",
  资源不存在: "Resource not found",
  未找到此请求或无权查看: "Request not found or access denied",
  无法处理请求: "Unable to process request",
  未授权: "Unauthorized",
  禁止访问: "Forbidden",
  请求超时: "Request timeout",
  请求体过大: "Request body too large",
  请求错误: "Bad request",
  需要付款: "Payment required",
  请求限流: "Rate limited",
  服务不可用: "Service unavailable",
  服务器错误: "Server error",
  网关超时: "Gateway timeout",
  网关错误: "Gateway error",
  未知错误: "Unknown error",
  其他错误: "Other error",
  成功: "Success",
  失败: "Failed",
  已取消: "Cancelled",
  已拒绝: "Rejected",
  等待审核: "Pending review",
  已结算: "Settled",
  已过期: "Expired",
  有效: "Active",
  已开启: "On",
  未开启: "Off",
  已绑定: "Bound",
  未绑定: "Not bound",
  未同步: "Not synced",
  待同步: "Pending sync",
  待核对: "To verify",
  计量待核对: "Billing to verify",
  进行中: "In progress",
  已完成: "Completed",
  已删除: "Deleted",
  已保存: "Saved",
  已更新: "Updated",
  已创建: "Created",
  已移除: "Removed",
  已恢复全部模型: "All models restored",
  已保存模型规则: "Model rule saved",
  "已删除规则，恢复使用团队默认": "Rule deleted. Team default is restored.",
  已更新额度分配: "Allocation updated",
  已同步官方额度: "Official quota synced",
  "官方额度已同步，全队成员共享同一组额度窗口。":
    "Official quota synced. All members share the same quota windows.",
  操作已完成: "Done",
  成员已加入: "Member added",
  加入申请: "Join requests",
  待处理: "Pending",
  同意: "Approve",
  拒绝: "Reject",
  同意后加入车队: "Approve to join crew",
  "同意 Mika 加入": "Approve Mika to join",
  同意陈宇加入: "Approve Chen Yu to join",
  确认申请加入: "Confirm request to join",
  "确认拒绝这次入队申请？": "Reject this join request?",
  申请加入车队: "Request to join crew",
  "申请已发送，等待车主审核": "Request sent. Waiting for owner approval.",
  待审核申请: "Pending requests",
  暂无待审核的申请: "No pending requests",
  入队申请: "Join requests",
  仅车主可审核: "Owner only",
  "仅车主可以修改。": "Owner only.",
  仅车主可查看邀请管理: "Only the owner can manage invites",
  "登录后即可查看车队邀请。": "Log in to view crew invitations.",
  等待车主审核: "Waiting for owner approval",
  对方注册并申请: "They sign up and apply",
  "生成后发给成员，对方注册并申请加入。":
    "Share the link after generating it; members sign up and request to join.",
  邀请流程: "Invite flow",
  邀请链接: "Invite link",
  邀请有效期: "Invite expiry",
  邀请状态: "Invite status",
  邀请链接或邀请码: "Invite link or code",
  链接已失效: "Link expired",
  "旧链接无法恢复，请重新生成。":
    "Old links cannot be restored. Generate a new one.",
  "链接 7 天内有效。关闭后如需新链接，请重新生成。":
    "Links are valid for 7 days. Generate a new link after closing.",
  "7 天有效，可多人使用": "Valid for 7 days, multi-use",
  有效期内可多人使用: "Valid until expiry, multi-use",
  有效期: "Valid until",
  "有效期 · 7 天": "Valid 7 days",
  "有效期 7 天": "Valid for 7 days",
  撤销: "Revoke",
  撤销链接: "Revoke link",
  正常: "Active",
  禁用: "Disabled",
  恢复: "Restore",
  密钥已禁用: "Key disabled",
  密钥已恢复: "Key restored",
  撤销了邀请链接: "Invite link revoked",
  已生成邀请链接: "Invite link generated",
  生成了邀请链接: "Invite link generated",
  "现有邀请链接会立即失效。已提交的申请会保留。":
    "The current invite link will be invalidated immediately. Submitted requests are kept.",
  上一份邀请已过期: "The previous invite expired",
  尚未生成邀请链接: "No invite link yet",
  "Go 已绑定": "Go connected",
  "Go 未绑定": "Go not connected",
  "Go 已暂停 · ": "Go paused · ",
  示例车队: "Sample crew",
  "Go 用量": "Go usage",
  "Go 订阅": "Go subscription",
  "Go Plus 订阅": "Go Plus subscription",
  "Go Teams 订阅": "Go Teams subscription",
  月度额度已用: "Monthly quota used",
  月度额度尚未同步: "Monthly quota not synced",
  我的用量: "My usage",
  "Go 用量 · ": "Go usage · ",
  "150%": "150%",
  "100%": "100%",
  "50%": "50%",
  "0%": "0%",
  预测: "Forecast",
  月度上限: "Monthly limit",
  "本月累计用量与预测": "Cumulative usage and forecast this month",
  "截至目前的日均用量，按额度重置时间推算":
    "Average daily use so far, extrapolated to when the allowance resets",
  日均: "Daily avg",
  限额: "Limits",
  "该车队的 Go 用量何时重置": "When this crew's Go usage resets",
  "5 小时窗口": "5-hour window",
  每周: "Weekly",
  每月: "Monthly",
  已用: "Used",
  "已用 ": "Used ",
  模型: "Model",
  本周期请求最多: "Most requested this cycle",
  Tokens: "Tokens",
  车队成员: "Crew members",
  "本期消耗额度占比 ·": "Quota share this period ·",
  成员数量不限: "Unlimited members",
  审核申请: "Review requests",
  本周期暂无请求: "No requests this cycle",
  "最近 40 条请求": "Last 40 requests",
  详情: "Details",
  "本周没有更改。": "No changes this week.",
  本周期暂无成员用量: "No member usage this cycle",
  本账期月度用量走势: "Monthly usage trend this cycle",
  "按本周期日均量线性外推，仅供参考":
    "Linear extrapolation from daily average this cycle, for reference only",
  已达到: "Reached",
  "上限。": " limit.",
  已达到速率限制: "Rate limit reached",
  "已达到速率限制 · ": "Rate limit reached · ",
  "已超出 ": "Exceeded ",
  "剩余 ": "Remaining ",
  到期: "Expires",
  后: " left",
  后重置: " until reset",
  后过期: " until expiry",
  不久: "Soon",
  现在: "Now",
  当天: "Today",
  本月消耗额度: "Quota used this month",
  本月剩余: "Remaining this month",
  本周期: "This cycle",
  "近 ": "Last ",
  "近 1 小时": "Last hour",
  "近 24 小时": "Last 24 hours",
  "近 7 天": "Last 7 days",
  "近 14 天": "Last 14 days",
  "近 30 天": "Last 30 days",
  今天: "Today",
  不限时间: "All time",
  时间范围: "Time range",
  图表指标: "Chart metric",
  每日消耗额度: "Daily quota usage",
  每小时消耗额度: "Hourly quota usage",
  "所选范围内的消耗额度与 tokens 用量。":
    "Quota used and tokens consumed in the selected range.",
  消耗额度: "Quota used",
  按模型统计用量: "Usage by model",
  "所选时间范围内按模型的明细。": "Per-model details for the selected range.",
  请求日志: "Request logs",
  "首 Token 耗时": "First token",
  "首个 Token 耗时": "First-token time",
  "首个 Token 耗时（毫秒）": "First-token time (ms)",
  "首个 Token": "First token",
  耗时: "Duration",
  "耗时（毫秒）": "Duration (ms)",
  时间: "Time",
  状态: "Status",
  模型原价: "Model cost",
  "模型原价（与官方控制台「费用」一致）":
    "Model cost (same as “Cost” in the official console)",
  "Go 订阅价口径：官方已用额度 ÷ 6（Go 完整月度额度 $10）":
    "Go subscription basis: official used quota ÷ 6 (full monthly Go quota $10)",
  用户: "User",
  输入: "Input",
  输出: "Output",
  缓存读取: "Cache read",
  缓存写入: "Cache write",
  推理: "Reasoning",
  合计: "Total",
  总计: "Total",
  操作: "Actions",
  资源: "Resource",
  变更: "Change",
  修改人: "Changed by",
  类型: "Type",
  模型列表: "Model list",
  聊天补全: "Chat completions",
  端点: "Endpoint",
  产品: "Product",
  月预算: "Monthly budget",
  月消耗: "Monthly usage",
  周消耗: "Weekly usage",
  "5 小时消耗": "5-hour usage",
  分配: "Allocation",
  权重: "Weight",
  占比: "Share",
  我的权重: "My weight",
  占车队: "of crew",
  规则数: "Rules",
  另有规则的对象: "Targets with rules",
  团队默认: "Team default",
  "所有人都使用团队默认设置。": "Everyone uses the team default.",
  "所有人都可以使用全部模型。": "Everyone can use all models.",
  "所有人默认可以使用的模型，个人规则可覆盖。":
    "Models everyone can use by default; personal rules take precedence.",
  没有任何规则: "No rules yet",
  还没有规则: "No rules yet",
  添加规则: "Add rule",
  删除规则: "Delete rule",
  编辑规则: "Edit rule",
  "查看规则的适用对象和具体内容。": "View rule targets and their model access.",
  模型范围: "Model scope",
  访问权限: "Access",
  允许全部模型: "Allow all models",
  仅允许所选模型: "Allow selected models",
  当前已允许全部模型: "All models are currently allowed",
  "请至少选择一个模型，或选择允许全部模型。":
    "Select at least one model, or allow all models.",
  "请为每位成员填写 1 至 10000 的整数权重":
    "Enter a whole-number weight from 1 to 10000 for each member.",
  请选择至少一位成员: "Select at least one member",
  所属成员: "Member",
  "规则只控制成员可以使用的模型；个人规则优先于团队默认。":
    "Rules only control which models members can use; personal rules take precedence over the team default.",
  分配方式: "Allocation mode",
  平均分配: "Equal split",
  自定义权重: "Custom weights",
  自由使用: "Free use",
  车队月度预算: "Crew monthly budget",
  "车队月度预算（美元）": "Monthly budget (USD)",
  车队月预算: "Crew monthly budget",
  "个人 5 小时预算为月预算的 20%，每周为 50%。":
    "Personal 5-hour budget is 20% of the monthly budget; weekly is 50%.",
  "5 小时与每周预算为月预算的 20% / 50%。":
    "5-hour and weekly budgets are 20% / 50% of the monthly budget.",
  保存额度分配: "Save allocation",
  额度分配: "Quota allocation",
  额度设置: "Quota settings",
  分配规则: "Allocation rules",
  分配详情: "Allocation details",
  额度: "Quota",
  额度重置: "Quota reset",
  我的额度: "My quota",
  我的消耗额度走势: "My quota usage trend",
  "本月消耗 /": "Monthly usage /",
  个人月预算: "Personal monthly budget",
  "个人月预算 ": "Personal monthly budget ",
  "当前未设置个人预算，仅统计用量。":
    "No personal budget set; usage is tracked only.",
  "未设置本地月度预算，仅统计用量": "No local monthly budget; usage only",
  未设个人上限: "No personal limit",
  未设上限: "No limit",
  全队共享: "Shared by crew",
  本地月预算: "Local monthly budget",
  "本月消耗额度 ": "Quota used this month ",
  "本月消耗额度已超出 ": "Monthly quota exceeded ",
  本期消耗额度: "Quota used this period",
  本期请求: "Requests this period",
  本期: "This period",
  分摊: "Allocated",
  "管理成员、消耗额度与额度分配。":
    "Manage members, quota usage, and allocation.",
  配额分配: "Quota allocation",
  成员席位: "Member seats",
  车主: "Owner",
  我: "Me",
  退出车队: "Leave crew",
  模型规则: "Model rules",
  "暂无成员。": "No members yet.",
  受让人: "Assignee",
  莫: "Mo",
  林简: "Lin Jian",
  陈宇: "Chen Yu",
  周岚: "Zhou Lan",
  更新了成员分配和本地预算: "updated member allocation and local budget",
  "绑定了 Go 订阅": "bound a Go subscription",
  绑定了上游密钥: "Bound upstream key",
  更改了规则: "changed a rule",
  移除了成员: "removed a member",
  加入了车队: "joined the crew",
  开启了自动同步: "enabled auto sync",
  关闭了自动同步: "disabled auto sync",
  更新了订阅: "updated the subscription",
  修改了密码: "changed the password",
  "管理个人 API 密钥并查看接入信息。":
    "Manage personal API keys and view connection details.",
  "个人 API 密钥": "Personal API keys",
  "密钥仅用于当前车队，所有密钥共用个人预算。":
    "Keys only work in this crew and share your personal budget.",
  名称: "Name",
  密钥: "Key",
  创建时间: "Created",
  "每个成员最多创建 10 个密钥 · 完整密钥加密保存，可随时复制":
    "Each member can create up to 10 keys · full keys are stored encrypted and can be copied anytime",
  尚未创建个人密钥: "No personal key yet",
  密钥名称: "Key name",
  "例如，工作电脑": "e.g. Work laptop",
  "例如，研发小组": "e.g. Engineering team",
  接入信息: "Connection details",
  "客户端使用以下地址与认证方式。":
    "Use the endpoint and authentication below in your client.",
  "API 基础地址": "API base URL",
  认证方式: "Authentication",
  使用提示: "Tips",
  按车队隔离: "Isolated by crew",
  "每个密钥仅在所属车队内有效，所有密钥共用个人预算。":
    "Each key is valid only in its crew; all keys share your personal budget.",
  谨慎保管: "Keep it safe",
  "密钥加密保存，勿分享给他人；泄露后请立即撤销。":
    "Keys are stored encrypted. Do not share them; revoke immediately if leaked.",
  "密钥加密保存，请勿分享给他人；泄露后请立即撤销。":
    "Keys are stored encrypted. Do not share them; revoke immediately if leaked.",
  "密钥加密保存，请勿分享给他人；泄露后请立即删除。":
    "Keys are stored encrypted. Do not share them; delete immediately if leaked.",
  "请立即复制并妥善保管。关闭后无法再次查看。":
    "Copy and store it now. It cannot be viewed again after closing.",
  "旧密钥已重新生成，已复制新密钥": "Old key regenerated and new key copied",
  "撤销后，使用此密钥的客户端将无法继续请求。":
    "Clients using this key will no longer be able to send requests.",
  "删除后，使用此密钥的客户端将无法继续请求，且无法恢复。":
    "Clients using this key will no longer be able to send requests. This cannot be undone.",
  "查看接入配置、支持的接口与调用方式。":
    "View setup, supported endpoints, and how to call them.",
  "连接 OpenCode": "Connect OpenCode",
  支持的接口: "Supported endpoints",
  "1. 请车主绑定 Go / Go Plus 订阅，在「API 密钥」创建个人密钥，保存到客户端环境变量 GOSHARE_API_KEY。":
    "1. The owner binds a Go / Go Plus subscription, then you create a personal key in “API Keys” and save it to GOSHARE_API_KEY.",
  "2. 将以下示例合并到 OpenCode v2 的 opencode.json。根据订阅可用模型调整 ID，下方示例适用于聊天补全接口。":
    "2. Merge the example below into opencode.json for OpenCode v2. Adjust IDs based on available models; the example below uses the chat completions endpoint.",
  "认证使用 Authorization: Bearer <个人密钥> 或 x-api-key。不同模型使用各自的原生协议，网关不转换协议。":
    "Authenticate with Authorization: Bearer <personal key> or x-api-key. Each model uses its native protocol; the gateway does not translate protocols.",
  "管理 OpenCode Go / Go Plus 订阅、密钥与官方额度同步。":
    "Manage OpenCode Go / Go Plus subscription, key, and official quota sync.",
  "OpenCode Go / Go Plus 订阅": "OpenCode Go / Go Plus subscription",
  订阅已暂停: "Subscription paused",
  订阅运行中: "Subscription active",
  官方额度: "Official quota",
  订阅信息: "Subscription info",
  绑定说明: "Binding notes",
  方案: "Plan",
  "绑定 Go / Go Plus 订阅": "Bind Go / Go Plus subscription",
  "尚未绑定 Go / Go Plus 订阅": "No Go / Go Plus subscription bound",
  绑定订阅后即可跟踪车队用量: "Bind a subscription to track crew usage",
  "绑定 Go / Go Plus 订阅后显示官方额度":
    "Bind Go / Go Plus to view official quota",
  "绑定 Go / Go Plus 订阅后显示官方额度曲线":
    "Bind Go / Go Plus to view the official quota chart",
  "订阅由车主管理。": "The owner manages the subscription.",
  "订阅由车主管理，成员无需单独绑定。":
    "The owner manages the subscription; members do not need to bind separately.",
  "使用车主的 Go / Go Plus API 密钥绑定，绑定后自动同步官方额度；建议先在官方后台关闭额外用量付费。":
    "Bind with the owner's Go / Go Plus API key to sync official quota automatically. Disable extra usage billing in the official console first.",
  "绑定后全队成员共享官方额度。":
    "All crew members share the official quota after binding.",
  "绑定前先验证密钥，保存后仅用于调用官方接口。":
    "The key is verified before binding and only used to call official APIs.",
  "添加前建议在官方关闭额外用量扣费。":
    "Recommended: disable extra usage billing in the official console before adding.",
  "我已确认上游条款与必要的共享授权。":
    "I confirm the upstream terms and necessary sharing authorization.",
  "Go / Go Plus API 密钥": "Go / Go Plus API key",
  验证并绑定: "Verify and bind",
  断开订阅: "Unbind subscription",
  断开前请确认: "Confirm before unbinding",
  "断开后全队请求暂停并清除官方额度快照，成员密钥与账本保留。":
    "After unbinding, crew requests pause and the official quota snapshot is cleared; member keys and ledgers remain.",
  "全队的请求将暂停，官方额度快照将被清除。个人账本和成员密钥保留。":
    "Crew requests will pause and the official quota snapshot will be cleared. Personal ledgers and member keys remain.",
  "5 小时、每周与每月窗口的官方用量百分比。":
    "Official usage percentages for the 5-hour, weekly, and monthly windows.",
  "每 2 分钟或窗口重置时刷新官方用量。":
    "Official quota refreshes every 2 minutes or when a window resets.",
  上次同步: "Last sync",
  订阅管理: "Subscription management",
  账单: "Billing",
  轮胎: "Tires",
  "创建完成后可到车队页面进行用量分配。":
    "After creating, you can allocate usage from the crew page.",
  请输入邀请链接或邀请码: "Enter an invite link or code",
  请输入车队名称: "Enter a crew name",
  请输入昵称: "Enter a display name",
  请输入邮箱: "Enter your email",
  请输入密码: "Enter your password",
  请输入正确的邮箱地址: "Enter a valid email address",
  "密码至少需要 10 个字符": "Password must be at least 10 characters",
  "密码不能超过 72 个字符": "Password must be at most 72 characters",
  密码: "Password",
  邮箱: "Email",
  昵称: "Display name",
  车队名称: "Crew name",
  "至少 10 位": "At least 10 characters",
  请输入当前密码: "Enter your current password",
  请输入新密码: "Enter a new password",
  新密码: "New password",
  当前密码: "Current password",
  "新密码需为 10 至 72 个字符。": "New password must be 10–72 characters.",
  密码已修改: "Password updated",
  请输入密钥名称: "Enter a key name",
  "请输入 Go / Go Plus API 密钥": "Enter your Go / Go Plus API key",
  "请输入 0 至 1000000 的月度预算": "Enter a monthly budget from 0 to 1000000",
  显示成员: "Visible members",
  当前成员: "Current members",
  全选: "Select all",
  清空: "Clear",
  清除: "Clear",
  清除筛选: "Clear filters",
  关闭筛选: "Close filters",
  重置筛选: "Reset filters",
  添加筛选: "Add filter",
  "移除筛选：": "Remove filter: ",
  替换筛选: "Replace filter",
  "状态、模型、成员…": "Status, model, member…",
  按: "By ",
  排序: "Sort",
  输入页面名称: "Enter page name",
  "没有匹配的结果。": "No matching results.",
  没有匹配的记录: "No matching records",
  没有匹配的请求: "No matching requests",
  "没有匹配的模型。": "No matching models.",
  "没有匹配的页面。": "No matching pages.",
  "日志-": "Logs-",
  "日志保留 30 天。": "Logs are kept for 30 days.",
  上一条请求: "Previous request",
  下一条请求: "Next request",
  请求详情: "Request details",
  关闭详情: "Close details",
  更多操作: "More actions",
  "请求 ID": "Request ID",
  请求状态: "Request status",
  "HTTP 状态": "HTTP status",
  推理协议: "Inference protocol",
  结果: "Result",
  结束原因: "Stop reason",
  自然结束: "Natural stop",
  达到长度上限: "Length limit",
  "达到 Token 上限": "Token limit",
  停止序列: "Stop sequence",
  调用工具: "Tool call",
  调用函数: "Function call",
  内容过滤: "Content filter",
  回合结束: "Turn end",
  回合暂停: "Turn paused",
  不可用: "Unavailable",
  暂无: "None",
  无: "None",
  无可用模型: "No models available",
  未知成员: "Unknown member",
  未生成: "Not generated",
  未找到: "Not found",
  已设置: "Set",
  已有规则: "Existing rules",
  "此时间段内没有请求。": "No requests in this period.",
  "此时间段内没有模型用量。": "No model usage in this period.",
  此时间段内没有用量: "No usage in this period.",
  "此期间暂无已完成的请求。": "No completed requests in this period.",
  "所选范围内的全队详细请求活动。":
    "All crew request activity in the selected range.",
  "所选范围内你的详细请求活动。":
    "Your detailed request activity in the selected range.",
  此工作区的所有推理请求: "All inference requests in this workspace",
  你在此工作区的推理请求: "Your inference requests in this workspace",
  "，按时间从新到旧排列。日志保留 30 天。":
    ", newest first. Logs are kept for 30 days.",
  "此工作区的所有配置变更，按时间从新到旧排列。日志保留 30 天。":
    "All configuration changes in this workspace, newest first. Logs are kept for 30 days.",
  "按 HTTP 状态统计最近 30 天内的请求结果。":
    "Request results by HTTP status over the last 30 days.",
  "查看请求 ": "View request ",
  "请求 #": "Request #",
  无匹配: "No matches",
  尚无数据: "No data yet",
  成功率: "Success rate",
  按模型: "By model",
  按成员: "By member",
  按状态: "By status",
  按时间: "By time",
  所有模型: "All models",
  全部成员: "All members",
  全部模型: "All models",
  全部: "All",
  其他: "Other",
  "1 个模型 · 1 个服务商": "1 model · 1 provider",
  按车队统计用量: "Usage by crew",
  请重新同步额度: "Resync quota",
  尚未生成: "Not generated yet",
  会话忙碌: "Session busy",
  外观: "Appearance",
  管理个人偏好和工作空间: "Manage personal preferences and workspace",
  我的车队: "My crews",
  解散车队: "Dissolve crew",
  "解散后所有成员将被移出车队，车队数据、邀请、个人密钥和额度规则将被删除，且无法恢复。":
    "All members will be removed, and crew data, invites, personal keys, and quota rules will be permanently deleted.",
  "退出车队将撤销你在此车队的所有个人密钥。":
    "Leaving the crew revokes all your personal keys in it.",
  "该成员将失去车队访问权限，其个人密钥会立即失效。":
    "This member will lose crew access and their personal keys will be invalidated immediately.",
  "管理邀请链接与入队申请。": "Manage invite links and join requests.",
  提示: "Notice",
  我想: "I want",
  API: "API",
  车队预算: "Crew budget",
  预算: "budget",
  条请求: "requests",
  搜索成员和资源: "Search members and resources",
  本周期成员用量累计走势: "Cumulative member usage this cycle",
  打开侧栏: "Open sidebar",
  收起侧栏: "Collapse sidebar",
  展开侧栏: "Expand sidebar",
  "输入、输出、推理与缓存 Token 合计":
    "Total input, output, reasoning, and cached tokens",
  "按回执中的 10 刀 Go 订阅消耗额度汇总":
    "Sum of receipt quota usage on the $10 Go subscription basis",
  "角色 · 成员": "Role · Member",
  人: "members",
  提交: "Submitted",
  车主审核通过: "Approved by owner",
  位成员: "members",
  名成员: "members",
  请求数: "Requests",
  个人规则: "Personal rules",
  "个人规则 ·": "Personal rules ·",
  个模型: "models",
  加密保存密钥: "Encrypted key storage",
  加载更多: "Load more",
  周: "W",
  导出: "Export",
  已加入车队: "Joined crew",
  当前邀请有效至: "Current invite valid until",
  "当前为示例数据，加入或创建车队请先登录。":
    "This is sample data. Log in to join or create a crew.",
  您好: "Hello",
  "所选范围内各成员的消耗汇总，成员之间可见；金额按 10 刀 Go 订阅消耗额度计算。":
    "Member usage summary for the selected range; visible to members. Amounts use the $10 Go subscription quota basis.",
  打开链接注册并提交申请: "Open the link, sign up, and submit a request",
  本周: "This week",
  项更改: "changes",
  林: "L",
  陈: "C",
  "查看车队请求、Tokens 用量、消耗额度和本地预算。":
    "View crew requests, token usage, quota usage, and local budget.",
  "查看个人额度分配、消耗进度与用量明细。":
    "View personal quota allocation, consumption progress, and usage details.",
  视图: "View",
  默认模型: "Default model",
  用左右方向键查看每日成员用量: "Use arrow keys to view daily member usage",
  用左右方向键查看每日用量: "Use arrow keys to view daily usage",
  条待审核: "pending",
  "· 车队套餐": "· Crew plan",
  车队套餐: "Crew plan",
  "预估请求数 / 5 小时": "Est. requests / 5h",
  预估请求数: "Est. requests",
  "5 小时": "5h",
  车队用量: "Crew usage",
  你的份额: "Your share",
  新: "New",
  个对话模型: "chat models",
  "每个模型都有各自的每月美元额度，且所有 Go 模型共用相同的指标，因此使用一个模型会减少其他模型的可用额度。":
    "Each model has its own monthly USD limit; all Go models share one pool, so using one reduces availability for the others.",
  "下表中的「车队用量」和「你的份额」口径均为模型原价，实际拼车消耗额度请以用量中的「消耗额度」为准。":
    "“Crew usage” and “Your share” below use model cost; see “Quota used” in Usage for actual quota usage.",
  所有人仅可使用以下: "Only the following",
  "个模型：": " models are allowed:",
  收起: "Collapse",
  个人密钥已失效: "Personal key invalidated",
  重新生成了旧版个人密钥: "Regenerated legacy personal key",
  撤销了个人密钥: "Revoked personal key",
  删除了个人密钥: "Deleted personal key",
  禁用了个人密钥: "Disabled personal key",
  恢复了个人密钥: "Restored personal key",
  "生成了 7 天有效的邀请链接": "Generated a 7-day invite link",
  "断开了 Go 订阅": "Disconnected Go subscription",
  已解除绑定: "Unbound",
  车队已解散: "Crew dissolved",
  "已离队，个人密钥已撤销": "Left crew; personal key revoked",
  申请已拒绝: "Request rejected",
  拒绝了: "Rejected",
};

const patterns: Array<[RegExp, string]> = [
  [/^查看全部 (\d+) 个对话模型$/, "Show all $1 chat models"],
  [/^所有人仅可使用以下 (\d+) 个模型：$/, "Allowed models for everyone ($1):"],
  [/^允许 (\d+) 个模型：(.*)$/, "Allowed $1 model(s): $2"],
  [
    /^成员 (.+) 已离队，个人密钥已撤销$/,
    "$1 left the crew; personal key revoked",
  ],
  [/^同意 (.+) 加入$/, "Approved $1 to join"],
  [/^拒绝了 (.+) 的申请$/, "Rejected $1's request"],
  [
    /^车主已解散车队「(.+)」，你已不再是该车队成员。$/,
    "The owner dissolved the crew “$1”. You are no longer a member.",
  ],
  [/^Go 已暂停 · (.*)$/, "Go paused · $1"],
  [/^按(.+)排序$/, "Sort by $1"],
  [/^按(.+)$/, "By $1"],
  [/^本周 (\d+) 项更改$/, "$1 changes this week"],
  [/^(\d+) 条待审核$/, "$1 pending"],
  [/^(\d+) 人$/, "$1 members"],
  [/^(.+) · (\d+) 人$/, "$1 · $2 members"],
  [/^(\d+) 位成员 · (.+)$/, "$1 members · $2"],
  [/^Go 用量 · (.*)$/, "Go usage · $1"],
  [/^已用 (\d+)%$/, "Used $1%"],
  [/^月度额度已用 (\d+)%$/, "Monthly quota $1% used"],
  [/^已超出 (.*)$/, "Exceeded $1"],
  [/^近 (\d+) 天$/, "Last $1 days"],
  [/^近 (\d+) 小时$/, "Last $1 hours"],
  [/^第 (\d+)$/, "#$1"],
  [/^(\d+) 位成员$/, "$1 members"],
  [/^(\d+) 位成员 · (.*)$/, "$1 members · $2"],
  [/^(\d+) 个模型 · (\d+) 个服务商$/, "$1 models · $2 providers"],
  [/^(\d+) 条请求$/, "$1 requests"],
  [/^(\d+) 项变更$/, "$1 changes"],
  [/^(\d+) 个密钥$/, "$1 keys"],
  [/^(\d+) 个模型$/, "$1 models"],
  [/^(\d+) 位成员$/, "$1 members"],
  [/^(\d+) 分钟$/, "$1 min"],
  [/^(\d+) 小时$/, "$1 h"],
  [/^(\d+) 天$/, "$1 d"],
  [/^(\d+) 秒$/, "$1 s"],
  [/^(\d+)年(\d+)月(\d+)日$/, "$1-$2-$3"],
  [/^(\d+)月(\d+)日$/, "$1/$2"],
  [/^([\d.]+) 亿$/, "$1 亿"],
  [/^([\d.]+) 万$/, "$1 万"],
];

const ATTRS = ["placeholder", "title", "aria-label", "data-tip", "alt"];
const HAN = /[\u4e00-\u9fff]/;
let active = false;
let started = false;
let observer: MutationObserver | null = null;

type Rec = { source: string; output: string };
const textRec = new WeakMap<Text, Rec>();
const attrRec = new WeakMap<Element, Map<string, Rec>>();

function translateCore(core: string): string {
  if (!HAN.test(core)) return core;
  const exact = en[core];
  if (exact !== undefined) return exact;
  for (const [re, repl] of patterns) {
    if (re.test(core)) return core.replace(re, repl);
  }
  return core;
}

function translatePreserve(raw: string): string {
  if (!active || !HAN.test(raw)) return raw;
  const lead = raw.match(/^\s*/)?.[0] ?? "";
  const trail = raw.match(/\s*$/)?.[0] ?? "";
  const core = raw
    .slice(lead.length, raw.length - trail.length)
    .replace(/\s+/g, " ");
  if (!core) return raw;
  let out = translateCore(core);
  if (HAN.test(out)) {
    // Mixed strings (dynamic values + labels): try known phrases as substrings.
    for (const key of FALLBACK_KEYS) {
      if (out.includes(key)) out = out.split(key).join(en[key]);
    }
  }
  return lead + out + trail;
}

const FALLBACK_KEYS = Object.keys(en)
  .filter((k) => k.length >= 2 && !/[{}<>]/.test(k))
  .sort((a, b) => b.length - a.length);

function applyText(node: Text) {
  if (!active) return;
  const cur = node.nodeValue ?? "";
  let rec = textRec.get(node);
  let source: string;
  if (!rec) source = cur;
  else if (cur === rec.output) source = rec.source;
  else source = cur;
  const output = translatePreserve(source);
  if (output !== cur) node.nodeValue = output;
  textRec.set(node, { source, output });
}

function applyAttr(el: Element, name: string) {
  if (!active) return;
  const cur = el.getAttribute(name);
  if (cur == null) return;
  let map = attrRec.get(el);
  if (!map) {
    map = new Map();
    attrRec.set(el, map);
  }
  let rec = map.get(name);
  let source: string;
  if (!rec) source = cur;
  else if (cur === rec.output) source = rec.source;
  else source = cur;
  const output = translatePreserve(source);
  if (output !== cur) el.setAttribute(name, output);
  map.set(name, { source, output });
}

function walk(node: Node) {
  if (!active) return;
  if (node.nodeType === Node.TEXT_NODE) {
    applyText(node as Text);
    return;
  }
  if (node.nodeType !== Node.ELEMENT_NODE) return;
  const el = node as Element;
  const tag = el.tagName;
  if (tag === "SCRIPT" || tag === "STYLE") return;
  for (const attr of ATTRS) {
    if (el.hasAttribute(attr)) applyAttr(el, attr);
  }
  for (const child of Array.from(el.childNodes)) walk(child);
}

function processMutations(records: MutationRecord[]) {
  if (!active) return;
  for (const rec of records) {
    if (rec.type === "childList") {
      for (const node of Array.from(rec.addedNodes)) walk(node);
    } else if (rec.type === "characterData") {
      const t = rec.target as Text;
      const cur = t.nodeValue ?? "";
      const saved = textRec.get(t);
      if (saved && cur === saved.output) continue;
      applyText(t);
    } else if (rec.type === "attributes") {
      applyAttr(rec.target as Element, rec.attributeName || "");
    }
  }
}

export function installI18n() {
  if (started) return;
  started = true;
  document.documentElement.lang = isEnglish() ? "en" : "zh-CN";
  active = isEnglish();
  if (!active) return;
  walk(document.documentElement);
  observer = new MutationObserver(processMutations);
  observer.observe(document.documentElement, {
    childList: true,
    subtree: true,
    characterData: true,
    attributes: true,
    attributeFilter: ATTRS,
  });
}
