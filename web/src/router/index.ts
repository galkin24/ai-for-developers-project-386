import { createRouter, type RouterHistory } from "vue-router";

import CalendarPage from "@/pages/CalendarPage.vue";
import HomePage from "@/pages/HomePage.vue";

export function createAppRouter(history: RouterHistory) {
  return createRouter({
    history,
    routes: [
      { path: "/", name: "home", component: HomePage },
      { path: "/book/:slug", name: "calendar", component: CalendarPage },
    ],
  });
}
