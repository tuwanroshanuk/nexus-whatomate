<script setup lang="ts">
import { ref, onMounted } from "vue";
import { Trash2, Undo2 } from "lucide-vue-next";
import { toast } from "vue-sonner";
import { Button } from "@/components/ui/button";
import {
  Dialog,
  DialogContent,
  DialogHeader,
  DialogDescription,
  DialogTitle,
  DialogFooter,
} from "@/components/ui/dialog";
import { Input } from "@/components/ui/input";
import { useAuthStore } from "@/stores/auth";
import { organizationsService, type Organization } from "@/services/api";
import { getErrorMessage } from "@/lib/api-utils";

const auth = useAuthStore();
const props = defineProps<{ orgId: string }>();
const current = ref<Organization>();
const deleted = ref<Organization[]>([]);
const open = ref(false);
const typed = ref("");
const error = ref("");
const busy = ref(false);
async function load() {
  try {
    current.value = (await organizationsService.current()).data.data;
    if (auth.user?.is_super_admin)
      deleted.value =
        (await organizationsService.deleted()).data.data.organizations || [];
  } catch (e) {
    toast.error(getErrorMessage(e, "Could not load organizations"));
  }
}
onMounted(load);
async function remove() {
  const target = current.value;
  if (
    busy.value ||
    !target ||
    target.id !== props.orgId ||
    typed.value !== target.name
  )
    return;
  busy.value = true;
  error.value = "";
  try {
    await organizationsService.remove(target.id, typed.value);
    localStorage.removeItem("selected_organization_id");
    // A switched member can still hold a token scoped to the deleted workspace.
    await auth.logout();
    const base = ((window as any).__BASE_PATH__ || "").replace(/\/$/, "");
    window.location.assign(base + "/login");
  } catch (e) {
    error.value = getErrorMessage(e, "Could not delete the organization.");
  } finally {
    busy.value = false;
  }
}
async function restore(org: Organization) {
  if (
    busy.value ||
    !window.confirm("Restore " + org.name + " and its previous memberships?")
  )
    return;
  busy.value = true;
  try {
    await organizationsService.restore(org.id);
    window.location.reload();
  } catch (e) {
    toast.error(getErrorMessage(e, "Could not restore organization"));
  } finally {
    busy.value = false;
  }
}
</script>
<template>
  <section class="border bg-card p-5 space-y-4">
    <div class="flex flex-wrap items-center justify-between gap-4">
      <div class="min-w-48 flex-1">
        <h3>Delete organization</h3>
        <p class="text-sm text-muted-foreground mt-1">
          Move this workspace to trash and stop member access. A super admin can
          restore it later.
        </p>
      </div>
      <Button
        variant="destructive"
        :disabled="!current || current.id !== orgId"
        @click="
          typed = '';
          error = '';
          open = true;
        "
        ><Trash2 class="size-4 mr-2" />Delete organization</Button
      >
    </div>
    <div v-if="deleted.length" class="border-t pt-4">
      <h3>Recently deleted</h3>
      <div
        v-for="org in deleted"
        :key="org.id"
        class="flex items-center justify-between gap-4 pt-3"
      >
        <span class="truncate">{{ org.name }}</span>
        <Button variant="outline" :disabled="busy" @click="restore(org)"
          ><Undo2 class="size-4 mr-2" />Restore</Button
        >
      </div>
    </div>
    <Dialog v-model:open="open">
      <DialogContent v-if="current" class="max-w-md">
        <DialogHeader>
          <DialogTitle>Delete {{ current.name }}?</DialogTitle>
          <DialogDescription
            >Members will lose access. Your session will close. Disconnect
            WhatsApp accounts, revoke API keys and finish scheduled work first.
            Home organizations with users are protected.</DialogDescription
          >
        </DialogHeader>
        <label class="text-sm"
          >Type <strong>{{ current.name }}</strong> to confirm
          <Input v-model="typed" class="mt-2" autocomplete="off" />
        </label>
        <p v-if="error" role="alert" class="text-sm text-destructive">
          {{ error }}
        </p>
        <DialogFooter>
          <Button variant="outline" :disabled="busy" @click="open = false"
            >Cancel</Button
          >
          <Button
            variant="destructive"
            :disabled="busy || typed !== current.name"
            @click="remove"
            >Move to trash</Button
          >
        </DialogFooter>
      </DialogContent>
    </Dialog>
  </section>
</template>
