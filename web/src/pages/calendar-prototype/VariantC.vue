<script setup lang="ts">
// PROTOTYPE, выбросить. Вариант C: мастер по шагам; шаг 1 — все 14 дней одной лентой-повесткой.
import { computed, ref } from "vue";

import type { MeetingType } from "@/api/generated";
import { Button } from "@/components/ui/button";
import { formatDuration } from "@/lib/duration";

import BookingConfirmation from "./BookingConfirmation.vue";
import BookingForm from "./BookingForm.vue";
import {
  dayLabel,
  hhmm,
  useFakeCalendar,
  type FakeDay,
  type FakeSlot,
  type GuestInput,
} from "./fakeCalendar";

const props = defineProps<{ meetingType: MeetingType; ownerName: string }>();
const { days, booked, book, reset } = useFakeCalendar(props.meetingType.durationMinutes);

const picked = ref<{ day: FakeDay; slot: FakeSlot } | null>(null);
const conflict = ref(false);
const step = computed(() => (booked.value ? 3 : picked.value ? 2 : 1));

function onSubmit(guest: GuestInput, simulate: boolean) {
  if (!picked.value) return;
  if (book(picked.value.day, picked.value.slot, guest, simulate) === "slot_taken") {
    conflict.value = true;
    picked.value = null;
  }
}
</script>

<template>
  <div class="flex flex-col gap-6">
    <ol class="flex gap-2 text-sm">
      <li
        v-for="(label, i) in ['Время', 'Ваши данные', 'Готово']"
        :key="label"
        class="flex-1 border-t-4 pt-1"
        :class="i + 1 <= step ? 'border-primary font-medium' : 'text-muted-foreground border-muted'"
      >
        {{ i + 1 }}. {{ label }}
      </li>
    </ol>

    <BookingConfirmation
      v-if="booked"
      :booked="booked"
      :meeting-type="meetingType"
      :owner-name="ownerName"
      @again="
        reset();
        picked = null;
      "
    />

    <section v-else-if="picked" class="flex flex-col gap-4">
      <div class="bg-muted rounded-lg p-4 text-sm">
        <p class="font-medium">{{ meetingType.name }}</p>
        <p class="first-letter:uppercase">
          {{ dayLabel(picked.day) }}, {{ hhmm(picked.slot.startMinutes) }}–{{
            hhmm(picked.slot.endMinutes)
          }}
          по Москве (UTC+3)
        </p>
        <Button variant="link" class="h-auto p-0" @click="picked = null">Изменить время</Button>
      </div>
      <BookingForm @submit="onSubmit" @cancel="picked = null" />
    </section>

    <section v-else class="flex flex-col gap-4">
      <div>
        <h1 class="text-2xl font-semibold">{{ meetingType.name }}</h1>
        <p class="text-muted-foreground text-sm">
          {{ formatDuration(meetingType.durationMinutes) }} · ближайшие 14 дней · по Москве (UTC+3)
        </p>
      </div>
      <div
        v-if="conflict"
        role="alert"
        class="rounded-md border border-red-300 bg-red-50 p-3 text-sm text-red-800"
      >
        Это время только что заняли. Выберите другое.
      </div>
      <div v-for="d in days" :key="d.date" class="border-b pb-3">
        <h2 class="mb-2 text-sm font-medium first-letter:uppercase">
          {{ dayLabel(d) }}
          <span v-if="d.slots.length === 0" class="text-muted-foreground font-normal">
            — выходной
          </span>
        </h2>
        <div v-if="d.slots.length" class="flex flex-wrap gap-2">
          <button
            v-for="s in d.slots"
            :key="s.key"
            :disabled="!s.available"
            class="rounded-full border px-3 py-1 text-sm hover:bg-primary hover:text-primary-foreground disabled:cursor-not-allowed disabled:border-dashed disabled:text-gray-400 disabled:hover:bg-transparent"
            :title="s.available ? '' : 'Занято'"
            @click="
              picked = { day: d, slot: s };
              conflict = false;
            "
          >
            {{ hhmm(s.startMinutes) }}
          </button>
        </div>
      </div>
    </section>
  </div>
</template>
