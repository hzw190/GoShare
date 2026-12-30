<script setup lang="ts">
import { onMounted, onUnmounted } from "vue";
import { X } from "@lucide/vue";
import { money, moneyFine, num } from "./data";
import { modelName } from "./models";
import type { MeterDetailRow } from "./quota";

const props = defineProps<{
  open: boolean;
  title: string;
  rows: MeterDetailRow[];
  total: { allowance: number; tenths: number };
  loading: boolean;
  error: string;
}>();
const emit = defineEmits<{ close: [] }>();

function onKey(e: KeyboardEvent) {
  if (e.key === "Escape" && props.open) emit("close");
}
onMounted(() => window.addEventListener("keydown", onKey));
onUnmounted(() => window.removeEventListener("keydown", onKey));

function costText(n: number) {
  if (n <= 0) return "US$0.00";
  if (n < 5e6) return "<US$0.01";
  return money(n);
}
function shareText(tenths: number) {
  return (tenths / 10).toFixed(1) + "%";
}
</script>

<template>
  <Teleport to="body">
    <div v-if="open" class="meter-overlay" @click.self="emit('close')">
      <section
        class="meter-drawer"
        role="dialog"
        aria-modal="true"
        :aria-label="title"
        tabindex="-1"
      >
        <div class="meter-drawer-scroll">
          <div class="meter-drawer-head">
            <h2>{{ title }}</h2>
            <button
              type="button"
              class="meter-close"
              aria-label="关闭"
              @click="emit('close')"
            >
              <X :size="16" :stroke-width="1.5" />
            </button>
          </div>
          <div class="meter-table-frame">
            <div class="meter-table-scroll">
              <table class="meter-table" :aria-label="title">
                <colgroup>
                  <col class="meter-col-model" />
                  <col class="meter-col-requests" />
                  <col class="meter-col-cost" />
                  <col class="meter-col-allowance" />
                  <col class="meter-col-share" />
                </colgroup>
                <thead>
                  <tr>
                    <th class="col-model">模型</th>
                    <th class="col-num">请求</th>
                    <th class="col-num" title="模型原价（与官方控制台「费用」一致）">模型原价</th>
                    <th class="col-num" title="Go 订阅价口径：官方已用额度 ÷ 6（Go 完整月度额度 $10）">消耗额度</th>
                    <th class="col-num">占该指标的比例</th>
                  </tr>
                </thead>
                <tbody>
                  <tr v-if="loading">
                    <td colspan="5" class="meter-empty">正在载入…</td>
                  </tr>
                  <tr v-else-if="error">
                    <td colspan="5" class="meter-empty red">{{ error }}</td>
                  </tr>
                  <tr v-else-if="!rows.length">
                    <td colspan="5" class="meter-empty">该窗口暂无请求</td>
                  </tr>
                  <template v-else>
                    <tr v-for="row in rows" :key="row.model">
                      <td class="col-model">{{ modelName(row.model) }}</td>
                      <td class="col-num">{{ num(row.requests) }}</td>
                      <td class="col-num">{{ costText(row.cost) }}</td>
                      <td class="col-num">{{ moneyFine(row.allowance) }}</td>
                      <td class="col-num share">{{ shareText(row.tenths) }}</td>
                    </tr>
                  </template>
                  <tr v-if="!loading && !error" class="meter-total">
                    <td colspan="5">
                      <div class="meter-total-inner">
                        <span class="label">总计</span>
                        <span class="vals">
                          <span class="amount">{{ moneyFine(total.allowance) }}</span>
                          <span class="share">{{ shareText(total.tenths) }}</span>
                        </span>
                      </div>
                    </td>
                  </tr>
                </tbody>
              </table>
            </div>
          </div>
          <p class="meter-note">
            每个模型按各自的费率消耗 Go 额度，因此“消耗额度”可能与“模型原价”不同。计量以“消耗额度”为准。
          </p>
        </div>
      </section>
    </div>
  </Teleport>
</template>
