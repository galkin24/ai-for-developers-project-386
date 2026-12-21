<script setup lang="ts">
import { computed } from "vue";

import { dayOfMonth, formatDayLabel, formatMonth, weekdayFromMonday } from "@/lib/moscow";
import { cn } from "@/lib/utils";

export type MeetingsDay = { date: string; count: number };

const props = defineProps<{ days: MeetingsDay[]; selected: string }>();
const emit = defineEmits<{ select: [date: string] }>();

const WEEKDAYS = ["Пн", "Вт", "Ср", "Чт", "Пт", "Сб", "Вс"];

// Пустые ячейки перед первым днём окна, чтобы сетка начиналась с понедельника.
const leading = computed(() => (props.days[0] ? weekdayFromMonday(props.days[0].date) : 0));
const months = computed(() => [...new Set(props.days.map((d) => formatMonth(d.date)))]);

const plural = new Intl.PluralRules("ru-RU");
const MEETINGS: Record<string, string> = { one: "встреча", few: "встречи" };

function label(day: MeetingsDay): string {
  const meetings =
    day.count === 0
      ? "встреч нет"
      : `${day.count} ${MEETINGS[plural.select(day.count)] ?? "встреч"}`;
  return `${formatDayLabel(day.date)}: ${meetings}`;
}
</script>

<template>
  <section aria-labelledby="meetings-months" class="flex flex-col gap-2">
    <h3 id="meetings-months" class="font-medium">{{ months.join(" – ") }}</h3>
    <div class="text-muted-foreground grid grid-cols-7 gap-1 text-center text-xs">
      <span v-for="weekday in WEEKDAYS" :key="weekday">{{ weekday }}</span>
    </div>
    <div class="grid grid-cols-7 gap-1">
      <span v-for="n in leading" :key="`blank-${n}`" />
      <button
        v-for="day in days"
        :key="day.date"
        type="button"
        data-testid="meetings-day"
        :data-date="day.date"
        :aria-label="label(day)"
        :aria-pressed="day.date === selected"
        :class="
          cn(
            'relative flex aspect-square flex-col items-center justify-center rounded-full text-sm',
            day.date === selected ? 'bg-primary text-primary-foreground' : 'hover:bg-muted',
            day.count > 0 ? 'font-medium' : 'text-muted-foreground',
          )
        "
        @click="emit('select', day.date)"
      >
        {{ dayOfMonth(day.date) }}
        <span
          v-if="day.count > 0"
          data-testid="meetings-count"
          aria-hidden="true"
          class="text-[10px] leading-none"
          >{{ day.count }}</span
        >
      </button>
    </div>
  </section>
</template>
