<script setup lang="ts">
const value = defineModel<string>({ required: true })
defineProps<{ disabled?: boolean; superAdmin?: boolean }>()
</script>

<template>
  <label class="block space-y-2">
    <span class="text-sm font-medium">Conversation access</span>
    <select
      v-model="value"
      :disabled="disabled || superAdmin"
      class="block w-full rounded-md border border-input bg-background p-2 text-sm"
    >
      <option value="assigned">Assigned to this user only</option>
      <option value="unassigned">Assigned to this user and unassigned</option>
      <option value="all">All conversations in this workspace</option>
      <option value="role">Role default</option>
    </select>
    <span class="block text-xs text-muted-foreground">
      <template v-if="superAdmin">Super admins have access to all conversations.</template>
      <template v-else-if="value === 'role'"
        >Roles with chat assignment permission see all conversations. Other roles see their own.</template
      >
      <template v-else-if="value === 'assigned'"
        >Includes active handoffs to this user. Other agents’ chats and the open queue stay hidden.</template
      >
      <template v-else-if="value === 'unassigned'"
        >Includes the open queue until another agent takes a conversation.</template
      >
      <template v-else>Includes other agents’ conversations, notes and attachments.</template>
    </span>
  </label>
</template>
