<script setup lang="ts">
import { computed, onMounted, ref, watch } from "vue";
import { ChevronRight, Info, Plus, Search, X } from "@lucide/vue";
import Picker from "./Picker.vue";
import ModelIcon from "./ModelIcon.vue";
import { type Dashboard, api } from "./data";
import {
  catalog,
  catalogError,
  catalogLoading,
  loadCatalog,
  providerId,
  providerName,
  type ModelInfo,
} from "./models";

const props = defineProps<{
  data: Dashboard;
  preview: boolean;
  busy: boolean;
}>();
const emit = defineEmits<{
  saved: [];
  notice: [msg: string];
  login: [];
}>();

const team = computed(() => props.data.team!),
  me = computed(() => props.data.user),
  mine = computed(() => me.value.id === team.value.owner),
  members = computed(() => props.data.members ?? []),
  rules = computed(() => props.data.rules ?? []),
  defaultRule = computed(() => rules.value.find((r) => r.uid === 0)),
  memberRules = computed(() => rules.value.filter((r) => r.uid > 0));
function memberName(uid: number) {
  return members.value.find((m) => m.id === uid)?.name ?? "未知成员";
}
function modelLabel(id: string) {
  const info = knownModels.value.find((m) => m.id === id);
  return info?.name && info.name !== id ? info.name : id;
}
function normalizeModelId(value: string) {
  const v = value.trim();
  if (!v || !catalog.value.length) return v || null;
  const lower = v.toLowerCase(),
    slug = lower.replace(/\s+/g, "-");
  const hit = catalog.value.find(
    (m) =>
      m.id === v ||
      m.id.toLowerCase() === lower ||
      m.id.toLowerCase() === slug ||
      (m.name || "").toLowerCase() === lower,
  );
  return hit ? hit.id : null;
}
function normalizedModels(list: string[]) {
  if (!catalog.value.length) return list;
  const out: string[] = [];
  for (const m of list) {
    const id = normalizeModelId(m);
    if (id && !out.includes(id)) out.push(id);
  }
  return out;
}
function ruleModels(r: { models: string[] }) {
  return normalizedModels(r.models);
}
const knownModels = computed(() => {
  const map = new Map<string, ModelInfo>();
  const add = (id: string, info?: Partial<ModelInfo>) => {
    if (!id) return;
    const existing = map.get(id);
    map.set(id, {
      ...existing,
      ...info,
      id,
      name: info?.name || existing?.name || id,
    });
  };
  if (catalog.value.length) {
    // The fetched official catalog is the source of truth; stale rule entries
    // are ignored and normalized against it instead of being listed twice.
    for (const m of catalog.value) add(m.id, m);
  } else {
    for (const m of props.data.availableModels ?? []) add(m);
    for (const m of props.data.models ?? []) add(m.model);
    for (const r of rules.value) for (const m of r.models) add(m);
  }
  return [...map.values()].sort((a, b) => {
    const pa = providerName(providerId(a.id, a)),
      pb = providerName(providerId(b.id, b));
    return pa.localeCompare(pb) || a.id.localeCompare(b.id);
  });
});
const targetOptions = computed(() => [
  { value: 0, label: "所有人（团队默认）" },
  ...members.value.map((m) => ({
    value: m.id,
    label: m.name + (m.id === team.value.owner ? " · 车主" : ""),
  })),
]);

const editor = ref(false),
  target = ref(0),
  all = ref(false),
  selected = ref<string[]>([]),
  search = ref(""),
  msg = ref(""),
  saving = ref(false),
  confirmDelete = ref(false),
  adding = ref(false),
  lockTarget = ref(false),
  deleteTarget = ref<number | null>(null),
  deleting = ref(false),
  deleteMsg = ref("");
const editRule = computed(() => rules.value.find((r) => r.uid === target.value));
const deleteName = computed(() =>
  deleteTarget.value != null ? memberName(deleteTarget.value) : "",
);
const editorTitle = computed(() =>
  adding.value && !editRule.value ? "添加规则" : "编辑规则",
);
const filteredModels = computed(() => {
  const q = search.value.trim().toLowerCase();
  return knownModels.value.filter((m) => {
    if (!q) return true;
    const provider = providerName(providerId(m.id, m));
    return [m.id, m.name, m.family, provider].some(
      (v) => v && v.toLowerCase().includes(q),
    );
  });
});
const groupedModels = computed(() => {
  const groups = new Map<string, ModelInfo[]>();
  for (const model of filteredModels.value) {
    const provider = providerName(providerId(model.id, model));
    const list = groups.get(provider) ?? [];
    list.push(model);
    groups.set(provider, list);
  }
  return [...groups.entries()]
    .sort(([a], [b]) => a.localeCompare(b))
    .map(([provider, models]) => ({ provider, models }));
});
onMounted(() => {
  loadCatalog(props.preview ? 0 : team.value.id);
});
function loadTarget(uid: number) {
  const rule = rules.value.find((r) => r.uid === uid);
  if (rule) {
    all.value = false;
    selected.value = normalizedModels(rule.models);
  } else if (adding.value) {
    all.value = false;
    selected.value = [];
  } else {
    all.value = uid === 0;
    selected.value = [];
  }
  msg.value = "";
  confirmDelete.value = false;
}
function openEditor(uid: number | null = null, lock = false) {
  adding.value = uid === null;
  lockTarget.value = lock;
  editor.value = true;
  target.value = uid === null ? 0 : uid;
  loadTarget(target.value);
  search.value = "";
  msg.value = "";
  confirmDelete.value = false;
}
watch(target, (uid) => {
  if (editor.value) loadTarget(uid);
});
function askDelete(uid: number) {
  deleteTarget.value = uid;
  deleteMsg.value = "";
}
function closeDelete() {
  if (!deleting.value) deleteTarget.value = null;
}
async function confirmDeleteRule() {
  if (deleteTarget.value == null) return;
  if (props.preview) {
    deleteTarget.value = null;
    emit("login");
    return;
  }
  deleting.value = true;
  deleteMsg.value = "";
  try {
    await api("rule", {
      team: team.value.id,
      id: deleteTarget.value,
      models: [],
    });
    deleteTarget.value = null;
    emit("saved");
    emit("notice", "已删除规则，恢复使用团队默认");
  } catch (e) {
    deleteMsg.value = (e as Error).message;
  } finally {
    deleting.value = false;
  }
}
function chooseAll(value: boolean) {
  all.value = value;
  msg.value = "";
}
function toggleModel(model: string) {
  selected.value = selected.value.includes(model)
    ? selected.value.filter((m) => m !== model)
    : [...selected.value, model];
  msg.value = "";
}
function closeEditor() {
  if (!saving.value) editor.value = false;
}
async function save() {
  if (!all.value && selected.value.length === 0) {
    msg.value = "请至少选择一个模型，或选择允许全部模型。";
    return;
  }
  if (props.preview) {
    editor.value = false;
    emit("login");
    return;
  }
  if (all.value && !editRule.value) {
    editor.value = false;
    emit("notice", "当前已允许全部模型");
    return;
  }
  saving.value = true;
  msg.value = "";
  try {
    await api("rule", {
      team: team.value.id,
      id: target.value,
      models: all.value ? [] : selected.value,
    });
    editor.value = false;
    emit("saved");
    emit("notice", all.value ? "已恢复全部模型" : "已保存模型规则");
  } catch (e) {
    msg.value = (e as Error).message;
  } finally {
    saving.value = false;
  }
}
async function removeRule() {
  if (props.preview) {
    editor.value = false;
    emit("login");
    return;
  }
  saving.value = true;
  msg.value = "";
  try {
    await api("rule", {
      team: team.value.id,
      id: target.value,
      models: [],
    });
    editor.value = false;
    emit("saved");
    emit("notice", "已删除规则，恢复使用团队默认");
  } catch (e) {
    msg.value = (e as Error).message;
  } finally {
    saving.value = false;
  }
}
</script>

<template>
  <div class="content crew-page rules-page">
    <div class="log-heading crew-heading">
      <div>
        <h1>规则</h1>
        <p>查看规则的适用对象和具体内容。</p>
      </div>
      <div class="tools" v-if="mine">
        <button class="dark" :disabled="busy" @click="openEditor()">
          <Plus />添加规则
        </button>
      </div>
    </div>

    <div class="rules-layout">
      <section class="member-card rules-main">
        <div v-if="!memberRules.length" class="rules-empty">
          <Info />
          <b>还没有规则</b>
          <span>所有人都使用团队默认设置。</span>
        </div>
        <div v-else class="rules-list">
          <div v-for="r in memberRules" :key="r.uid" class="rule-row">
            <div class="rule-row-head">
              <div class="member-identity">
                <i class="avatar">{{ memberName(r.uid).slice(0, 1) }}</i>
                <div class="clip">
                  <b>{{ memberName(r.uid) }}</b>
                  <small>个人规则 · {{ ruleModels(r).length }} 个模型</small>
                </div>
              </div>
              <div class="row rule-row-actions" v-if="mine">
                <button
                  type="button"
                  class="row-action"
                  @click="openEditor(r.uid, true)"
                >
                  编辑
                </button>
                <button
                  type="button"
                  class="row-action red"
                  @click="askDelete(r.uid)"
                >
                  删除
                </button>
              </div>
            </div>
            <div class="rule-chips">
              <span
                v-for="m in ruleModels(r)"
                :key="m"
                class="rule-chip"
                :title="m"
                >{{ modelLabel(m) }}</span
              >
              <span v-if="!ruleModels(r).length" class="rule-chip">无可用模型</span>
            </div>
          </div>
        </div>
      </section>

      <div class="rules-side">
        <section class="rules-side-section">
          <h2>团队默认</h2>
          <p>所有人默认可以使用的模型，个人规则可覆盖。</p>
          <hr class="rules-side-divider" />
          <span class="default-badge">{{
            defaultRule ? "已设置" : "全部模型"
          }}</span>
          <p class="default-text" v-if="defaultRule">
            所有人仅可使用以下 {{ ruleModels(defaultRule).length }} 个模型：
          </p>
          <p class="default-text" v-else>所有人都可以使用全部模型。</p>
          <div class="rule-chips" v-if="defaultRule">
            <span
              v-for="m in ruleModels(defaultRule)"
              :key="m"
              class="rule-chip"
              :title="m"
              >{{ modelLabel(m) }}</span
            >
          </div>
        </section>

        <section class="rules-side-section">
          <h3>另有规则的对象</h3>
          <div class="rules-counts">
            <div>
              <small>成员</small><b>{{ memberRules.length }}</b>
            </div>
            <div>
              <small>全部成员</small><b>{{ members.length }}</b>
            </div>
            <div>
              <small>规则数</small><b>{{ rules.length }}</b>
            </div>
            <div>
              <small>默认模型</small
              ><b>{{ defaultRule ? defaultRule.models.length : "全部" }}</b>
            </div>
          </div>
        </section>
      </div>
    </div>

    <Teleport to="body">
      <div v-if="editor" class="overlay" @click.self="closeEditor">
        <section
          role="dialog"
          aria-modal="true"
          class="modal rule-modal"
          @keydown.esc.stop="closeEditor"
        >
          <button
            class="plain square dismiss"
            aria-label="关闭"
            :disabled="saving"
            @click="closeEditor"
          >
            <X />
          </button>
          <div class="rule-crumbs">
            <span>规则</span><ChevronRight /><span>{{ editorTitle }}</span
            ><ChevronRight /><span>模型</span>
          </div>
          <h2>{{ editorTitle }}</h2>
          <p class="rule-modal-desc">
            规则只控制成员可以使用的模型；个人规则优先于团队默认。
          </p>
          <label class="rule-field">
            访问权限
            <Picker
              v-model="target"
              :options="targetOptions"
              label="访问权限"
              :disabled="lockTarget || saving"
            />
          </label>
          <div class="rule-field">
            <span class="rule-label">模型</span>
            <div class="usage-seg rule-mode" role="group" aria-label="模型范围">
              <button
                type="button"
                :class="{ active: all }"
                :aria-pressed="all"
                @click="chooseAll(true)"
              >
                允许全部模型
              </button>
              <button
                type="button"
                :class="{ active: !all }"
                :aria-pressed="!all"
                @click="chooseAll(false)"
              >
                仅允许所选模型
              </button>
            </div>
          </div>
          <div v-if="!all" class="rule-model-picker">
            <p v-if="catalogLoading" class="rule-catalog-hint">
              正在获取官方模型列表…
            </p>
            <p v-else-if="catalogError" class="rule-catalog-hint red">
              无法获取官方模型列表：{{ catalogError }}
            </p>
            <div class="searchbox rule-search">
              <Search />
              <input
                type="search"
                v-model="search"
                placeholder="搜索模型或厂商"
                aria-label="搜索模型"
              />
            </div>
            <div class="rule-model-list">
              <template v-for="g in groupedModels" :key="g.provider">
                <small class="rule-provider">{{ g.provider }}</small>
                <label
                  v-for="model in g.models"
                  :key="model.id"
                  class="rule-option"
                >
                  <input
                    type="checkbox"
                    :checked="selected.includes(model.id)"
                    @change="toggleModel(model.id)"
                  />
                  <ModelIcon :model="model.id" />
                  <span class="rule-option-text clip">
                    <span>{{ model.name || model.id }}</span>
                    <small v-if="model.name && model.name !== model.id">{{
                      model.id
                    }}</small>
                  </span>
                </label>
              </template>
              <p v-if="!filteredModels.length" class="rule-empty">
                没有匹配的模型。
              </p>
            </div>
            <p class="rule-selected-count">
              已选择 {{ selected.length }} 个模型
            </p>
          </div>
          <p v-if="msg" role="alert" class="red rule-msg">{{ msg }}</p>
          <div v-if="confirmDelete" class="rule-confirm">
            <span>确认删除这条规则？删除后该对象恢复使用团队默认。</span>
            <button type="button" :disabled="saving" @click="confirmDelete = false">
              取消
            </button>
            <button
              type="button"
              class="dark"
              :disabled="saving"
              @click="removeRule"
            >
              确认删除
            </button>
          </div>
          <div class="rule-modal-actions">
            <button
              v-if="editRule && mine"
              type="button"
              class="text red"
              :disabled="saving"
              @click="confirmDelete = true"
            >
              删除规则
            </button>
            <div class="spacer"></div>
            <button type="button" :disabled="saving" @click="closeEditor">
              取消
            </button>
            <button type="button" class="dark" :disabled="saving" @click="save">
              {{ saving ? "保存中…" : "保存规则" }}
            </button>
          </div>
        </section>
      </div>
    </Teleport>
    <Teleport to="body">
      <div v-if="deleteTarget !== null" class="overlay" @click.self="closeDelete">
        <section
          role="dialog"
          aria-modal="true"
          class="modal rule-delete-modal"
          @keydown.esc.stop="closeDelete"
        >
          <button
            class="plain square dismiss"
            aria-label="关闭"
            :disabled="deleting"
            @click="closeDelete"
          >
            <X />
          </button>
          <h2>删除规则</h2>
          <p>
            确认删除 {{ deleteName }} 的个人规则？删除后该成员恢复使用团队默认。
          </p>
          <p v-if="deleteMsg" role="alert" class="red rule-msg">
            {{ deleteMsg }}
          </p>
          <div class="rule-modal-actions">
            <div class="spacer"></div>
            <button type="button" :disabled="deleting" @click="closeDelete">
              取消
            </button>
            <button
              type="button"
              class="dark"
              :disabled="deleting"
              @click="confirmDeleteRule"
            >
              {{ deleting ? "删除中…" : "确认删除" }}
            </button>
          </div>
        </section>
      </div>
    </Teleport>
  </div>
</template>
