<script setup lang="ts">
import { onMounted, ref } from "vue";

import {
  apiCreateMeetingType,
  apiListMeetingTypes,
  type MeetingType,
  type MeetingTypeCreate,
} from "@/api/generated";
import MeetingTypeForm from "@/components/admin/MeetingTypeForm.vue";
import { Button } from "@/components/ui/button";
import {
  Dialog,
  DialogContent,
  DialogDescription,
  DialogHeader,
  DialogTitle,
} from "@/components/ui/dialog";
import { Skeleton } from "@/components/ui/skeleton";
import { type FormErrors, toFormErrors } from "@/lib/api-errors";
import { formatDuration } from "@/lib/duration";

type State =
  | { status: "loading" }
  | { status: "error" }
  | { status: "ready"; meetingTypes: MeetingType[] };

const state = ref<State>({ status: "loading" });

async function load() {
  try {
    const { data, error } = await apiListMeetingTypes();
    state.value =
      error || !data ? { status: "error" } : { status: "ready", meetingTypes: data.meetingTypes };
  } catch {
    state.value = { status: "error" };
  }
}

function retry() {
  state.value = { status: "loading" };
  void load();
}

onMounted(load);

const dialogOpen = ref(false);
const submitting = ref(false);
const formErrors = ref<FormErrors>({ fields: {} });

function openCreate() {
  formErrors.value = { fields: {} };
  dialogOpen.value = true;
}

async function create(values: MeetingTypeCreate) {
  submitting.value = true;
  try {
    const { data, error } = await apiCreateMeetingType({ body: values });
    if (data) {
      dialogOpen.value = false;
      await load();
    } else {
      formErrors.value = toFormErrors(error, { slug_taken: "slug" });
    }
  } catch (error) {
    formErrors.value = toFormErrors(error);
  } finally {
    submitting.value = false;
  }
}
</script>

<template>
  <section
    data-testid="meeting-types-page"
    aria-labelledby="meeting-types-title"
    class="flex flex-col gap-4"
  >
    <div class="flex items-center justify-between gap-4">
      <h2 id="meeting-types-title" class="text-lg font-medium">Типы встреч</h2>
      <Button @click="openCreate">Новый тип</Button>
    </div>

    <div v-if="state.status === 'loading'" class="grid gap-3">
      <Skeleton v-for="n in 3" :key="n" class="h-16 w-full rounded-xl" />
    </div>

    <div
      v-else-if="state.status === 'error'"
      role="alert"
      class="flex flex-col items-start gap-3 rounded-xl border p-4"
    >
      <p>Не удалось загрузить типы встреч. Проверьте соединение и попробуйте ещё раз.</p>
      <Button variant="outline" @click="retry">Повторить</Button>
    </div>

    <p v-else-if="state.meetingTypes.length === 0" class="text-muted-foreground">
      Типов встреч пока нет
    </p>

    <ul v-else class="divide-y rounded-xl border">
      <li
        v-for="meetingType in state.meetingTypes"
        :key="meetingType.id"
        data-testid="admin-meeting-type"
        class="flex flex-col gap-1 p-4"
      >
        <div class="flex items-baseline justify-between gap-4">
          <h3 class="font-medium">{{ meetingType.name }}</h3>
          <span class="text-muted-foreground shrink-0 text-sm">
            {{ formatDuration(meetingType.durationMinutes) }}
          </span>
        </div>
        <RouterLink
          :to="{ name: 'calendar', params: { slug: meetingType.slug } }"
          class="text-primary self-start text-sm underline-offset-4 hover:underline"
        >
          /book/{{ meetingType.slug }}
        </RouterLink>
      </li>
    </ul>

    <Dialog v-model:open="dialogOpen">
      <DialogContent class="sm:max-w-md">
        <DialogHeader>
          <DialogTitle>Новый тип встречи</DialogTitle>
          <DialogDescription>Тип сразу появится в каталоге для Гостей.</DialogDescription>
        </DialogHeader>
        <p v-if="formErrors.message" role="alert" class="text-destructive text-sm">
          {{ formErrors.message }}
        </p>
        <MeetingTypeForm
          :errors="formErrors.fields"
          :submitting="submitting"
          submit-label="Создать"
          @submit="create"
          @cancel="dialogOpen = false"
        />
      </DialogContent>
    </Dialog>
  </section>
</template>
