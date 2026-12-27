// @vitest-environment jsdom
import { afterEach, expect, it, vi } from "vitest";
import {
  cleanup,
  fireEvent,
  render,
  screen,
  waitFor,
} from "@testing-library/react";
import SettingsPanel, {
  type SettingsValues,
  type SettingsView,
} from "./SettingsPanel";

afterEach(() => {
  cleanup();
  vi.restoreAllMocks();
});

const view: SettingsView = {
  active: {
    listen: "127.0.0.1:9876",
    collection_interval: "2s",
    history_retention: "168h0m0s",
  },
  saved: {
    listen: "127.0.0.1:9876",
    collection_interval: "2s",
    history_retention: "168h0m0s",
  },
  restart_required: false,
};

it("shows application name, dashboard version and execution model", () => {
  render(<SettingsPanel view={view} onSave={vi.fn()} />);
  expect(screen.getByRole("heading", { name: "About LocalOps" })).toBeTruthy();
  expect(screen.getByText("0.1.0")).toBeTruthy();
  expect(screen.getByText("Local web dashboard")).toBeTruthy();
});

it("saves explicit preferences and shows restart requirement", async () => {
  const save = vi.fn(async (values: SettingsValues) => ({
    ...view,
    saved: values,
    restart_required: true,
  }));
  render(<SettingsPanel view={view} onSave={save} />);
  fireEvent.change(screen.getByLabelText("Listening address"), {
    target: { value: "127.0.0.1:8123" },
  });
  fireEvent.click(screen.getByRole("button", { name: "Save settings" }));
  await waitFor(() => expect(save).toHaveBeenCalledOnce());
  expect(save.mock.calls[0][0].listen).toBe("127.0.0.1:8123");
  await waitFor(() =>
    expect(
      screen.getByText("Restart LocalOps to apply saved settings."),
    ).toBeTruthy(),
  );
});

it("saves landing page and hidden navigation modules", async () => {
  const save = vi.fn(async (values: SettingsValues) => ({
    ...view,
    saved: values,
    restart_required: true,
  }));
  render(<SettingsPanel view={view} onSave={save} />);
  fireEvent.change(screen.getByLabelText("Start page"), {
    target: { value: "System" },
  });
  fireEvent.click(screen.getAllByLabelText("Docker")[0]);
  fireEvent.click(screen.getByRole("button", { name: "Save settings" }));
  await waitFor(() => expect(save).toHaveBeenCalledOnce());
  expect(save.mock.calls[0][0].dashboard_landing).toBe("System");
  expect(save.mock.calls[0][0].hidden_modules).toBe("Docker");
});

it("saves disabled optional modules separately from navigation visibility", async () => {
  const save = vi.fn(async (values: SettingsValues) => ({
    ...view,
    saved: values,
    restart_required: true,
  }));
  render(<SettingsPanel view={view} onSave={save} />);
  fireEvent.click(screen.getAllByLabelText("Docker")[1]);
  fireEvent.click(screen.getByRole("button", { name: "Save settings" }));
  await waitFor(() => expect(save).toHaveBeenCalledOnce());
  expect(save.mock.calls[0][0].disabled_modules).toBe("Docker");
});
