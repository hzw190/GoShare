import { ref } from "vue";
import { api, basePath } from "./data";

export type ModelInfo = {
  id: string;
  name?: string;
  family?: string;
  owned_by?: string;
  type?: string;
  canonical_id?: string;
  provider?: string;
  created?: number;
  release_date?: string;
  go?: {
    monthly_usage?: Record<string, number | null> | null;
    limited_regions?: boolean;
    featured?: boolean;
    training?: boolean;
    zdr?: boolean;
    requests?: number;
  };
  cost?: {
    text?: {
      input?: { price?: number; cache?: { read?: number } };
      output?: { price?: number };
    };
  };
};

export const catalog = ref<ModelInfo[]>([]);
export const modelName = (id: string) =>
  catalog.value.find((m) => m.id === id)?.name || id;
export const catalogLoading = ref(false);
export const catalogError = ref("");
const CATALOG_TTL = 6 * 3600 * 1000;
let attemptedTeam = -1;
let fetchedAt = 0;
let pending: Promise<void> | null = null;

// Loads the official Go model list through /api/models. Results are cached in
// memory for six hours (matching the backend cache) so switching pages does
// not trigger repeated requests. Pass force=true to refresh immediately.
export async function loadCatalog(team: number, force = false) {
  if (
    !force &&
    attemptedTeam === team &&
    fetchedAt &&
    Date.now() - fetchedAt < CATALOG_TTL
  )
    return;
  if (pending) {
    await pending;
    if (
      !force &&
      attemptedTeam === team &&
      fetchedAt &&
      Date.now() - fetchedAt < CATALOG_TTL
    )
      return;
  }
  const previous = attemptedTeam;
  attemptedTeam = team;
  fetchedAt = Date.now();
  if (previous !== -1 && previous !== team && team !== 0) catalog.value = [];
  catalogLoading.value = true;
  catalogError.value = "";
  pending = (async () => {
    try {
      const res = await api("models", { team });
      catalog.value = Array.isArray(res.models) ? res.models : [];
    } catch (e) {
      catalogError.value = (e as Error).message;
    } finally {
      catalogLoading.value = false;
      pending = null;
    }
  })();
  await pending;
}

// Preview/demo data is a fallback only: it is marked as unfetched so the first
// /api/models call can replace it with the public official catalog.
export function setCatalog(models: ModelInfo[]) {
  catalog.value = models;
  attemptedTeam = -1;
  fetchedAt = 0;
  catalogError.value = "";
}

const aliases: Record<string, string> = {
  aws: "amazon",
  bedrock: "amazon",
  "amazon-bedrock": "amazon",
  nova: "amazon",
  "alibaba-cn": "alibaba",
  "alibaba-coding-plan": "alibaba",
  "alibaba-coding-plan-cn": "alibaba",
  "alibaba-token-plan": "alibaba",
  "alibaba-token-plan-cn": "alibaba",
  "azure-openai": "azure",
  "azure-cognitive-services": "azure",
  "cloudflare-workers-ai": "cloudflare",
  "cloudflare-ai-gateway": "cloudflare",
  huggingface: "hugging-face",
  "kimi-for-coding": "moonshotai",
  moonshot: "moonshotai",
  "moonshotai-cn": "moonshotai",
  llama: "meta",
  "minimax-cn": "minimax",
  "minimax-coding-plan": "minimax",
  "minimax-cn-coding-plan": "minimax",
  "stepfun-ai": "stepfun",
  "stepfun-ai-step-plan": "stepfun",
  "stepfun-step-plan": "stepfun",
  thinkingmachines: "thinking-machines",
  togetherai: "together-ai",
  "google-vertex": "google",
  "google-vertex-anthropic": "google",
  vertex: "google",
  zhipuai: "zai",
  "zhipuai-coding-plan": "zai",
  zhipu: "zai",
  glm: "zai",
};

const providerNames: Record<string, string> = {
  alibaba: "Alibaba",
  anthropic: "Anthropic",
  "arcee-ai": "Arcee AI",
  amazon: "Amazon",
  azure: "Azure",
  baseten: "Baseten",
  cerebras: "Cerebras",
  chutes: "Chutes",
  cloudflare: "Cloudflare",
  cohere: "Cohere",
  custom: "Custom",
  databricks: "Databricks",
  deepinfra: "DeepInfra",
  deepseek: "DeepSeek",
  default: "其他",
  digitalocean: "DigitalOcean",
  "fireworks-ai": "Fireworks AI",
  github: "GitHub",
  google: "Google",
  groq: "Groq",
  "hugging-face": "Hugging Face",
  inclusionai: "inclusionAI",
  litellm: "LiteLLM",
  meituan: "Meituan",
  meta: "Meta",
  minimax: "MiniMax",
  mistral: "Mistral",
  moonshotai: "Moonshot AI",
  nvidia: "NVIDIA",
  "ollama-cloud": "Ollama Cloud",
  openai: "OpenAI",
  opencode: "OpenCode",
  "opencode-go": "OpenCode Go",
  "opencode-zen": "OpenCode Zen",
  openrouter: "OpenRouter",
  orcarouter: "OrcaRouter",
  poolside: "Poolside",
  portkey: "Portkey",
  recursive: "Recursive",
  reflection: "Reflection AI",
  siliconflow: "SiliconFlow",
  stepfun: "StepFun",
  subquadratic: "Subquadratic",
  tencent: "Tencent",
  "thinking-machines": "Thinking Machines",
  "together-ai": "Together AI",
  venice: "Venice",
  vercel: "Vercel",
  vultr: "Vultr",
  xai: "xAI",
  xiaomi: "Xiaomi",
  zai: "Z.ai",
};

// Same model-id prefix rules used by the official console to pick a provider.
const prefixes: [string, string[]][] = [
  ["anthropic", ["claude"]],
  ["openai", ["gpt", "o", "text-embedding", "whisper"]],
  ["google", ["gemini", "gemma", "lyria", "veo"]],
  ["deepseek", ["deepseek"]],
  ["zai", ["glm", "glmv"]],
  ["xai", ["grok"]],
  ["moonshotai", ["kimi"]],
  ["minimax", ["minimax"]],
  ["alibaba", ["qwen", "qwq"]],
  ["meta", ["llama"]],
  [
    "mistral",
    [
      "mistral",
      "codestral",
      "devstral",
      "magistral",
      "ministral",
      "mixtral",
      "pixtral",
      "voxtral",
    ],
  ],
  ["amazon", ["amazon", "nova"]],
  ["nvidia", ["nvidia", "nemotron"]],
  ["tencent", ["tencent", "hunyuan"]],
  ["xiaomi", ["xiaomi", "mimo"]],
  ["stepfun", ["stepfun"]],
  ["meituan", ["meituan", "longcat"]],
  ["cohere", ["cohere", "command"]],
];

function matches(id: string, prefix: string) {
  return (
    id === prefix ||
    (id.startsWith(prefix) && /[-\d]/.test(id.charAt(prefix.length)))
  );
}
function canonical(id: string) {
  const key = (id || "").toLowerCase();
  const resolved = aliases[key] ?? key;
  return Object.hasOwn(providerNames, resolved) ? resolved : "";
}

// Resolves the official provider id for a model. Model id prefixes win over
// generic owned_by values such as "opencode"; metadata hints are used next.
export function providerId(model: string, meta?: ModelInfo): string {
  const raw = (model || "").toLowerCase();
  const slash = raw.indexOf("/");
  const head = slash > 0 ? raw.slice(0, slash) : "";
  const tail = slash > 0 ? raw.slice(slash + 1) : raw;
  const generic = ["opencode", "opencode-go", "opencode-zen"];
  if (head && !generic.includes(head)) {
    const known = canonical(head);
    if (known) return known;
  }
  const norm = tail.replace(/\s+/g, "-");
  for (const [provider, list] of prefixes) {
    for (const prefix of list) if (matches(norm, prefix)) return provider;
  }
  if (norm === "bge-m3" || norm.startsWith("bge-")) return "default";
  const hints = [
    meta?.provider,
    meta?.family,
    meta?.owned_by,
    meta?.id,
    meta?.name,
  ]
    .filter(Boolean)
    .map((v) => String(v).toLowerCase());
  for (const hint of hints) {
    const direct = canonical(hint.split("/")[0]);
    if (direct && direct !== "default") return direct;
    const normHint = hint.replace(/\s+/g, "-");
    for (const [provider, list] of prefixes)
      for (const prefix of list)
        if (matches(normHint, prefix)) return provider;
  }
  const hay = [raw, ...hints].join(" ");
  if (hay.includes("opencode")) return "opencode-go";
  return "default";
}

export function providerName(id: string) {
  const key = canonical(id) || "default";
  return providerNames[key] ?? providerNames.default;
}

export function providerIcon(id: string) {
  const key = canonical(id) || "default";
  const ext = key === "default" || key === "hugging-face" ? "svg" : "webp";
  return basePath + "provider-icons/" + key + "." + ext;
}
