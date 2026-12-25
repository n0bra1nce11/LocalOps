import { useMemo, useState } from 'react';

export type AuditEvent = {
  at: string;
  type: string;
  module: string;
  outcome: string;
  target?: string;
};

export function filterEvents(events: AuditEvent[], query: string): AuditEvent[] {
  const term = query.trim().toLowerCase();
  return !term ? events : events.filter((event) => [event.type, event.module, event.outcome, event.target ?? ''].some((value) => value.toLowerCase().includes(term)));
}

export default function ActivityPanel({ events }: { events: AuditEvent[] }) {
  const [query, setQuery] = useState('');
  const visible = useMemo(() => filterEvents(events, query), [events, query]);
  return <section className="panel"><div className="panel-heading"><div><h2>Application activity</h2><p>Local audit events, newest first.</p></div><span className="count">{visible.length} shown</span></div>
    <div className="filters"><label>Search activity<input type="search" value={query} onChange={(event) => setQuery(event.target.value)} placeholder="Module, type, outcome" /></label></div>
    {visible.length === 0 ? <p className="empty">No activity matches this search.</p> : <div className="table-wrap" tabIndex={0}><table><thead><tr><th>Time</th><th>Type</th><th>Module</th><th>Outcome</th><th>Target</th></tr></thead><tbody>{visible.map((event, index) => <tr key={`${event.at}-${event.type}-${index}`}><td>{new Date(event.at).toLocaleString()}</td><td className="mono">{event.type}</td><td>{event.module}</td><td>{event.outcome}</td><td className="mono">{event.target || '—'}</td></tr>)}</tbody></table></div>}
  </section>;
}
