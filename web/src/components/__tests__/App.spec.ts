import { flushPromises, mount } from "@vue/test-utils";
import { describe, expect, it, vi } from "vitest";

import App from "../../App.vue";

vi.mock("@/api/generated", () => ({
  apiGetHealth: vi.fn().mockResolvedValue({ data: { status: "ok" } }),
}));

describe("App", () => {
  it("показывает состояние API", async () => {
    const wrapper = mount(App);
    await flushPromises();

    expect(wrapper.get('[data-testid="status"]').text()).toBe("работает");
  });
});
