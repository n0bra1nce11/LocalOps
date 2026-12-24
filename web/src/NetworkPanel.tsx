import { useMemo, useState } from 'react';
import { formatBytes } from './components';

export type NetworkInterface = {
  name: string;
  status: 'up' | 'down';
  addresses: string[];
  counters_available: boolean;
  received_bytes: number;
  transmitted_bytes: number;
  download_bytes_per_second: number | null;
  upload_bytes_per_second: number | null;
};

export function filterInterfaces(items: NetworkInterface[], query: string): NetworkInterface[] {
  const term = query.trim().toLowerCase();
  return !term ? items : items.filter((item) => [item.name, ...item.addresses].some((value) => value.toLowerCase().includes(term)));
}

export default function NetworkPanel({ interfaces }: { interfaces: NetworkInterface[] }) {
  const [query, setQuery] = useState('');
  const visible = useMemo(() => filterInterfaces(interfaces, query), [interfaces, query]);
  return <section className="panel"><div className="panel-heading"><div><h2>Local network interfaces</h2><p>Addresses and transfer counters from this machine. No remote discovery.</p></div><span className="count">{visible.length} shown</span></div>
    <div className="filters"><label>Search interfaces<input type="search" value={query} onChange={(event) => setQuery(event.target.value)} placeholder="Name or address" /></label></div>
    {visible.length === 0 ? <p className="empty">No interfaces match this search.</p> : <div className="table-wrap"><table><thead><tr><th>Interface</th><th>Status</th><th>Addresses</th><th>Received</th><th>Transmitted</th><th>Download</th><th>Upload</th></tr></thead><tbody>{visible.map((item) => <tr key={item.name}><td className="mono strong">{item.name}</td><td><span className={`badge ${item.status === 'up' ? 'safe' : 'warn'}`}>{item.status}</span></td><td className="mono">{item.addresses.length ? item.addresses.join(', ') : 'Unavailable'}</td><td>{item.counters_available ? formatBytes(item.received_bytes) : 'Unavailable'}</td><td>{item.counters_available ? formatBytes(item.transmitted_bytes) : 'Unavailable'}</td><td>{item.download_bytes_per_second === null ? 'Unavailable' : `${formatBytes(item.download_bytes_per_second)}/s`}</td><td>{item.upload_bytes_per_second === null ? 'Unavailable' : `${formatBytes(item.upload_bytes_per_second)}/s`}</td></tr>)}</tbody></table></div>}
  </section>;
}
