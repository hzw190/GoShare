<script setup lang="ts" generic="T extends string | number">
import {
  ref,
  computed,
  nextTick,
  onMounted,
  onBeforeUnmount,
  useId,
} from "vue";
import { ChevronDown, Check } from "@lucide/vue";
const props = defineProps<{
  modelValue: T;
  options: { value: T; label: string; group?: string }[];
  label: string;
  fixed?: string;
  compact?: boolean;
  disabled?: boolean;
  hideChevron?: boolean;
}>();
const emit = defineEmits<{ "update:modelValue": [value: T] }>();
const trigger = ref<HTMLButtonElement>(),
  list = ref<HTMLElement>(),
  open = ref(false),
  active = ref(0),
  pos = ref({});
const id = useId(),
  selected = computed(() =>
    props.options.findIndex((o) => o.value === props.modelValue),
  );
function place() {
  if (!open.value || !trigger.value || !list.value) return;
  const box = trigger.value.getBoundingClientRect(),
    el = list.value;
  const width = Math.min(
    innerWidth - 16,
    Math.max(box.width, props.compact ? 180 : 145),
  );
  const below = innerHeight - box.bottom - 12,
    above = box.top - 12,
    flip = below < el.scrollHeight && above > below;
  pos.value = {
    width: width + "px",
    minWidth: "0",
    left:
      Math.max(
        8,
        Math.min(
          innerWidth - 8 - width,
          props.compact ? box.right - width : box.left,
        ),
      ) + "px",
    top: flip ? "auto" : box.bottom + 5 + "px",
    bottom: flip ? innerHeight - box.top + 5 + "px" : "auto",
    maxHeight: Math.min(340, Math.max(80, flip ? above : below)) + "px",
  };
}
function dismiss(focus = false) {
  open.value = false;
  if (focus) trigger.value?.focus({ preventScroll: true });
}
function focusAt(i: number) {
  active.value = (i + props.options.length) % props.options.length;
  list.value
    ?.querySelectorAll("button")
    [active.value]?.focus({ preventScroll: true });
  list.value
    ?.querySelectorAll("button")
    [active.value]?.scrollIntoView?.({ block: "nearest" });
}
async function show() {
  if (open.value) return dismiss();
  open.value = true;
  await nextTick();
  place();
  await nextTick();
  focusAt(Math.max(0, selected.value));
}
function outside(e: Event) {
  if (
    open.value &&
    !list.value?.contains(e.target as Node) &&
    !trigger.value?.contains(e.target as Node)
  )
    dismiss();
}
function handle(e: KeyboardEvent) {
  if (e.key === "Tab") {
    dismiss(true);
    return;
  }
  e.stopPropagation();
  if (e.key === "Escape") dismiss(true);
  if (
    e.key === "ArrowUp" ||
    e.key === "ArrowDown" ||
    e.key === "Home" ||
    e.key === "End"
  ) {
    e.preventDefault();
    focusAt(
      e.key === "Home"
        ? 0
        : e.key === "End"
          ? -1
          : active.value + (e.key === "ArrowUp" ? -1 : 1),
    );
  }
}
onMounted(() => {
  document.addEventListener("pointerdown", outside, true);
  window.addEventListener("resize", place);
  window.addEventListener("scroll", place, true);
});
onBeforeUnmount(() => {
  document.removeEventListener("pointerdown", outside, true);
  window.removeEventListener("resize", place);
  window.removeEventListener("scroll", place, true);
});
</script>
<template>
  <button
    class="picker"
    :class="{ compact }"
    ref="trigger"
    type="button"
    :disabled="disabled"
    :aria-label="label + ' · ' + (options[selected]?.label ?? '')"
    aria-haspopup="listbox"
    :aria-controls="open ? id : undefined"
    :aria-expanded="open"
    @click="show"
    @keydown.down.prevent="show"
    @keydown.up.prevent="show"
  >
    <slot /><span class="clip">{{
      fixed || options[selected]?.label || label
    }}</span
    ><ChevronDown v-if="!hideChevron" class="right" />
  </button>
  <Teleport to="body">
    <div
      v-if="open"
      ref="list"
      role="listbox"
      :id="id"
      :aria-label="label"
      class="choices"
      :style="pos"
      @keydown="handle"
    >
      <template v-for="(item, i) in options" :key="item.value">
        <small v-if="item.group && item.group !== options[i - 1]?.group">{{
          item.group
        }}</small>
        <button
          type="button"
          class="plain"
          role="option"
          :aria-selected="i === selected"
          tabindex="-1"
          @focus="active = i"
          @click="
            emit('update:modelValue', item.value);
            dismiss(true);
          "
        >
          <span class="clip">{{ item.label }}</span><Check
            v-if="i === selected"
            class="right"
          />
        </button>
      </template>
    </div>
  </Teleport>
</template>
