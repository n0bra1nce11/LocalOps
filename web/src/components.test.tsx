import { renderToStaticMarkup } from "react-dom/server";
import { describe, expect, it } from "vitest";
import {
  filterSockets,
  formatBytes,
  formatUptime,
  SystemPanel,
  type SystemSnapshot,
  type Socket,
} from "./components";

const snapshot: SystemSnapshot = {
  timestamp: "2026-12-24T00:00:00Z",
  hostname: "kali",
  os: "Kali GNU/Linux Rolling",
  kernel: "7.1-test",
  uptime_seconds: 3600,
  cpu_percent: null,
  load_1: 0.1,
  load_5: 0.2,
  load_15: 0.3,
  memory_total_bytes: 1024 * 1024 * 1024,
  memory_available_bytes: 512 * 1024 * 1024,
  memory_cached_bytes: 128 * 1024 * 1024,
  swap_total_bytes: 0,
  swap_used_bytes: 0,
};

describe("system presentation", () => {
  it("distinguishes unavailable CPU from unconfigured swap", () => {
    const html = renderToStaticMarkup(<SystemPanel snapshot={snapshot} />);
    expect(html).toContain("Unavailable");
    expect(html).toContain("Not configured");
    expect(html).toContain("Kali GNU/Linux Rolling");
  });

  it("shows zero utilization when swap exists but is unused", () => {
    const html = renderToStaticMarkup(
      <SystemPanel
        snapshot={{ ...snapshot, swap_total_bytes: 1024, swap_used_bytes: 0 }}
      />,
    );
    expect(html).toContain("0%");
    expect(html).not.toContain("Not configured");
  });

  it("formats binary bytes without hiding zero", () => {
    expect(formatBytes(0)).toBe("0 B");
    expect(formatBytes(1024 * 1024 * 1024)).toBe("1.0 GiB");
  });

  it("rounds fractional transfer rates and formats long uptimes", () => {
    expect(formatBytes(103.95467134521995)).toBe("104 B");
    expect(formatUptime(385320)).toBe("4d 11h 2m");
    expect(formatUptime(3600)).toBe("1h 0m");
  });

  it("shows per-core readings and CPU model", () => {
    const html = renderToStaticMarkup(
      <SystemPanel
        snapshot={{
          ...snapshot,
          cpu_model: "Fixture CPU",
          cores: [
            { index: 0, percent: 0 },
            { index: 1, percent: null },
          ],
        }}
        showCores
      />,
    );
    expect(html).toContain("Fixture CPU");
    expect(html).toContain("Core 0");
    expect(html).toContain("Core 1");
    expect(html).toContain("0%");
    expect(html).toContain("Unavailable");
  });

  it("shows optional hardware values and unavailable devices", () => {
    const html = renderToStaticMarkup(
      <SystemPanel
        snapshot={{
          ...snapshot,
          temperatures: [{ label: "Package", celsius: 45 }],
          batteries: [{ name: "BAT0", percent: 0, status: "Discharging" }],
          gpus: [],
        }}
        showCores
      />,
    );
    expect(html).toContain("Package");
    expect(html).toContain("45.0°C");
    expect(html).toContain("BAT0");
    expect(html).toContain("0%");
    expect(html).toContain("GPU information unavailable");
  });

  it("distinguishes zero GPU utilization from unsupported readings", () => {
    const html = renderToStaticMarkup(
      <SystemPanel
        snapshot={{
          ...snapshot,
          gpus: [
            {
              name: "card0",
              vendor_id: "0x10de",
              device_id: "0x1f06",
              utilization_percent: null,
              memory_total_bytes: null,
              memory_used_bytes: null,
            },
            {
              name: "card1",
              vendor_id: "0x1002",
              device_id: "0x744c",
              utilization_percent: 0,
              memory_total_bytes: 8589934592,
              memory_used_bytes: 1073741824,
            },
          ],
        }}
        showCores
      />,
    );
    expect(html).toContain("card0");
    expect(html).toContain("Utilization Unavailable");
    expect(html).toContain("card1");
    expect(html).toContain("Utilization 0%");
    expect(html).toContain("1.0 GiB of 8.0 GiB VRAM");
  });
});

describe("socket filtering", () => {
  const sockets: Socket[] = [
    {
      port: 9876,
      protocol: "tcp",
      state: "LISTEN",
      address: "127.0.0.1",
      family: "ipv4",
      binding: "loopback",
      pid: 42,
      process_name: "localops",
    },
    {
      port: 53,
      protocol: "udp",
      state: "UNCONN",
      address: "0.0.0.0",
      family: "ipv4",
      binding: "non_loopback",
      pid: null,
      process_name: null,
    },
  ];

  it("matches process names and binding filters", () => {
    expect(
      filterSockets(sockets, "localops", "all").map((s) => s.port),
    ).toEqual([9876]);
    expect(
      filterSockets(sockets, "", "non_loopback").map((s) => s.port),
    ).toEqual([53]);
  });
});
