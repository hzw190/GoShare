<script setup lang="ts">
import { computed } from "vue";
import { catalog, providerId, providerIcon, providerName } from "./models";

const props = defineProps<{ model: string }>();
const meta = computed(() => catalog.value.find((m) => m.id === props.model));
const id = computed(() => providerId(props.model, meta.value));
const src = computed(() => providerIcon(id.value));
</script>
<template>
  <i
    class="model-icon"
    :class="'provider-' + id"
    :title="providerName(id)"
    aria-hidden="true"
  >
    <img :src="src" alt="" decoding="async" />
  </i>
</template>
