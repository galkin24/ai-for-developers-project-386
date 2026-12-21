<script setup lang="ts">
import { computed } from "vue";

import type { CalendarDay } from "@/api/generated";
import { hasFreeSlot } from "@/lib/calendar";
import { dayOfMonth, formatDayLabel, formatMonth, weekdayFromMonday } from "@/lib/moscow";
import { cn } from "@/lib/utils";

const props = defineProps<{ days: CalendarDay[]; selected?: string }>();
const emit = defineEmits<{ select: [date: string] }>();

const WEEKDAYS = ["Пн", "Вт", "Ср", "Чт", "Пт", "Сб", "Вс"];

// Пустые ячейки перед первым днём окна, чтобы сетка начиналась с понедельника.
const leading = computed(() => (props.days[0] ? weekdayFromMonday(props.days[0].date) : 0));
const months = computed(() => [...new Set(props.days.map((d) => formatMonth(d.date)))]);
</script>

<template>
  <section aria-labelledby="calendar-months" class="flex flex-col gap-2">
    <h2 id="calendar-months" data-testid="calendar-months" class="font-medium">
      {{ months.join(" – ") }}
    </h2>
    <div class="text-muted-foreground grid grid-cols-7 gap-1 text-center text-xs">
      <span v-for="weekday in WEEKDAYS" :key="weekday" data-testid="weekday">{{ weekday }}</span>
    </div>
    <div class="grid grid-cols-7 gap-1">
      <span v-for="n in leading" :key="`blank-${n}`" data-testid="calendar-blank" />
      <button
        v-for="day in days"
        :key="day.date"
        type="button"
        data-testid="calendar-day"
        :data-date="day.date"
        :aria-label="formatDayLabel(day.date)"
        :aria-pressed="day.date === selected"
        :disabled="!hasFreeSlot(day)"
        :class="
          cn(
            'relative flex aspect-square items-center justify-center rounded-full text-sm',
            'disabled:text-muted-foreground/50 disabled:cursor-not-allowed',
            day.date === selected
              ? 'bg-primary text-primary-foreground'
              : 'hover:bg-muted font-medium',
          )
        "
        @click="emit('select', day.date)"
      >
        {{ dayOfMonth(day.date) }}
        <span
          v-if="hasFreeSlot(day)"
          data-testid="free-dot"
          aria-hidden="true"
          :class="
            cn(
              'absolute bottom-1 size-1 rounded-full',
              day.date === selected ? 'bg-primary-foreground' : 'bg-primary',
            )
          "
        />
      </button>
    </div>
  </section>
</template>
