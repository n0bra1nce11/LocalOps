import { useMemo, useState } from 'react';

export type Service = { name: string; description: string; active_state: string; sub_state: string; unit_file_state: string };
export type ServiceScope = { status: 'available' | 'unavailable' | 'permission_denied'; services: Service[]; running: number; failed: number };
export type ServiceSnapshot = { timestamp: string; system: ServiceScope; user: ServiceScope };

export function filterServices(services: Service[], query: string, state: string): Service[] {
  const term = query.trim().toLowerCase();
  return services.filter((service) => (state === 'all' || service.active_state === state) && (!term || [service.name, service.description, service.active_state].some((value) => value.toLowerCase().includes(term))));
}

function ScopePanel({ title, scope }: { title: string; scope: ServiceScope }) {
  const [query, setQuery] = useState('');
  const [state, setState] = useState('all');
  const visible = useMemo(() => filterServices(scope.services, query, state), [scope.services, query, state]);
  if (scope.status !== 'available') return <section className="panel"><h2>{title}</h2><p className="empty">{scope.status === 'permission_denied' ? 'Permission denied' : 'Unavailable'} — systemd could not provide this scope.</p></section>;
  return <section className="panel"><div className="panel-heading"><div><h2>{title}</h2><p>{scope.running} running · {scope.failed} failed · {scope.services.length} total</p></div><span className="count">{visible.length} shown</span></div>
    <div className="filters"><label>Search services<input type="search" value={query} onChange={(event) => setQuery(event.target.value)} placeholder="Name or description" /></label><label>State<select value={state} onChange={(event) => setState(event.target.value)}><option value="all">All states</option><option value="active">Active</option><option value="inactive">Inactive</option><option value="failed">Failed</option></select></label></div>
    {visible.length === 0 ? <p className="empty">No services match these filters.</p> : <div className="table-wrap"><table><thead><tr><th>Service</th><th>Description</th><th>State</th><th>Substate</th><th>Unit file</th></tr></thead><tbody>{visible.map((service) => <tr key={service.name}><td className="mono strong">{service.name}</td><td>{service.description || 'Unavailable'}</td><td><span className={`badge ${service.active_state === 'active' ? 'safe' : service.active_state === 'failed' ? 'warn' : ''}`}>{service.active_state}</span></td><td>{service.sub_state}</td><td>{service.unit_file_state}</td></tr>)}</tbody></table></div>}
  </section>;
}

export default function ServicePanel({ snapshot }: { snapshot: ServiceSnapshot }) {
  return <><ScopePanel title="System services" scope={snapshot.system} /><ScopePanel title="User services" scope={snapshot.user} /></>;
}
