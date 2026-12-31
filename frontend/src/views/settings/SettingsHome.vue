<script setup lang="ts">
import { computed, ref } from "vue";
import { useI18n } from "vue-i18n";
import { ChevronRight, Search } from "lucide-vue-next";
import { useAuthStore } from "@/stores/auth";
import { navigationSections } from "@/components/layout/navigation";

const { t } = useI18n();
const auth = useAuthStore();
const search = ref("");
const groups = [
  { title: "Workspace", paths: ["general", "accounts", "chatbot"] },
  { title: "People and access", paths: ["users", "teams", "roles", "sso"] },
  { title: "Customer tools", paths: ["contacts", "tags", "canned-responses"] },
  {
    title: "Integrations and activity",
    paths: ["api-keys", "webhooks", "custom-actions", "audit-logs"],
  },
];
const hints: Record<string, string> = {
  general: "Organization details, alerts, calling and time zone",
  accounts: "Connect and manage WhatsApp numbers",
  chatbot: "Automation, handoffs and service hours",
  users: "Add members and set conversation access",
  teams: "Group agents and route conversations",
  roles: "Define what each role can do",
  sso: "Configure single sign-on",
  contacts: "Manage customer profiles and assignments",
  tags: "Organize contacts with labels",
  "canned-responses": "Save and reuse replies",
  "api-keys": "Manage programmatic access",
  webhooks: "Send events to connected services",
  "custom-actions": "Add shortcuts to conversations",
  "audit-logs": "Review workspace changes",
};
function hint(path: string) {
  return hints[path.split("/").pop() || ""];
}
const pages =
  navigationSections.flatMap((s) => s.items).find((i) => i.path === "/settings")
    ?.children || [];
const visible = computed(() =>
  groups
    .map((group) => ({
      ...group,
      pages: pages.filter(
        (p) =>
          group.paths.includes(p.path.split("/").pop() || "") &&
          (!p.permission || auth.hasPermission(p.permission, "read")) &&
          [
            t(p.name),
            hint(p.path),
            group.title,
            p.path === "/settings/general" &&
            auth.hasPermission("organizations", "delete")
              ? "delete organization restore trash"
              : "",
          ]
            .join(" ")
            .toLocaleLowerCase()
            .includes(search.value.trim().toLocaleLowerCase()),
      ),
    }))
    .filter((g) => g.pages.length),
);
</script>

<template>
  <div class="h-full overflow-auto">
    <div class="settings-home">
      <header class="mb-6 flex flex-wrap items-center justify-between gap-4">
        <div>
          <h1 class="text-5xl">{{ t("nav.settings") }}</h1>
          <p class="mt-2 text-sm text-muted-foreground">
            Manage this workspace, its members and connected services.
          </p>
        </div>
        <label
          class="flex w-full items-center gap-3 rounded-md border bg-card px-3 py-2.5 focus-within:ring-2 focus-within:ring-primary/30 md:max-w-sm"
        >
          <Search class="size-4 text-muted-foreground" />
          <input
            v-model="search"
            type="search"
            aria-label="Find a setting"
            placeholder="Find a setting"
            class="w-full bg-transparent text-sm outline-none"
          />
        </label>
      </header>
      <div class="grid gap-5 lg:grid-cols-2">
        <section
          v-for="group in visible"
          :key="group.title"
          class="rounded-lg border bg-card"
        >
          <h2 class="px-5 py-4 border-b">{{ group.title }}</h2>
          <div class="divide-y">
            <RouterLink
              v-for="page in group.pages"
              :key="page.path"
              :to="page.path"
              class="group flex items-center gap-3 px-5 py-3 text-sm hover:bg-muted focus-visible:ring-2 focus-visible:ring-primary"
            >
              <component :is="page.icon" class="size-5 text-primary" />
              <span class="min-w-0">
                <span
                  class="block font-semibold text-foreground group-hover:text-primary"
                  >{{ t(page.name) }}</span
                >
                <span class="block mt-0.5 text-xs text-muted-foreground">{{
                  hint(page.path)
                }}</span>
              </span>
              <ChevronRight
                class="ml-auto size-4 text-muted-foreground group-hover:text-primary"
              />
            </RouterLink>
          </div>
        </section>
      </div>
      <p v-if="!visible.length" class="py-10 text-muted-foreground">
        No matching settings are available for your role.
      </p>
    </div>
  </div>
</template>

<style scoped>
.settings-home {
  max-width: 1300px;
  padding: clamp(18px, 2.4vw, 36px);
}
</style>
