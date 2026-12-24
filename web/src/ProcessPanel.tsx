import { useMemo, useState } from 'react';
import { formatBytes, formatPercent } from './components';

export type Process = {
  pid: number;
  ppid: number;
  name: string;
  uid: number;
  owner: string;
  state: string;
  start_time: string;
  cpu_percent: number | null;
  memory_bytes: number;
  memory_percent: number;
};

export function filterProcesses(items: Process[], query: string): Process[] {
  const term = query.trim().toLowerCase();
  return !term ? items : items.filter((item) => [item.pid, item.ppid, item.name, item.owner, item.state].some((value) => String(value).toLowerCase().includes(term)));
}

export default function ProcessPanel({ processes }: { processes: Process[] }) {
  const [query, setQuery] = useState('');
  const [sort, setSort] = useState<'cpu' | 'memory' | 'pid'>('cpu');
  const visible = useMemo(() => filterProcesses(processes, query).sort((a, b) => sort === 'pid' ? a.pid - b.pid : sort === 'memory' ? b.memory_bytes - a.memory_bytes : (b.cpu_percent ?? -1) - (a.cpu_percent ?? -1)), [processes, query, sort]);
  return <section className="panel"><div className="panel-heading"><div><h2>Running processes</h2><p>Read-only process inventory from this machine.</p></div><span className="count">{visible.length} shown</span></div>
    <div className="filters"><label>Search processes<input type="search" value={query} onChange={(event) => setQuery(event.target.value)} placeholder="Name, PID, owner, state" /></label><label>Sort by<select value={sort} onChange={(event) => setSort(event.target.value as typeof sort)}><option value="cpu">CPU usage</option><option value="memory">Memory usage</option><option value="pid">PID</option></select></label></div>
    {visible.length === 0 ? <p className="empty">No processes match this search.</p> : <div className="table-wrap"><table><thead><tr><th>PID</th><th>Process</th><th>Owner</th><th>State</th><th>CPU</th><th>Memory</th><th>Started</th></tr></thead><tbody>{visible.map((process) => <tr key={process.pid}><td className="mono strong">{process.pid}</td><td>{process.name}<small className="subtle">Parent {process.ppid}</small></td><td>{process.owner}</td><td>{process.state}</td><td>{formatPercent(process.cpu_percent)}</td><td>{formatBytes(process.memory_bytes)}<small className="subtle">{formatPercent(process.memory_percent)}</small></td><td>{new Date(process.start_time).toLocaleString()}</td></tr>)}</tbody></table></div>}
  </section>;
}
