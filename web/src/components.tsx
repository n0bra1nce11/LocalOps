import type { ReactNode } from 'react';

export type SystemSnapshot = {
  timestamp: string;
  hostname: string;
  os: string;
  kernel: string;
  uptime_seconds: number;
  cpu_percent: number | null;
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
  binding: 'loopback' | 'non_loopback';
  pid: number | null;
  process_name: string | null;
};

export function formatBytes(bytes: number): string {
  if (!Number.isFinite(bytes) || bytes < 0) return 'Unavailable';
  if (bytes < 1024) return `${bytes} B`;
  const units = ['KiB', 'MiB', 'GiB', 'TiB'];
  let value = bytes;
  let unit = -1;
  do { value /= 1024; unit += 1; } while (value >= 1024 && unit < units.length - 1);
  return `${value.toFixed(1)} ${units[unit]}`;
}

export function formatPercent(value: number | null): string {
  return value === null || !Number.isFinite(value) ? 'Unavailable' : `${Math.round(value)}%`;
}

export function filterSockets(sockets: Socket[], query: string, binding: 'all' | Socket['binding']): Socket[] {
  const term = query.trim().toLowerCase();
  return sockets.filter((socket) => (binding === 'all' || socket.binding === binding) &&
    (!term || [socket.port, socket.protocol, socket.state, socket.address, socket.pid, socket.process_name]
      .some((value) => String(value ?? '').toLowerCase().includes(term))));
}

export function Metric({ label, value, detail }: { label: string; value: ReactNode; detail?: string }) {
  return <div className="metric"><div className="metric-label">{label}</div><div className="metric-value">{value}</div>{detail && <div className="metric-detail">{detail}</div>}</div>;
}

export function SystemPanel({ snapshot }: { snapshot: SystemSnapshot }) {
  const memoryUsed = snapshot.memory_total_bytes - snapshot.memory_available_bytes;
  const memoryPercent = snapshot.memory_total_bytes > 0 ? 100 * memoryUsed / snapshot.memory_total_bytes : null;
  const swapPercent = snapshot.swap_total_bytes > 0 ? 100 * snapshot.swap_used_bytes / snapshot.swap_total_bytes : 0;
  return <>
    <div className="metric-grid">
      <Metric label="CPU utilization" value={formatPercent(snapshot.cpu_percent)} detail="Aggregate across all cores" />
      <Metric label="Memory" value={formatPercent(memoryPercent)} detail={`${formatBytes(memoryUsed)} of ${formatBytes(snapshot.memory_total_bytes)}`} />
      <Metric label="Swap" value={formatPercent(swapPercent)} detail={`${formatBytes(snapshot.swap_used_bytes)} of ${formatBytes(snapshot.swap_total_bytes)}`} />
      <Metric label="Uptime" value={`${Math.floor(snapshot.uptime_seconds / 3600)}h ${Math.floor((snapshot.uptime_seconds % 3600) / 60)}m`} />
    </div>
    <section className="panel">
      <h2>Host details</h2>
      <dl className="detail-grid">
        <div><dt>Hostname</dt><dd>{snapshot.hostname}</dd></div>
        <div><dt>Operating system</dt><dd>{snapshot.os}</dd></div>
        <div><dt>Kernel</dt><dd>{snapshot.kernel}</dd></div>
        <div><dt>Load (1 / 5 / 15 min)</dt><dd>{snapshot.load_1.toFixed(2)} / {snapshot.load_5.toFixed(2)} / {snapshot.load_15.toFixed(2)}</dd></div>
        <div><dt>Available memory</dt><dd>{formatBytes(snapshot.memory_available_bytes)}</dd></div>
        <div><dt>Cached memory</dt><dd>{formatBytes(snapshot.memory_cached_bytes)}</dd></div>
      </dl>
    </section>
  </>;
}
