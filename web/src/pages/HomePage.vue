<script setup lang="ts">
import MeetingTypeCatalog from "@/components/MeetingTypeCatalog.vue";
</script>

<template>
  <main class="mx-auto flex min-h-screen max-w-xl flex-col gap-8 px-4 py-10">
    <header>
      <h1 class="text-3xl font-semibold tracking-tight">Календарь звонков</h1>
    </header>
    <MeetingTypeCatalog />
  </main>
</template>
