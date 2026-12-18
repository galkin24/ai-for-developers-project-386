<script setup lang="ts">
// PROTOTYPE, выбросить. Вариант B: календарная сетка недель, список интервалов, форма в модальном окне.
import { computed, ref } from "vue";

import type { MeetingType } from "@/api/generated";
import { formatDuration } from "@/lib/duration";

import BookingConfirmation from "./BookingConfirmation.vue";
import BookingForm from "./BookingForm.vue";
import {
  dayLabel,
  hhmm,
  monthNominative,
  useFakeCalendar,
  type FakeSlot,
  type GuestInput,
} from "./fakeCalendar";

const props = defineProps<{ meetingType: MeetingType; ownerName: string }>();
const { days, booked, book, reset } = useFakeCalendar(props.meetingType.durationMinutes);

// Пн-первая неделя: пустые ячейки перед первым днём окна.
const leading = computed(() => ((days.value[0]?.weekday ?? 1) + 6) % 7);
const months = computed(() => [...new Set(days.value.map((d) => d.month))].map(monthNominative));

const selectedDate = ref(days.value.find((d) => d.slots.some((s) => s.available))?.date);
const selectedDay = computed(() => days.value.find((d) => d.date === selectedDate.value));
const modalSlot = ref<FakeSlot | null>(null);
const conflict = ref(false);

function onSubmit(guest: GuestInput, simulate: boolean) {
  if (!selectedDay.value || !modalSlot.value) return;
  if (book(selectedDay.value, modalSlot.value, guest, simulate) === "slot_taken") {
    conflict.value = true;
    modalSlot.value = null;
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
  <div v-else class="flex flex-col gap-6">
    <header class="flex flex-col gap-1 border-b pb-4">
      <h1 class="text-2xl font-semibold">{{ meetingType.name }}</h1>
      <p class="text-muted-foreground text-sm">{{ meetingType.description }}</p>
      <p class="text-sm">⏱ {{ formatDuration(meetingType.durationMinutes) }} · 🌍 Москва (UTC+3)</p>
    </header>

    <div
      v-if="conflict"
      role="alert"
      class="rounded-md border border-red-300 bg-red-50 p-3 text-sm text-red-800"
    >
      Это время только что заняли. Календарь обновлён — выберите другое.
    </div>

    <div class="grid gap-6 sm:grid-cols-2">
      <section>
        <h2 class="mb-2 font-medium">{{ months.join(" – ") }}</h2>
        <div class="text-muted-foreground grid grid-cols-7 gap-1 text-center text-xs">
          <span v-for="w in ['Пн', 'Вт', 'Ср', 'Чт', 'Пт', 'Сб', 'Вс']" :key="w">{{ w }}</span>
        </div>
        <div class="mt-1 grid grid-cols-7 gap-1">
          <span v-for="n in leading" :key="'blank' + n" />
          <button
            v-for="d in days"
            :key="d.date"
            :disabled="!d.slots.some((s) => s.available)"
            class="relative flex aspect-square items-center justify-center rounded-full text-sm disabled:text-gray-300"
            :class="
              d.date === selectedDate
                ? 'bg-primary text-primary-foreground'
                : 'hover:bg-muted font-medium'
            "
            @click="selectedDate = d.date"
          >
            {{ d.dayOfMonth }}
            <span
              v-if="d.slots.some((s) => s.available) && d.date !== selectedDate"
              class="bg-primary absolute bottom-1 size-1 rounded-full"
            />
          </button>
        </div>
      </section>

      <section v-if="selectedDay">
        <h2 class="mb-2 font-medium first-letter:uppercase">{{ dayLabel(selectedDay) }}</h2>
        <ul class="flex max-h-80 flex-col gap-2 overflow-y-auto pr-1">
          <li v-for="s in selectedDay.slots" :key="s.key">
            <button
              :disabled="!s.available"
              class="flex w-full justify-between rounded-md border px-3 py-2 text-sm hover:border-primary disabled:cursor-not-allowed disabled:bg-gray-50 disabled:text-gray-400"
              @click="
                modalSlot = s;
                conflict = false;
              "
            >
              <span>{{ hhmm(s.startMinutes) }}–{{ hhmm(s.endMinutes) }}</span>
              <span v-if="!s.available" class="text-xs">занято</span>
            </button>
          </li>
        </ul>
      </section>
    </div>

    <div
      v-if="modalSlot && selectedDay"
      class="fixed inset-0 z-40 flex items-center justify-center bg-black/40 p-4"
      @click.self="modalSlot = null"
    >
      <div class="bg-background w-full max-w-md rounded-xl p-6 shadow-xl">
        <h2 class="mb-1 text-lg font-semibold">{{ meetingType.name }}</h2>
        <p class="text-muted-foreground mb-4 text-sm first-letter:uppercase">
          {{ dayLabel(selectedDay) }}, {{ hhmm(modalSlot.startMinutes) }}–{{
            hhmm(modalSlot.endMinutes)
          }}
          по Москве
        </p>
        <BookingForm @submit="onSubmit" @cancel="modalSlot = null" />
      </div>
    </div>
  </div>
</template>
