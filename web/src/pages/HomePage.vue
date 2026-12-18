<script setup lang="ts">
import MeetingTypeCatalog from "@/components/MeetingTypeCatalog.vue";
import OwnerHeader from "@/components/OwnerHeader.vue";
</script>

<template>
  <main class="mx-auto flex min-h-screen max-w-xl flex-col gap-8 px-4 py-10">
    <OwnerHeader />
    <MeetingTypeCatalog />
  </main>
</template>
