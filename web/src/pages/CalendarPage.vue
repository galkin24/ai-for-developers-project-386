<script setup lang="ts">
// PROTOTYPE: три варианта Календаря Гостя на /book/:slug, переключаются ?variant=A|B|C.
// Тип встречи и Владелец — настоящие из API; Слоты и Запись — фейковые (fakeCalendar.ts).
import { computed, onMounted, ref } from "vue";
import { useRoute } from "vue-router";

import { apiGetOwner, apiListMeetingTypes, type MeetingType } from "@/api/generated";
import PrototypeSwitcher from "@/components/PrototypeSwitcher.vue";
import VariantA from "@/pages/calendar-prototype/VariantA.vue";
import VariantB from "@/pages/calendar-prototype/VariantB.vue";
import VariantC from "@/pages/calendar-prototype/VariantC.vue";

const route = useRoute();
const variants = [
  { key: "A", name: "Лента дней + панель" },
  { key: "B", name: "Сетка недель + модалка" },
  { key: "C", name: "Мастер + повестка" },
];
const variant = computed(() => (route.query.variant as string | undefined) ?? "A");

const meetingType = ref<MeetingType | null>(null);
const ownerName = ref("");
const notFound = ref(false);

onMounted(async () => {
  const [types, owner] = await Promise.all([apiListMeetingTypes(), apiGetOwner()]);
  ownerName.value = owner.data?.name ?? "";
  meetingType.value = types.data?.meetingTypes.find((t) => t.slug === route.params.slug) ?? null;
  notFound.value = !meetingType.value;
});
</script>

<template>
  <main class="mx-auto flex min-h-screen max-w-3xl flex-col gap-6 px-4 py-10 pb-24">
    <RouterLink to="/" class="text-muted-foreground text-sm">← Все типы встреч</RouterLink>
    <p v-if="notFound">Тип встречи не найден</p>
    <template v-else-if="meetingType">
      <VariantA
        v-if="variant === 'A'"
        :key="'A' + meetingType.id"
        :meeting-type="meetingType"
        :owner-name="ownerName"
      />
      <VariantB
        v-else-if="variant === 'B'"
        :key="'B' + meetingType.id"
        :meeting-type="meetingType"
        :owner-name="ownerName"
      />
      <VariantC
        v-else
        :key="'C' + meetingType.id"
        :meeting-type="meetingType"
        :owner-name="ownerName"
      />
    </template>
    <PrototypeSwitcher :variants="variants" />
  </main>
</template>
