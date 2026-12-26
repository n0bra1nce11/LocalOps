// @vitest-environment jsdom
import { afterEach, expect, it, vi } from "vitest";
import {
  cleanup,
  fireEvent,
  render,
  screen,
  waitFor,
} from "@testing-library/react";
import ProcessPanel, { type Process } from "./ProcessPanel";

afterEach(() => {
  cleanup();
  vi.restoreAllMocks();
});

it("requires typed confirmation bound to PID and start ticks", async () => {
  const process: Process = {
    pid: 42,
    ppid: 1,
    name: "vite",
    uid: 1000,
    owner: "student",
    state: "running",
    start_time: "2026-12-24T00:00:00Z",
    start_ticks: 123,
    cpu_percent: 0,
    memory_bytes: 1024,
    memory_percent: 1,
  };
  const terminate = vi.fn(async () => {});
  render(
    <ProcessPanel
      processes={[process]}
      allowedNames={["vite"]}
      onTerminate={terminate}
    />,
  );
  fireEvent.click(screen.getByRole("button", { name: "Terminate PID 42" }));
  expect(
    (
      screen.getByRole("button", {
        name: "Confirm termination",
      }) as HTMLButtonElement
    ).disabled,
  ).toBe(true);
  fireEvent.change(screen.getByLabelText("Type TERMINATE 42 to confirm"), {
    target: { value: "TERMINATE 42" },
  });
  fireEvent.click(screen.getByRole("button", { name: "Confirm termination" }));
  await waitFor(() => expect(terminate).toHaveBeenCalledOnce());
  expect(terminate).toHaveBeenCalledWith({
    pid: 42,
    expected_name: "vite",
    expected_start_ticks: 123,
    confirmation: "TERMINATE 42",
  });
});

it("focuses and contains the confirmation dialog, then restores the trigger", () => {
  const process: Process = {
    pid: 42,
    ppid: 1,
    name: "vite",
    uid: 1000,
    owner: "student",
    state: "running",
    start_time: "2026-12-24T00:00:00Z",
    start_ticks: 123,
    cpu_percent: 0,
    memory_bytes: 1024,
    memory_percent: 1,
  };
  const terminate = vi.fn(async () => {});
  render(
    <ProcessPanel
      processes={[process]}
      allowedNames={["vite"]}
      onTerminate={terminate}
    />,
  );
  const trigger = screen.getByRole("button", { name: "Terminate PID 42" });
  trigger.focus();
  fireEvent.click(trigger);
  const input = screen.getByLabelText("Type TERMINATE 42 to confirm");
  expect(document.activeElement).toBe(input);
  fireEvent.keyDown(input, { key: "Tab", shiftKey: true });
  expect(document.activeElement).toBe(
    screen.getByRole("button", { name: "Cancel" }),
  );
  fireEvent.keyDown(input, { key: "Escape" });
  expect(screen.queryByRole("alertdialog")).toBeNull();
  expect(document.activeElement).toBe(trigger);
  expect(terminate).not.toHaveBeenCalled();
});
