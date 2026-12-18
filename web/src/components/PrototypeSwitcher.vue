<script setup lang="ts">
// PROTOTYPE, выбросить: плавающий переключатель вариантов ?variant=, только в dev-сборке.
import { computed, onBeforeUnmount, onMounted } from "vue";
import { useRoute, useRouter } from "vue-router";

const props = defineProps<{ variants: { key: string; name: string }[] }>();
const route = useRoute();
const router = useRouter();
const isDev = import.meta.env.DEV;

const index = computed(() =>
  Math.max(
    0,
    props.variants.findIndex((v) => v.key === route.query.variant),
  ),
);
const current = computed(() => props.variants[index.value]);

function go(delta: number) {
  const n = props.variants.length;
  const next = props.variants[(index.value + delta + n) % n];
  void router.replace({ query: { ...route.query, variant: next?.key } });
}

function onKey(e: KeyboardEvent) {
  const t = e.target as HTMLElement | null;
  if (t && t.closest("input, textarea, [contenteditable]") !== null) return;
  if (e.key === "ArrowLeft") go(-1);
  if (e.key === "ArrowRight") go(1);
}

onMounted(() => window.addEventListener("keydown", onKey));
onBeforeUnmount(() => window.removeEventListener("keydown", onKey));
</script>

<template>
  <div
    v-if="isDev"
    class="fixed bottom-4 left-1/2 z-50 flex -translate-x-1/2 items-center gap-3 rounded-full bg-black px-4 py-2 text-sm text-white shadow-lg"
  >
    <button aria-label="Предыдущий вариант" @click="go(-1)">←</button>
    <span>{{ current?.key }} ({{ current?.name }})</span>
    <button aria-label="Следующий вариант" @click="go(1)">→</button>
  </div>
</template>
