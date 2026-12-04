// @vitest-environment happy-dom
import { expect, test, vi } from "vitest";
import { flushPromises } from "@vue/test-utils";
import { appUpdate } from "@/api";
import { mountWithApp } from "@/test/mount";
import AppUpdate from "./AppUpdate.vue";

vi.mock("@/api", () => ({ appUpdate: vi.fn() }));

test("saves the opt-in independently and requests a signed feed check", async () => {
  const state = {
    enabled: false,
    current: "2026.12.04-r1",
    remote: "2026.12.04-r2",
    status: "available",
    checked: "1796418031",
    result: "restored",
  };
  vi.mocked(appUpdate).mockImplementation(async (_, enabled) => ({
    ...state,
    enabled: enabled ?? state.enabled,
  }));
  const wrapper = mountWithApp(AppUpdate);
  try {
    await flushPromises();
    expect(wrapper.text()).toContain("Previous version restored");
    expect(wrapper.text()).toContain(state.remote);
    const toggle = wrapper.get(
      'input[aria-label="Automatically update the application"]',
    );
    await toggle.setValue(true);
    await flushPromises();
    expect(appUpdate).toHaveBeenCalledWith("put", true);
    await wrapper.get("button").trigger("click");
    await flushPromises();
    expect(appUpdate).toHaveBeenCalledWith("post", undefined);
  } finally {
    wrapper.unmount();
  }
});
