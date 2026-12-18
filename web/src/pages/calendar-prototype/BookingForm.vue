<script setup lang="ts">
// PROTOTYPE, выбросить: форма Записи с проверкой полей по резолюции «Запись: что вводит Гость…».
import { reactive, ref } from "vue";

import { Button } from "@/components/ui/button";

import type { GuestInput } from "./fakeCalendar";

defineProps<{ conflict?: boolean }>();
const emit = defineEmits<{ submit: [guest: GuestInput, simulateConflict: boolean]; cancel: [] }>();

const form = reactive<GuestInput>({ name: "", email: "", comment: "" });
const errors = ref<Partial<Record<keyof GuestInput, string>>>({});
const simulateConflict = ref(false);

function submit() {
  const e: typeof errors.value = {};
  const name = form.name.trim();
  if (name.length < 1 || name.length > 100) e.name = "Укажите имя (до 100 символов)";
  if (!/^[^@\s]+@[^@\s]+\.[^@\s]+$/.test(form.email.trim()) || form.email.length > 254)
    e.email = "Укажите корректный email";
  if (form.comment.length > 500) e.comment = "Не больше 500 символов";
  errors.value = e;
  if (Object.keys(e).length === 0) emit("submit", { ...form, name }, simulateConflict.value);
}

const input =
  "border-input w-full rounded-md border bg-transparent px-3 py-2 text-sm outline-none focus-visible:ring-3 focus-visible:ring-ring/50";
</script>

<template>
  <form class="flex flex-col gap-3" novalidate @submit.prevent="submit">
    <div
      v-if="conflict"
      role="alert"
      class="rounded-md border border-red-300 bg-red-50 p-3 text-sm text-red-800"
    >
      Это время только что заняли. Календарь обновлён — выберите другое время.
    </div>
    <label class="flex flex-col gap-1 text-sm">
      Имя
      <input v-model="form.name" :class="input" autocomplete="name" />
      <span v-if="errors.name" class="text-xs text-red-600">{{ errors.name }}</span>
    </label>
    <label class="flex flex-col gap-1 text-sm">
      Email
      <input v-model="form.email" :class="input" type="email" autocomplete="email" />
      <span v-if="errors.email" class="text-xs text-red-600">{{ errors.email }}</span>
    </label>
    <label class="flex flex-col gap-1 text-sm">
      Комментарий <span class="text-muted-foreground text-xs">необязательно</span>
      <textarea v-model="form.comment" :class="input" rows="3" />
      <span v-if="errors.comment" class="text-xs text-red-600">{{ errors.comment }}</span>
    </label>
    <label
      class="flex items-center gap-2 rounded border border-dashed border-amber-400 p-2 text-xs text-amber-700"
    >
      <input v-model="simulateConflict" type="checkbox" />
      Прототип: сервер ответит 409 slot_taken
    </label>
    <div class="flex gap-2">
      <Button type="submit">Записаться</Button>
      <Button type="button" variant="ghost" @click="emit('cancel')">Отмена</Button>
    </div>
  </form>
</template>
