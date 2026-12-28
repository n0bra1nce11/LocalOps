// @vitest-environment jsdom
import { afterEach, expect, it, vi } from "vitest";
import { cleanup, fireEvent, render, screen } from "@testing-library/react";
import ChangeTimeline from "./ChangeTimeline";
afterEach(() => cleanup());
it("filters local change events and links to affected modules", () => {
  const go = vi.fn();
  render(
    <ChangeTimeline
      events={[
        {
          at: "2026-12-28T12:00:00Z",
          type: "service_change",
          module: "services",
          outcome: "failed",
          target: "user/demo.service",
        },
        {
          at: "2026-12-28T12:01:00Z",
          type: "port_new",
          module: "ports",
          outcome: "observed",
          target: "tcp|ipv4|0.0.0.0|3000",
        },
      ]}
      onNavigate={go}
    />,
  );
  expect(screen.getByText("user/demo.service")).toBeTruthy();
  fireEvent.change(screen.getByLabelText("Filter changes"), {
    target: { value: "ports" },
  });
  expect(screen.queryByText("user/demo.service")).toBeNull();
  fireEvent.click(screen.getByRole("button", { name: "Open Ports" }));
  expect(go).toHaveBeenCalledWith("Ports");
  expect(screen.getByText(/does not prove cause/i)).toBeTruthy();
});
