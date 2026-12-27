import type { ReactNode } from "react";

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
  if (bytes < 1024) return `${bytes} B`;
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

export function Metric({
  label,
  value,
  detail,
}: {
  label: string;
  value: ReactNode;
  detail?: string;
}) {
  return (
    <div className="metric">
      <div className="metric-label">{label}</div>
      <div className="metric-value">{value}</div>
      {detail && <div className="metric-detail">{detail}</div>}
    </div>
  );
}

export function SystemPanel({
  snapshot,
  showCores = false,
}: {
  snapshot: SystemSnapshot;
  showCores?: boolean;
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
  return (
    <>
      <div className="metric-grid">
        <Metric
          label="CPU utilization"
          value={formatPercent(snapshot.cpu_percent)}
          detail="Aggregate across all cores"
        />
        <Metric
          label="Memory"
          value={formatPercent(memoryPercent)}
          detail={`${formatBytes(memoryUsed)} of ${formatBytes(snapshot.memory_total_bytes)}`}
        />
        <Metric
          label="Swap"
          value={
            swapPercent === null ? "Not configured" : formatPercent(swapPercent)
          }
          detail={
            swapPercent === null
              ? "No swap space configured"
              : `${formatBytes(snapshot.swap_used_bytes)} of ${formatBytes(snapshot.swap_total_bytes)}`
          }
        />
        <Metric
          label="Uptime"
          value={`${Math.floor(snapshot.uptime_seconds / 3600)}h ${Math.floor((snapshot.uptime_seconds % 3600) / 60)}m`}
        />
      </div>
      <section className="panel">
        <h2>Host details</h2>
        <dl className="detail-grid">
          <div>
            <dt>Hostname</dt>
            <dd>{snapshot.hostname}</dd>
          </div>
          <div>
            <dt>Operating system</dt>
            <dd>{snapshot.os}</dd>
          </div>
          <div>
            <dt>Kernel</dt>
            <dd>{snapshot.kernel}</dd>
          </div>
          <div>
            <dt>Load (1 / 5 / 15 min)</dt>
            <dd>
              {snapshot.load_1.toFixed(2)} / {snapshot.load_5.toFixed(2)} /{" "}
              {snapshot.load_15.toFixed(2)}
            </dd>
          </div>
          <div>
            <dt>Available memory</dt>
            <dd>{formatBytes(snapshot.memory_available_bytes)}</dd>
          </div>
          <div>
            <dt>Cached memory</dt>
            <dd>{formatBytes(snapshot.memory_cached_bytes)}</dd>
          </div>
          <div>
            <dt>CPU model</dt>
            <dd>{snapshot.cpu_model || "Unavailable"}</dd>
          </div>
        </dl>
      </section>
      {showCores && (
        <section className="panel">
          <div className="panel-heading">
            <div>
              <h2>Per-core CPU</h2>
              <p>Utilization since the previous sample.</p>
            </div>
            <span className="count">{snapshot.cores?.length ?? 0} cores</span>
          </div>
          {snapshot.cores?.length ? (
            <div className="core-grid">
              {snapshot.cores.map((core) => (
                <div className="core-item" key={core.index}>
                  <span>Core {core.index}</span>
                  <strong>{formatPercent(core.percent)}</strong>
                  <span className="progress">
                    <span
                      style={{
                        width: `${Math.max(0, Math.min(100, core.percent ?? 0))}%`,
                      }}
                    />
                  </span>
                </div>
              ))}
            </div>
          ) : (
            <p className="empty">Per-core readings are unavailable.</p>
          )}
        </section>
      )}
      {showCores && (
        <section className="panel">
          <h2>Hardware sensors</h2>
          <dl className="detail-grid">
            <div>
              <dt>Temperatures</dt>
              <dd>
                {snapshot.temperatures?.length
                  ? snapshot.temperatures.map((item) => (
                      <div key={item.label}>
                        {item.label}: {item.celsius.toFixed(1)}°C
                      </div>
                    ))
                  : "Temperature information unavailable"}
              </dd>
            </div>
            <div>
              <dt>Batteries</dt>
              <dd>
                {snapshot.batteries?.length
                  ? snapshot.batteries.map((item) => (
                      <div key={item.name}>
                        {item.name}: {item.percent}% · {item.status}
                      </div>
                    ))
                  : "Battery information unavailable"}
              </dd>
            </div>
            <div>
              <dt>GPUs</dt>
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
            </div>
          </dl>
        </section>
      )}
    </>
  );
}
