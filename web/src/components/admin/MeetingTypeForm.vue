<script setup lang="ts">
import { computed, ref, useId } from "vue";

import type { MeetingType, MeetingTypeCreate, MeetingTypeDuration } from "@/api/generated";
import { Button } from "@/components/ui/button";
import { Input } from "@/components/ui/input";
import { Label } from "@/components/ui/label";
import { Textarea } from "@/components/ui/textarea";
import { formatDuration } from "@/lib/duration";
import { suggestSlug } from "@/lib/slug";

/**
 * Форма Типа встречи. Без `meetingType` — создание: Слаг подсказывается по названию,
 * пока Владелец не поправит его сам. С `meetingType` — правка: поля заполнены,
 * Слаг не подсказывается, длительность только для чтения.
 */
const props = defineProps<{
  meetingType?: MeetingType;
  /** Тексты ошибок по полям контракта: slug, name, description, durationMinutes. */
  errors?: Record<string, string>;
  submitting?: boolean;
  submitLabel: string;
}>();

const emit = defineEmits<{
  submit: [values: MeetingTypeCreate];
  cancel: [];
}>();

const DURATIONS: MeetingTypeDuration[] = [15, 30, 45, 60, 90, 120];

const isEdit = computed(() => props.meetingType !== undefined);

const name = ref(props.meetingType?.name ?? "");
const description = ref(props.meetingType?.description ?? "");
const durationMinutes = ref<number>(props.meetingType?.durationMinutes ?? 30);
const manualSlug = ref<string | undefined>(props.meetingType?.slug);

// Пока Владелец не правил Слаг (или стёр его целиком), Слаг следует за названием.
const slug = computed({
  get: () => manualSlug.value ?? suggestSlug(name.value),
  set: (value: string) => {
    manualSlug.value = value === "" && !isEdit.value ? undefined : value;
  },
});

const id = useId();
const ids = {
  name: `${id}-name`,
  slug: `${id}-slug`,
  description: `${id}-description`,
  durationMinutes: `${id}-duration`,
};

function errorOf(field: keyof typeof ids): string | undefined {
  return props.errors?.[field];
}

function describedBy(field: keyof typeof ids): string | undefined {
  return errorOf(field) ? `${ids[field]}-error` : undefined;
}

function onSubmit() {
  emit("submit", {
    slug: slug.value,
    name: name.value,
    description: description.value,
    durationMinutes: durationMinutes.value as MeetingTypeDuration,
  });
}
</script>

<template>
  <form class="flex flex-col gap-4" novalidate @submit.prevent="onSubmit">
    <div class="flex flex-col gap-2">
      <Label :for="ids.name">Название</Label>
      <Input
        :id="ids.name"
        v-model="name"
        autocomplete="off"
        :aria-invalid="errorOf('name') ? true : undefined"
        :aria-describedby="describedBy('name')"
      />
      <p v-if="errorOf('name')" :id="`${ids.name}-error`" class="text-destructive text-sm">
        {{ errorOf("name") }}
      </p>
    </div>

    <div class="flex flex-col gap-2">
      <Label :for="ids.slug">Слаг</Label>
      <Input
        :id="ids.slug"
        v-model="slug"
        autocomplete="off"
        spellcheck="false"
        :aria-invalid="errorOf('slug') ? true : undefined"
        :aria-describedby="describedBy('slug') ?? `${ids.slug}-hint`"
      />
      <p v-if="errorOf('slug')" :id="`${ids.slug}-error`" class="text-destructive text-sm">
        {{ errorOf("slug") }}
      </p>
      <p v-else :id="`${ids.slug}-hint`" class="text-muted-foreground text-sm">
        Ссылка для Гостей: /book/{{ slug || "…" }}
      </p>
    </div>

    <div class="flex flex-col gap-2">
      <Label :for="ids.description">Описание</Label>
      <Textarea
        :id="ids.description"
        v-model="description"
        :aria-invalid="errorOf('description') ? true : undefined"
        :aria-describedby="describedBy('description')"
      />
      <p
        v-if="errorOf('description')"
        :id="`${ids.description}-error`"
        class="text-destructive text-sm"
      >
        {{ errorOf("description") }}
      </p>
    </div>

    <div class="flex flex-col gap-2">
      <Label :for="ids.durationMinutes">Длительность</Label>
      <Input
        v-if="isEdit"
        :id="ids.durationMinutes"
        :model-value="formatDuration(durationMinutes)"
        readonly
        :aria-describedby="`${ids.durationMinutes}-hint`"
      />
      <p v-if="isEdit" :id="`${ids.durationMinutes}-hint`" class="text-muted-foreground text-sm">
        Длительность не меняется, чтобы не задеть существующие Записи
      </p>
      <select
        v-if="!isEdit"
        :id="ids.durationMinutes"
        v-model.number="durationMinutes"
        :aria-invalid="errorOf('durationMinutes') ? true : undefined"
        :aria-describedby="describedBy('durationMinutes')"
        class="border-input focus-visible:border-ring focus-visible:ring-ring/50 aria-invalid:border-destructive dark:bg-input/30 h-8 w-full rounded-lg border bg-transparent px-2 text-base outline-none focus-visible:ring-3 md:text-sm"
      >
        <option v-for="minutes in DURATIONS" :key="minutes" :value="minutes">
          {{ formatDuration(minutes) }}
        </option>
      </select>
      <p
        v-if="errorOf('durationMinutes')"
        :id="`${ids.durationMinutes}-error`"
        class="text-destructive text-sm"
      >
        {{ errorOf("durationMinutes") }}
      </p>
    </div>

    <div class="flex justify-end gap-2">
      <Button type="button" variant="outline" @click="emit('cancel')">Отмена</Button>
      <Button type="submit" :disabled="submitting">{{ submitLabel }}</Button>
    </div>
  </form>
</template>
