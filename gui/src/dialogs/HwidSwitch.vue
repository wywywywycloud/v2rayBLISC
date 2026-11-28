<script setup lang="ts">
import { computed, onMounted, ref, useId } from "vue";
import { getSetting } from "@/api";
import { useI18n } from "vue-i18n";
import { openDialog } from "@/composables/useDialog";
import HwidWarning from "./HwidWarning.vue";

const props = defineProps<{ address?: string; disabled?: boolean }>();
const model = defineModel<boolean>({ required: true });
const { t } = useI18n();
const hintId = useId();
const inherited = ref(false);
const ready = ref(props.address === undefined);
onMounted(async () => {
  if (ready.value) return;
  try {
    inherited.value = (await getSetting()).setting.sendHWID === true;
    ready.value = true;
  } catch {
    // Keep the switch unavailable until the effective permission is known.
  }
});
const host = computed(() => {
  if (!props.address) return "";
  try {
    const u = new URL(props.address);
    return u.protocol === "https:" ? u.host : "";
  } catch {
    return "";
  }
});
async function change(event: MouseEvent) {
  if (!(event.target instanceof HTMLInputElement)) return;
  // Defer the native checkbox change until the user's decision is known.
  event.preventDefault();
  const enabled = !model.value;
  const address = props.address;
  if (
    !enabled ||
    ((await openDialog<boolean>(
      HwidWarning,
      { host: host.value },
      { width: 480 },
    ).result) &&
      address === props.address)
  )
    model.value = !!enabled;
}
</script>

<template>
  <div :class="{ 'hwid-inherited': inherited && host }">
    <v-switch
      :disabled="
        disabled || !ready || (address !== undefined && (!host || inherited))
      "
      :model-value="
        address !== undefined ? !!host && (inherited || model) : model
      "
      :label="
        address === undefined
          ? t('subscription.hwidAll')
          : t('subscription.hwidOne')
      "
      :aria-describedby="inherited && host ? hintId : undefined"
      hide-details
      @click="change"
    />
    <p
      v-if="inherited && host"
      :id="hintId"
      class="md3-body-medium text-on-surface-variant mb-4"
    >
      {{ t("subscription.hwidInherited") }}
    </p>
  </div>
</template>

<style scoped>
.hwid-inherited :deep(.v-selection-control--disabled) {
  opacity: 1;
}
.hwid-inherited :deep(.v-selection-control__wrapper) {
  opacity: var(--v-disabled-opacity);
}
</style>
