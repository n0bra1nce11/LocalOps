// @vitest-environment jsdom
import { afterEach, expect, it, vi } from "vitest";
import {
  cleanup,
  fireEvent,
  render,
  screen,
  waitFor,
} from "@testing-library/react";
import NetworkPanel from "./NetworkPanel";

afterEach(() => {
  cleanup();
  vi.restoreAllMocks();
});

it("loads historical bandwidth for the selected local interface", async () => {
  vi.stubGlobal(
    "ResizeObserver",
    class {
      constructor(
        private callback: (
          entries: { contentRect: { width: number; height: number } }[],
        ) => void,
      ) {}
      observe() {
        this.callback([{ contentRect: { width: 600, height: 300 } }]);
      }
      unobserve() {}
      disconnect() {}
    },
  );
  const read = vi.fn(async () => [
    {
      at: "2026-12-24T00:00:00Z",
      name: "eth0",
      download_bytes_per_second: null,
      upload_bytes_per_second: null,
    },
    {
      at: "2026-12-24T00:01:00Z",
      name: "eth0",
      download_bytes_per_second: 100,
      upload_bytes_per_second: 50,
    },
  ]);
  render(
    <NetworkPanel
      interfaces={[
        {
          name: "eth0",
          status: "up",
          addresses: [],
          counters_available: true,
          received_bytes: 100,
          transmitted_bytes: 50,
          download_bytes_per_second: 100,
          upload_bytes_per_second: 50,
        },
      ]}
      onHistory={read}
    />,
  );
  expect(read).not.toHaveBeenCalled();
  fireEvent.click(
    screen.getByRole("button", { name: "Load bandwidth history" }),
  );
  await waitFor(() => expect(read).toHaveBeenCalledWith("eth0"));
  expect(await screen.findByText("2 samples")).toBeTruthy();
});
