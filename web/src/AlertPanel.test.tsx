// @vitest-environment jsdom
import { afterEach, expect, it, vi } from "vitest";
import {
  cleanup,
  fireEvent,
  render,
  screen,
  waitFor,
} from "@testing-library/react";
import AlertPanel, { type AlertView } from "./AlertPanel";
afterEach(() => cleanup());
it("shows active alerts and acknowledges only the selected target", async () => {
  const view: AlertView = {
    rules: {
      disk_high: true,
      service_failed: true,
      container_unhealthy: false,
      desktop: false,
    },
    active: [
      {
        rule: "service_failed",
        target: "user/demo.service",
        state: "firing",
        acknowledged: false,
      },
    ],
  };
  const acknowledge = vi.fn(async () => {});
  render(<AlertPanel view={view} onAcknowledge={acknowledge} />);
  expect(screen.getByText("user/demo.service")).toBeTruthy();
  fireEvent.click(
    screen.getByRole("button", { name: "Acknowledge user/demo.service" }),
  );
  await waitFor(() =>
    expect(acknowledge).toHaveBeenCalledWith(
      "service_failed",
      "user/demo.service",
    ),
  );
});
it("keeps desktop notifications off by default and saves opt-in rules", async () => {
  const view: AlertView = {
    rules: {
      disk_high: false,
      service_failed: false,
      container_unhealthy: false,
      desktop: false,
    },
    active: [],
  };
  const save = vi.fn(async () => {});
  render(<AlertPanel view={view} editable onSave={save} />);
  expect(
    (screen.getByLabelText("Desktop notifications") as HTMLInputElement)
      .checked,
  ).toBe(false);
  fireEvent.click(screen.getByLabelText("Disk usage above 90%"));
  fireEvent.click(screen.getByRole("button", { name: "Save alert rules" }));
  await waitFor(() =>
    expect(save).toHaveBeenCalledWith({
      disk_high: true,
      service_failed: false,
      container_unhealthy: false,
      desktop: false,
    }),
  );
});

it("keeps an unsaved alert rule draft during a background refresh", () => {
  const first: AlertView = {
    rules: {
      disk_high: false,
      service_failed: false,
      container_unhealthy: false,
      desktop: false,
    },
    active: [],
  };
  const { rerender } = render(
    <AlertPanel view={first} editable onSave={vi.fn(async () => {})} />,
  );
  fireEvent.click(screen.getByLabelText("Disk usage above 90%"));
  rerender(
    <AlertPanel
      view={{ ...first, active: [] }}
      editable
      onSave={vi.fn(async () => {})}
    />,
  );
  expect(
    (screen.getByLabelText("Disk usage above 90%") as HTMLInputElement).checked,
  ).toBe(true);
});

it("shows when desktop delivery is cooling down", () => {
  const view: AlertView = {
    rules: {
      disk_high: true,
      service_failed: false,
      container_unhealthy: false,
      desktop: true,
    },
    active: [],
    desktop_status: "cooldown",
  };
  render(<AlertPanel view={view} editable onSave={vi.fn(async () => {})} />);
  expect(screen.getByText(/Desktop delivery: cooldown/)).toBeTruthy();
});
