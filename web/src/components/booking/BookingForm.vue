<script setup lang="ts">
import { ref, useId } from "vue";

import { Button } from "@/components/ui/button";
import { Input } from "@/components/ui/input";
import { Label } from "@/components/ui/label";
import { Textarea } from "@/components/ui/textarea";

/** Данные Гостя из формы Записи; пустой комментарий не передаётся. */
export type GuestValues = { name: string; email: string; comment?: string };

const props = defineProps<{
  /** Тексты ошибок по полям контракта: name, email, comment. */
  errors?: Record<string, string>;
  submitting?: boolean;
}>();

const emit = defineEmits<{
  submit: [values: GuestValues];
  cancel: [];
}>();

const name = ref("");
const email = ref("");
const comment = ref("");

const id = useId();
const ids = { name: `${id}-name`, email: `${id}-email`, comment: `${id}-comment` };

function errorOf(field: keyof typeof ids): string | undefined {
  return props.errors?.[field];
}

function describedBy(field: keyof typeof ids): string | undefined {
  return errorOf(field) ? `${ids[field]}-error` : undefined;
}

function onSubmit() {
  const values: GuestValues = { name: name.value, email: email.value };
  if (comment.value !== "") values.comment = comment.value;
  emit("submit", values);
}
</script>

<template>
  <form class="flex flex-col gap-4" novalidate @submit.prevent="onSubmit">
    <div class="flex flex-col gap-2">
      <Label :for="ids.name">Имя</Label>
      <Input
        :id="ids.name"
        v-model="name"
        autocomplete="name"
        :aria-invalid="errorOf('name') ? true : undefined"
        :aria-describedby="describedBy('name')"
      />
      <p v-if="errorOf('name')" :id="`${ids.name}-error`" class="text-destructive text-sm">
        {{ errorOf("name") }}
      </p>
    </div>

    <div class="flex flex-col gap-2">
      <Label :for="ids.email">Email</Label>
      <Input
        :id="ids.email"
        v-model="email"
        type="email"
        autocomplete="email"
        :aria-invalid="errorOf('email') ? true : undefined"
        :aria-describedby="describedBy('email')"
      />
      <p v-if="errorOf('email')" :id="`${ids.email}-error`" class="text-destructive text-sm">
        {{ errorOf("email") }}
      </p>
    </div>

    <div class="flex flex-col gap-2">
      <Label :for="ids.comment">
        Комментарий <span class="text-muted-foreground font-normal">(необязательно)</span>
      </Label>
      <Textarea
        :id="ids.comment"
        v-model="comment"
        :aria-invalid="errorOf('comment') ? true : undefined"
        :aria-describedby="describedBy('comment')"
      />
      <p v-if="errorOf('comment')" :id="`${ids.comment}-error`" class="text-destructive text-sm">
        {{ errorOf("comment") }}
      </p>
    </div>

    <div class="flex justify-end gap-2">
      <Button type="button" variant="outline" @click="emit('cancel')">Отмена</Button>
      <Button type="submit" :disabled="submitting">Записаться</Button>
    </div>
  </form>
</template>
