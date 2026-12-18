<script setup lang="ts">
// PROTOTYPE, выбросить: экран подтверждения по резолюции «Запись: что вводит Гость…».
import { buttonVariants } from "@/components/ui/button";
import type { MeetingType } from "@/api/generated";

import { dayLabel, hhmm, type Booked } from "./fakeCalendar";

defineProps<{ booked: Booked; meetingType: MeetingType; ownerName: string }>();
defineEmits<{ again: [] }>();
</script>

<template>
  <section class="flex flex-col gap-4 rounded-xl border p-6" data-testid="booking-confirmation">
    <h2 class="text-xl font-semibold">Вы записаны ✓</h2>
    <dl class="grid grid-cols-[auto_1fr] gap-x-4 gap-y-2 text-sm">
      <dt class="text-muted-foreground">Встреча</dt>
      <dd>{{ meetingType.name }}</dd>
      <dt class="text-muted-foreground">Когда</dt>
      <dd>
        {{ dayLabel(booked.day) }}, {{ hhmm(booked.slot.startMinutes) }}–{{
          hhmm(booked.slot.endMinutes)
        }}
        <span class="text-muted-foreground">по Москве (UTC+3)</span>
      </dd>
      <dt class="text-muted-foreground">С кем</dt>
      <dd>{{ ownerName }}</dd>
      <dt class="text-muted-foreground">Гость</dt>
      <dd>{{ booked.guest.name }}, {{ booked.guest.email }}</dd>
    </dl>
    <div class="flex gap-2">
      <RouterLink to="/" :class="buttonVariants({ variant: 'outline' })">К типам встреч</RouterLink>
      <button class="text-muted-foreground text-xs underline" @click="$emit('again')">
        (прототип: начать заново)
      </button>
    </div>
  </section>
</template>
