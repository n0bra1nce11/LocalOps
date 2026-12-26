// @vitest-environment jsdom
import { afterEach, expect, it, vi } from "vitest";
import {
  cleanup,
  fireEvent,
  render,
  screen,
  waitFor,
} from "@testing-library/react";
import ServicePanel, { type ServiceSnapshot } from "./ServicePanel";

afterEach(() => {
  cleanup();
  vi.restoreAllMocks();
});

const snapshot: ServiceSnapshot = {
  timestamp: "2026-12-24T00:00:00Z",
  system: { status: "available", running: 0, failed: 0, services: [] },
  user: {
    status: "available",
    running: 1,
    failed: 0,
    services: [
      {
        name: "demo.service",
        description: "Demo",
        active_state: "active",
        sub_state: "running",
        unit_file_state: "enabled",
        fragment_path: "/home/test/demo.service",
      },
    ],
  },
};

it("requires typed confirmation for an allowlisted service", async () => {
  const action = vi.fn(async () => {});
  render(
    <ServicePanel
      snapshot={snapshot}
      allowedTargets={["user:demo.service"]}
      onAction={action}
    />,
  );
  fireEvent.click(screen.getByRole("button", { name: "Stop demo.service" }));
  expect(
    (
      screen.getByRole("button", {
        name: "Confirm service action",
      }) as HTMLButtonElement
    ).disabled,
  ).toBe(true);
  fireEvent.change(
    screen.getByLabelText("Type STOP user:demo.service to confirm"),
    { target: { value: "STOP user:demo.service" } },
  );
  fireEvent.click(
    screen.getByRole("button", { name: "Confirm service action" }),
  );
  await waitFor(() => expect(action).toHaveBeenCalledOnce());
  expect(action).toHaveBeenCalledWith({
    scope: "user",
    operation: "stop",
    name: "demo.service",
    expected_description: "Demo",
    expected_fragment_path: "/home/test/demo.service",
    confirmation: "STOP user:demo.service",
  });
});

it("keeps service confirmation focus inside and supports Escape", () => {
  const action = vi.fn(async () => {});
  render(
    <ServicePanel
      snapshot={snapshot}
      allowedTargets={["user:demo.service"]}
      onAction={action}
    />,
  );
  const trigger = screen.getByRole("button", { name: "Stop demo.service" });
  trigger.focus();
  fireEvent.click(trigger);
  const input = screen.getByLabelText("Type STOP user:demo.service to confirm");
  expect(document.activeElement).toBe(input);
  trigger.focus();
  expect(document.activeElement).toBe(input);
  fireEvent.keyDown(input, { key: "Escape" });
  expect(screen.queryByRole("alertdialog")).toBeNull();
  expect(document.activeElement).toBe(trigger);
  expect(action).not.toHaveBeenCalled();
});

it("loads a service log tail on demand and can hide it", async () => {
  const readLogs = vi.fn(async () => ({
    scope: "user" as const,
    name: "demo.service",
    text: "hello\n",
    truncated: false,
  }));
  render(<ServicePanel snapshot={snapshot} onLogs={readLogs} />);
  fireEvent.click(
    screen.getByRole("button", { name: "View logs for demo.service" }),
  );
  await waitFor(() =>
    expect(readLogs).toHaveBeenCalledWith("user", "demo.service"),
  );
  expect(
    await screen.findByText(
      (_, node) => node?.tagName === "PRE" && node.textContent === "hello\n",
    ),
  ).toBeTruthy();
  fireEvent.click(screen.getByRole("button", { name: "Hide service logs" }));
  expect(
    screen.queryByText(
      (_, node) => node?.tagName === "PRE" && node.textContent === "hello\n",
    ),
  ).toBeNull();
});
