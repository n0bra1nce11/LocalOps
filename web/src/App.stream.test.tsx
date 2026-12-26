// @vitest-environment jsdom
import { afterEach, expect, it, vi } from "vitest";
import { act, cleanup, render, screen, waitFor } from "@testing-library/react";
import App from "./App";

class FakeSource {
  static current: FakeSource;
  listeners = new Map<string, (event: MessageEvent) => void>();
  onerror: (() => void) | null = null;
  closed = false;
  constructor(public url: string) {
    FakeSource.current = this;
  }
  addEventListener(type: string, listener: (event: MessageEvent) => void) {
    this.listeners.set(type, listener);
  }
  close() {
    this.closed = true;
  }
  emit(type: string, data: unknown) {
    this.listeners.get(type)?.({ data: JSON.stringify(data) } as MessageEvent);
  }
}

afterEach(() => {
  cleanup();
  vi.unstubAllGlobals();
  vi.restoreAllMocks();
});

it("uses authenticated system events for live readings", async () => {
  vi.stubGlobal("EventSource", FakeSource);
  vi.stubGlobal(
    "fetch",
    vi.fn(async (input: string) =>
      input.endsWith("/session")
        ? new Response(JSON.stringify({ csrf: "test" }), { status: 200 })
        : new Response("", { status: 503 }),
    ),
  );
  render(<App />);
  await waitFor(() =>
    expect(FakeSource.current?.url).toBe("/api/v1/system/events"),
  );
  act(() =>
    FakeSource.current.emit("system", {
      timestamp: new Date().toISOString(),
      hostname: "stream-host",
      os: "Kali",
      kernel: "test",
      uptime_seconds: 60,
      cpu_percent: 25,
      load_1: 0,
      load_5: 0,
      load_15: 0,
      memory_total_bytes: 1024,
      memory_available_bytes: 512,
      memory_cached_bytes: 0,
      swap_total_bytes: 0,
      swap_used_bytes: 0,
    }),
  );
  await waitFor(() =>
    expect(screen.getAllByText("stream-host").length).toBeGreaterThan(0),
  );
  expect(screen.getByText(/Live data/)).toBeTruthy();
});
