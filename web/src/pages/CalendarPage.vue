<script setup lang="ts">
import { ref, watch } from "vue";
import { useRoute } from "vue-router";

import {
  apiGetCalendar,
  apiGetMeetingType,
  type Calendar,
  type MeetingType,
} from "@/api/generated";
import BookingCalendar from "@/components/calendar/BookingCalendar.vue";
import { Button, buttonVariants } from "@/components/ui/button";
import { Skeleton } from "@/components/ui/skeleton";
import { formatDuration } from "@/lib/duration";

type State =
  | { status: "loading" }
  | { status: "not-found" }
  | { status: "error" }
  | { status: "ready"; meetingType: MeetingType };

type CalendarState =
  | { status: "loading" }
  | { status: "error" }
  | { status: "ready"; calendar: Calendar };

const route = useRoute();
const state = ref<State>({ status: "loading" });
const calendarState = ref<CalendarState>({ status: "loading" });

const slug = () => String(route.params.slug);

function load() {
  void loadMeetingType();
  void loadCalendar();
}

/** Загружает Календарь заново; уже показанный Календарь остаётся на экране до ответа. */
async function loadCalendar() {
  if (calendarState.value.status !== "ready") calendarState.value = { status: "loading" };
  try {
    const { data } = await apiGetCalendar({ path: { slug: slug() } });
    calendarState.value = data ? { status: "ready", calendar: data } : { status: "error" };
  } catch {
    calendarState.value = { status: "error" };
  }
}

async function loadMeetingType() {
  state.value = { status: "loading" };
  try {
    const { data, error } = await apiGetMeetingType({
      path: { slug: slug() },
    });
    if (data) {
      state.value = { status: "ready", meetingType: data };
    } else if (error?.code === "not_found") {
      state.value = { status: "not-found" };
    } else {
      state.value = { status: "error" };
    }
  } catch {
    state.value = { status: "error" };
  }
}

watch(
  () => route.params.slug,
  () => {
    calendarState.value = { status: "loading" };
    load();
  },
  { immediate: true },
);
</script>

<template>
  <main class="mx-auto flex min-h-screen max-w-3xl flex-col gap-6 px-4 py-10">
    <section
      v-if="state.status === 'not-found'"
      data-testid="meeting-type-not-found"
      class="flex flex-col items-start gap-4"
    >
      <h1 class="text-2xl font-semibold tracking-tight">Тип встречи не найден</h1>
      <p class="text-muted-foreground">
        Возможно, ссылка устарела. Выберите тип встречи в каталоге.
      </p>
      <RouterLink to="/" :class="buttonVariants({ variant: 'outline' })">
        ← Ко всем типам встреч
      </RouterLink>
    </section>

    <template v-else>
      <RouterLink to="/" class="text-muted-foreground hover:text-foreground self-start text-sm">
        ← Ко всем типам встреч
      </RouterLink>

      <div v-if="state.status === 'loading'" class="flex flex-col gap-2" aria-busy="true">
        <Skeleton class="h-8 w-64" />
        <Skeleton class="h-4 w-full" />
        <Skeleton class="h-4 w-40" />
      </div>

      <div
        v-else-if="state.status === 'error'"
        data-testid="meeting-type-error"
        role="alert"
        class="flex flex-col items-start gap-3 rounded-xl border p-4"
      >
        <p>Не удалось загрузить тип встречи. Проверьте соединение и попробуйте ещё раз.</p>
        <Button variant="outline" @click="load">Повторить</Button>
      </div>

      <template v-else>
        <header data-testid="meeting-type-header" class="flex flex-col gap-2">
          <h1 class="text-2xl font-semibold tracking-tight">{{ state.meetingType.name }}</h1>
          <p v-if="state.meetingType.description" class="text-muted-foreground">
            {{ state.meetingType.description }}
          </p>
          <p class="text-muted-foreground flex gap-3 text-sm">
            <span data-testid="duration">{{
              formatDuration(state.meetingType.durationMinutes)
            }}</span>
            <span aria-hidden="true">·</span>
            <span data-testid="time-zone">Москва (UTC+3)</span>
          </p>
        </header>

        <div
          v-if="calendarState.status === 'loading'"
          data-testid="calendar-loading"
          aria-busy="true"
          class="grid gap-6 sm:grid-cols-2"
        >
          <Skeleton class="h-64 w-full rounded-xl" />
          <Skeleton class="h-64 w-full rounded-xl" />
        </div>

        <div
          v-else-if="calendarState.status === 'error'"
          data-testid="calendar-error"
          role="alert"
          class="flex flex-col items-start gap-3 rounded-xl border p-4"
        >
          <p>Не удалось загрузить свободное время. Проверьте соединение и попробуйте ещё раз.</p>
          <Button variant="outline" @click="loadCalendar">Повторить</Button>
        </div>

        <BookingCalendar v-else :calendar="calendarState.calendar" />
      </template>
    </template>
  </main>
</template>
