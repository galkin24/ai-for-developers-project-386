<script setup lang="ts">
import { onMounted, ref } from "vue";

import { apiGetHealth } from "@/api/generated";
import { Button } from "@/components/ui/button";
import { Card, CardContent, CardDescription, CardHeader, CardTitle } from "@/components/ui/card";

const status = ref("проверяем…");

async function check() {
  status.value = "проверяем…";
  const { data, error } = await apiGetHealth();
  status.value = error || data?.status !== "ok" ? "недоступен" : "работает";
}

onMounted(check);
</script>

<template>
  <main class="mx-auto flex min-h-screen max-w-xl flex-col justify-center gap-6 p-6">
    <h1 class="text-3xl font-semibold tracking-tight">Календарь звонков</h1>
    <Card>
      <CardHeader>
        <CardTitle>Сервис</CardTitle>
        <CardDescription>Состояние API</CardDescription>
      </CardHeader>
      <CardContent class="flex items-center justify-between gap-4">
        <span data-testid="status">{{ status }}</span>
        <Button variant="outline" @click="check">Проверить</Button>
      </CardContent>
    </Card>
  </main>
</template>
