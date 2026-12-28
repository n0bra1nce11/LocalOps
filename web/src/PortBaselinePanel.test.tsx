// @vitest-environment jsdom
import { afterEach, expect, it, vi } from "vitest";
import {
  cleanup,
  fireEvent,
  render,
  screen,
  waitFor,
} from "@testing-library/react";
import PortBaselinePanel, { type PortBaselineView } from "./PortBaselinePanel";

afterEach(() => cleanup());

it("shows confirmed new bindings and requires typed baseline confirmation", async () => {
  const view: PortBaselineView = {
    configured: true,
    bindings: [
      {
        protocol: "tcp",
        family: "ipv4",
        address: "127.0.0.1",
        port: 9876,
        binding: "loopback",
      },
    ],
    new: [
      {
        protocol: "tcp",
        family: "ipv4",
        address: "0.0.0.0",
        port: 3000,
        binding: "non_loopback",
      },
    ],
  };
  const save = vi.fn(async () => {});
  render(<PortBaselinePanel view={view} onSave={save} />);
  expect(screen.getByText("0.0.0.0:3000")).toBeTruthy();
  expect(screen.getByText(/not confirmed external reachability/i)).toBeTruthy();
  fireEvent.click(
    screen.getByRole("button", { name: "Replace port baseline" }),
  );
  const confirm = screen.getByRole("button", {
    name: "Confirm baseline",
  }) as HTMLButtonElement;
  expect(confirm.disabled).toBe(true);
  fireEvent.change(
    screen.getByLabelText("Type SAVE PORT BASELINE to confirm"),
    { target: { value: "SAVE PORT BASELINE" } },
  );
  fireEvent.click(confirm);
  await waitFor(() => expect(save).toHaveBeenCalledOnce());
});

it("does not offer baseline creation while the port inventory is unavailable", () => {
  render(
    <PortBaselinePanel
      view={null}
      error="Port baseline unavailable."
      onSave={vi.fn()}
    />,
  );
  expect(screen.getByRole("alert").textContent).toContain(
    "Port baseline unavailable.",
  );
  expect(
    screen.queryByRole("button", { name: "Save port baseline" }),
  ).toBeNull();
});
