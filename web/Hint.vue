<script setup lang="ts">
import { ref, watchEffect, onMounted, onBeforeUnmount } from "vue";
const props = defineProps<{
  x: number;
  y: number;
  side?: boolean;
  min?: number;
  max?: number;
  minY?: number;
  maxY?: number;
}>();
const card = ref<HTMLElement>(),
  pos = ref({});
function place() {
  if (!card.value) return;
  const w = card.value.offsetWidth,
    h = card.value.offsetHeight;
  const min = props.min ?? 8,
    max = props.max ?? innerWidth;
  let x = props.x - w / 2;
  if (props.side) {
    const right = props.x + 14;
    x = right + w <= max ? right : props.x - 14 - w;
  }
  const left = Math.max(
    8,
    Math.min(
      innerWidth - 8 - w,
      Math.max(min, Math.min(max - w, x)),
    ),
  );
  let top = props.y - h - 8;
  if (props.side) {
    const minY = props.minY ?? 8,
      maxY = props.maxY ?? innerHeight;
    if (top < minY) top = props.y + 8;
    top = Math.max(minY, Math.min(maxY - h, top));
  } else {
    if (top < 8) top = props.y + 38;
    top = Math.max(8, Math.min(innerHeight - h - 8, top));
  }
  pos.value = {
    left: left + "px",
    top: top + "px",
  };
}
watchEffect(place, { flush: "post" });
const emit = defineEmits<{ hide: [] }>();
const hide = () => emit("hide");
onMounted(() => {
  window.addEventListener("scroll", hide, true);
  window.addEventListener("resize", hide);
});
onBeforeUnmount(() => {
  window.removeEventListener("scroll", hide, true);
  window.removeEventListener("resize", hide);
});
</script>
<template>
  <Teleport to="body"
    ><div ref="card" class="hint" :style="pos" role="tooltip"><slot /></div
  ></Teleport>
</template>
