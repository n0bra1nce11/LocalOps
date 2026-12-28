import type { ReactNode } from "react";
import { MeterRow, Pane } from "./ui";

export type SystemSnapshot = {
  timestamp: string;
  hostname: string;
  os: string;
  kernel: string;
  uptime_seconds: number;
  cpu_percent: number | null;
  cpu_model?: string;
  cores?: { index: number; percent: number | null }[];
  temperatures?: { label: string; celsius: number }[];
  batteries?: { name: string; percent: number; status: string }[];
  gpus?: {
    name: string;
    vendor_id: string;
    device_id: string;
    utilization_percent?: number | null;
    memory_total_bytes?: number | null;
    memory_used_bytes?: number | null;
  }[];
  load_1: number;
  load_5: number;
  load_15: number;
  memory_total_bytes: number;
  memory_available_bytes: number;
  memory_cached_bytes: number;
  swap_total_bytes: number;
  swap_used_bytes: number;
};

export type Socket = {
  port: number;
  protocol: string;
  state: string;
  address: string;
  family: string;
  binding: "loopback" | "non_loopback";
  pid: number | null;
  process_name: string | null;
};

export function formatBytes(bytes: number): string {
  if (!Number.isFinite(bytes) || bytes < 0) return "Unavailable";
  if (bytes < 1024) return `${Math.round(bytes)} B`;
  const units = ["KiB", "MiB", "GiB", "TiB"];
  let value = bytes;
  let unit = -1;
  do {
    value /= 1024;
    unit += 1;
  } while (value >= 1024 && unit < units.length - 1);
  return `${value.toFixed(1)} ${units[unit]}`;
}

export function formatPercent(value: number | null): string {
  return value === null || !Number.isFinite(value)
    ? "Unavailable"
    : `${Math.round(value)}%`;
}

export function filterSockets(
  sockets: Socket[],
  query: string,
  binding: "all" | Socket["binding"],
): Socket[] {
  const term = query.trim().toLowerCase();
  return sockets.filter(
    (socket) =>
      (binding === "all" || socket.binding === binding) &&
      (!term ||
        [
          socket.port,
          socket.protocol,
          socket.state,
          socket.address,
          socket.pid,
          socket.process_name,
        ].some((value) =>
          String(value ?? "")
            .toLowerCase()
            .includes(term),
        )),
  );
}

export function formatUptime(seconds: number): string {
  const days = Math.floor(seconds / 86400);
  const hours = Math.floor((seconds % 86400) / 3600);
  const minutes = Math.floor((seconds % 3600) / 60);
  return `${days ? `${days}d ` : ""}${hours}h ${minutes}m`;
}

export type DiskUsage = {
  mount_point: string;
  used_bytes: number;
  total_bytes: number;
  percent: number;
};

const OVERVIEW_CORES = 16;

export function SystemPanel({
  snapshot,
  showCores = false,
  disks = [],
  history,
  children,
}: {
  snapshot: SystemSnapshot;
  showCores?: boolean;
  disks?: DiskUsage[];
  history?: ReactNode;
  children?: ReactNode;
}) {
  const memoryUsed =
    snapshot.memory_total_bytes - snapshot.memory_available_bytes;
  const memoryPercent =
    snapshot.memory_total_bytes > 0
      ? (100 * memoryUsed) / snapshot.memory_total_bytes
      : null;
  const swapPercent =
    snapshot.swap_total_bytes > 0
      ? (100 * snapshot.swap_used_bytes) / snapshot.swap_total_bytes
      : null;
  const cores = snapshot.cores ?? [];
  const shownCores = showCores ? cores : cores.slice(0, OVERVIEW_CORES);
  const load = `${snapshot.load_1.toFixed(2)} ${snapshot.load_5.toFixed(2)} ${snapshot.load_15.toFixed(2)}`;
  return (
    <div className="grid-2">
      <div className="column">
        <Pane
          title={`CPU ${formatPercent(snapshot.cpu_percent)}`}
          meta={cores.length ? `${cores.length} cores` : undefined}
        >
          <div className="stack">
            <MeterRow
              label="Total"
              percent={snapshot.cpu_percent}
              value={formatPercent(snapshot.cpu_percent)}
            />
            {shownCores.length > 0 && (
              <div
                className={`core-grid ${showCores ? "dense" : ""}`}
                tabIndex={showCores ? 0 : undefined}
              >
                {shownCores.map((core) => (
                  <MeterRow
                    key={core.index}
                    label={`Core ${core.index}`}
                    percent={core.percent}
                    value={formatPercent(core.percent)}
                  />
                ))}
              </div>
            )}
          </div>
          <p className="pane-foot">
            load {load}
            {cores.length > shownCores.length &&
              ` · ${cores.length - shownCores.length} more cores on the System page`}
            {!cores.length && " · per-core readings are unavailable"}
          </p>
        </Pane>
        {showCores && (
          <Pane title="Hardware sensors" tone="yellow">
            <dl className="facts">
              <dt>temperatures</dt>
              <dd>
                {snapshot.temperatures?.length
                  ? snapshot.temperatures.map((item, index) => (
                      <div key={`${item.label}-${index}`}>
                        {item.label}: {item.celsius.toFixed(1)}°C
                      </div>
                    ))
                  : "Temperature information unavailable"}
              </dd>
              <dt>batteries</dt>
              <dd>
                {snapshot.batteries?.length
                  ? snapshot.batteries.map((item) => (
                      <div key={item.name}>
                        {item.name}: {item.percent}% · {item.status}
                      </div>
                    ))
                  : "Battery information unavailable"}
              </dd>
              <dt>gpus</dt>
              <dd>
                {snapshot.gpus?.length
                  ? snapshot.gpus.map((item) => (
                      <div key={item.name}>
                        {item.name}: {item.vendor_id} / {item.device_id}
                        <small className="subtle">
                          Utilization{" "}
                          {formatPercent(item.utilization_percent ?? null)} ·{" "}
                          {item.memory_total_bytes != null &&
                          item.memory_used_bytes != null
                            ? `${formatBytes(item.memory_used_bytes)} of ${formatBytes(item.memory_total_bytes)} VRAM`
                            : "VRAM unavailable"}
                        </small>
                      </div>
                    ))
                  : "GPU information unavailable"}
              </dd>
            </dl>
          </Pane>
        )}
        {history}
      </div>
      <div className="column">
        <Pane title={disks.length ? "Memory and disk" : "Memory"} tone="cyan">
          <div className="stack">
            <MeterRow
              label="RAM"
              percent={memoryPercent}
              tone={
                memoryPercent !== null && memoryPercent < 70
                  ? "cyan"
                  : undefined
              }
              value={`${formatPercent(memoryPercent)} · ${formatBytes(memoryUsed)} / ${formatBytes(snapshot.memory_total_bytes)}`}
            />
            <MeterRow
              label="Swap"
              percent={swapPercent}
              tone={
                swapPercent !== null && swapPercent < 70 ? "cyan" : undefined
              }
              value={
                swapPercent === null
                  ? "Not configured"
                  : `${formatPercent(swapPercent)} · ${formatBytes(snapshot.swap_used_bytes)} / ${formatBytes(snapshot.swap_total_bytes)}`
              }
            />
            {disks.map((disk) => (
              <MeterRow
                key={disk.mount_point}
                label={<span title={disk.mount_point}>{disk.mount_point}</span>}
                percent={disk.percent}
                tone={disk.percent < 70 ? "cyan" : undefined}
                value={`${formatPercent(disk.percent)} · ${formatBytes(disk.used_bytes)} / ${formatBytes(disk.total_bytes)}`}
              />
            ))}
          </div>
          <p className="pane-foot">
            {formatBytes(snapshot.memory_available_bytes)} available ·{" "}
            {formatBytes(snapshot.memory_cached_bytes)} cached
            {!showCores &&
              ` · up ${formatUptime(snapshot.uptime_seconds)} · ${snapshot.os} · ${snapshot.kernel}`}
          </p>
        </Pane>
        {showCores && (
          <Pane title="Host" tone="yellow">
            <dl className="facts">
              <dt>host</dt>
              <dd>{snapshot.hostname}</dd>
              <dt>os</dt>
              <dd>{snapshot.os}</dd>
              <dt>kernel</dt>
              <dd>{snapshot.kernel}</dd>
              <dt>uptime</dt>
              <dd>{formatUptime(snapshot.uptime_seconds)}</dd>
              <dt>cpu</dt>
              <dd>{snapshot.cpu_model || "Unavailable"}</dd>
              <dt>load 1/5/15m</dt>
              <dd>{load}</dd>
            </dl>
          </Pane>
        )}
        {children}
      </div>
    </div>
  );
}
