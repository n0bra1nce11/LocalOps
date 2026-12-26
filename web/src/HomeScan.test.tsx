// @vitest-environment jsdom
import { afterEach, expect, it, vi } from "vitest";
import {
  cleanup,
  fireEvent,
  render,
  screen,
  waitFor,
} from "@testing-library/react";
import StoragePanel from "./StoragePanel";

afterEach(() => {
  cleanup();
  vi.restoreAllMocks();
});

it("requests home breakdown only after a click and shows partial status", async () => {
  const scan = vi.fn(async () => ({
    items: [{ name: "project", bytes: 5, files: 1 }],
    entries: 10,
    complete: false,
  }));
  render(<StoragePanel mounts={[]} onScanHome={scan} />);
  expect(scan).not.toHaveBeenCalled();
  fireEvent.click(screen.getByRole("button", { name: "Scan home directory" }));
  await waitFor(() => expect(scan).toHaveBeenCalledTimes(1));
  expect(await screen.findByText("project")).toBeTruthy();
  expect(screen.getByText(/Partial result/)).toBeTruthy();
});
