<script setup lang="ts">
// PROTOTYPE, выбросить. Вариант A: лента дней сверху, сетка времени, форма в боковой панели.
import { computed, ref } from "vue";

import type { MeetingType } from "@/api/generated";
import { formatDuration } from "@/lib/duration";

import BookingConfirmation from "./BookingConfirmation.vue";
import BookingForm from "./BookingForm.vue";
import {
  dayLabel,
  hhmm,
  useFakeCalendar,
  weekdayShort,
  type FakeSlot,
  type GuestInput,
} from "./fakeCalendar";

const props = defineProps<{ meetingType: MeetingType; ownerName: string }>();
const { days, booked, book, reset } = useFakeCalendar(props.meetingType.durationMinutes);

const selectedDate = ref(days.value.find((d) => d.slots.some((s) => s.available))?.date);
const selectedDay = computed(() => days.value.find((d) => d.date === selectedDate.value));
const selectedSlot = ref<FakeSlot | null>(null);
const conflict = ref(false);

function onSubmit(guest: GuestInput, simulate: boolean) {
  if (!selectedDay.value || !selectedSlot.value) return;
  const r = book(selectedDay.value, selectedSlot.value, guest, simulate);
  if (r === "slot_taken") {
    conflict.value = true;
    selectedSlot.value = null;
  }
}
</script>

<template>
  <BookingConfirmation
    v-if="booked"
    :booked="booked"
    :meeting-type="meetingType"
    :owner-name="ownerName"
    @again="reset"
  />
  <div v-else class="grid gap-6 md:grid-cols-[1fr_18rem]">
    <section class="flex flex-col gap-4">
      <div>
        <h1 class="text-2xl font-semibold">{{ meetingType.name }}</h1>
        <p class="text-muted-foreground text-sm">
          {{ formatDuration(meetingType.durationMinutes) }} · время по Москве (UTC+3)
        </p>
      </div>

      <div class="flex gap-2 overflow-x-auto pb-2">
        <button
          v-for="d in days"
          :key="d.date"
          :disabled="d.slots.length === 0"
          class="flex w-14 shrink-0 flex-col items-center rounded-lg border px-2 py-2 text-sm disabled:opacity-40"
          :class="d.date === selectedDate ? 'bg-primary text-primary-foreground' : 'hover:bg-muted'"
          @click="
            selectedDate = d.date;
            selectedSlot = null;
          "
        >
          <span class="text-xs">{{ weekdayShort(d) }}</span>
          <span class="text-lg font-medium">{{ d.dayOfMonth }}</span>
          <span class="text-[10px]">{{ d.slots.filter((s) => s.available).length || "—" }}</span>
        </button>
      </div>

      <div v-if="selectedDay">
        <h2 class="mb-2 font-medium first-letter:uppercase">{{ dayLabel(selectedDay) }}</h2>
        <p v-if="selectedDay.slots.length === 0" class="text-muted-foreground text-sm">
          На этот день свободного времени нет
        </p>
        <div class="grid grid-cols-3 gap-2 sm:grid-cols-4">
          <button
            v-for="s in selectedDay.slots"
            :key="s.key"
            :disabled="!s.available"
            class="rounded-md border py-2 text-sm disabled:cursor-not-allowed disabled:text-gray-400 disabled:line-through"
            :class="
              selectedSlot?.key === s.key ? 'bg-primary text-primary-foreground' : 'hover:bg-muted'
            "
            @click="
              selectedSlot = s;
              conflict = false;
            "
          >
            {{ hhmm(s.startMinutes) }}
          </button>
        </div>
      </div>
    </section>

    <aside class="flex flex-col gap-3 rounded-xl border p-4 md:sticky md:top-4 md:self-start">
      <template v-if="selectedSlot && selectedDay">
        <p class="text-sm">
          <span class="font-medium first-letter:uppercase">{{ dayLabel(selectedDay) }}</span><br />
          {{ hhmm(selectedSlot.startMinutes) }}–{{ hhmm(selectedSlot.endMinutes) }} по Москве
        </p>
        <BookingForm @submit="onSubmit" @cancel="selectedSlot = null" />
      </template>
      <template v-else>
        <div
          v-if="conflict"
          role="alert"
          class="rounded-md border border-red-300 bg-red-50 p-3 text-sm text-red-800"
        >
          Это время только что заняли. Выберите другое.
        </div>
        <p class="text-muted-foreground text-sm">Выберите день и время, чтобы записаться</p>
      </template>
    </aside>
  </div>
</template>
