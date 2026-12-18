<script setup lang="ts">
// Заглушка Календаря: запрос Типа встречи по Слагу и 404 появятся вместе с Календарём.
import { buttonVariants } from "@/components/ui/button";
</script>

<template>
  <main class="mx-auto flex min-h-screen max-w-xl flex-col gap-6 px-4 py-10">
    <section data-testid="calendar-stub" class="flex flex-col items-start gap-4">
      <h1 class="text-2xl font-semibold tracking-tight">Календарь скоро появится</h1>
      <p class="text-muted-foreground">
        Здесь можно будет выбрать свободное время. Пока вернитесь к списку типов встреч.
      </p>
      <RouterLink to="/" :class="buttonVariants({ variant: 'outline' })">
        ← Ко всем типам встреч
      </RouterLink>
    </section>
  </main>
</template>
