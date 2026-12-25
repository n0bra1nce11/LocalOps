import { useMemo, useState } from 'react';
import { formatBytes } from './components';

export type Mount = {
  source: string;
  filesystem: string;
  mount_point: string;
  status: 'available' | 'unavailable';
  usage: { total_bytes: number; used_bytes: number; available_bytes: number; percent: number } | null;
  io?: { reads: number; read_bytes: number; writes: number; write_bytes: number } | null;
};

export function filterMounts(mounts: Mount[], query: string): Mount[] {
  const term = query.trim().toLowerCase();
  return !term ? mounts : mounts.filter((mount) => [mount.source, mount.filesystem, mount.mount_point].some((value) => value.toLowerCase().includes(term)));
}

export default function StoragePanel({ mounts }: { mounts: Mount[] }) {
  const [query, setQuery] = useState('');
  const visible = useMemo(() => filterMounts(mounts, query), [mounts, query]);
  return <section className="panel"><div className="panel-heading"><div><h2>Mounted filesystems</h2><p>Capacity and availability reported by the local operating system.</p></div><span className="count">{visible.length} shown</span></div>
    <div className="filters"><label>Search mounts<input type="search" value={query} onChange={(event) => setQuery(event.target.value)} placeholder="Mount point, device, filesystem" /></label></div>
    {visible.length === 0 ? <p className="empty">No mounts match this search.</p> : <div className="table-wrap"><table><thead><tr><th>Mount point</th><th>Source</th><th>Filesystem</th><th>Used</th><th>Available</th><th>Capacity</th><th>Read since boot</th><th>Written since boot</th></tr></thead><tbody>{visible.map((mount, index) => <tr key={`${mount.mount_point}-${index}`}><td className="mono strong">{mount.mount_point}</td><td className="mono">{mount.source}</td><td>{mount.filesystem}</td><td>{mount.usage ? <div className="usage-cell"><span>{formatBytes(mount.usage.used_bytes)} · {Math.round(mount.usage.percent)}%</span><span className="progress"><span style={{ width: `${Math.min(100, Math.max(0, mount.usage.percent))}%` }} /></span></div> : 'Unavailable'}</td><td>{mount.usage ? formatBytes(mount.usage.available_bytes) : 'Unavailable'}</td><td>{mount.usage ? formatBytes(mount.usage.total_bytes) : 'Unavailable'}</td><td>{mount.io ? formatBytes(mount.io.read_bytes) : 'Unavailable'}</td><td>{mount.io ? formatBytes(mount.io.write_bytes) : 'Unavailable'}</td></tr>)}</tbody></table></div>}
  </section>;
}
