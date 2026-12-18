import { flushPromises, mount } from "@vue/test-utils";
import { describe, expect, it, vi } from "vitest";
import { createMemoryHistory } from "vue-router";

import App from "../../App.vue";
import { createAppRouter } from "../../router";

vi.mock("@/api/generated", () => ({
  apiGetHealth: vi.fn().mockResolvedValue({ data: { status: "ok" } }),
}));

async function mountAt(path: string) {
  const router = createAppRouter(createMemoryHistory());
  await router.push(path);
  const wrapper = mount(App, { global: { plugins: [router] } });
  await flushPromises();
  return { wrapper, router };
}

describe("App", () => {
  it("на главной показывает состояние API", async () => {
    const { wrapper } = await mountAt("/");

    expect(wrapper.get('[data-testid="status"]').text()).toBe("работает");
  });
});
