<script setup lang="ts">
import { computed } from "vue";
import { getInitials } from "@/lib/utils";
import type { Contact } from "@/stores/contacts";
const props = defineProps<{ owner: Contact["assignee"] }>();
const colors = [
  "#2143ae",
  "#87409e",
  "#9d3c21",
  "#4b479b",
  "#185978",
  "#a03160",
];
const color = computed(
  () => colors[parseInt(props.owner?.id.slice(-4) || "0", 16) % colors.length],
);
</script>

<template>
  <span
    class="assignee"
    :title="owner ? 'Assigned to ' + owner.name : 'Unassigned'"
  >
    <span
      v-if="owner"
      class="face"
      :style="{ background: color }"
      aria-hidden="true"
      >{{ getInitials(owner.name || "Agent") }}</span
    >
    <span v-else class="vacant" aria-hidden="true"></span>
    <span v-if="owner" class="sr-only">Assigned to </span>
    <span class="truncate">{{
      owner ? owner.name || "Agent" : $t("chat.unassigned")
    }}</span>
  </span>
</template>
<style scoped>
.assignee {
  display: inline-flex;
  min-width: 0;
  align-items: center;
  gap: 6px;
  font-size: 12px;
  color: hsl(var(--muted-foreground));
}
.face,
.vacant {
  display: grid;
  place-items: center;
  flex: none;
  width: 20px;
  height: 20px;
  font-size: 10px;
  font-weight: 650;
  color: white;
  border-radius: 50%;
}
.vacant {
  width: 10px;
  height: 10px;
  border: 1px dashed currentColor;
  color: inherit;
}
</style>
