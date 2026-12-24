import { useMemo, useState } from 'react';

export type Service = { name: string; description: string; active_state: string; sub_state: string; unit_file_state: string; fragment_path?: string; uptime_seconds?:number|null };
export type ServiceScope = { status: 'available' | 'unavailable' | 'permission_denied'; services: Service[]; running: number; failed: number };
export type ServiceSnapshot = { timestamp: string; system: ServiceScope; user: ServiceScope };
export type ServiceActionRequest = {scope:'system'|'user';operation:'start'|'stop'|'restart';name:string;expected_description:string;expected_fragment_path:string;confirmation:string};

export function filterServices(services: Service[], query: string, state: string): Service[] {
  const term = query.trim().toLowerCase();
  return services.filter((service) => (state === 'all' || service.active_state === state) && (!term || [service.name, service.description, service.active_state].some((value) => value.toLowerCase().includes(term))));
}

function ScopePanel({ title, scope, scopeName, allowedTargets, onAction }: { title: string; scope: ServiceScope; scopeName:'system'|'user'; allowedTargets:string[]; onAction?:(request:ServiceActionRequest)=>Promise<void> }) {
  const [query, setQuery] = useState('');
  const [state, setState] = useState('all');
  const [selected,setSelected]=useState<{service:Service;operation:ServiceActionRequest['operation']}|null>(null);
  const [confirmation,setConfirmation]=useState('');
  const [busy,setBusy]=useState(false);
  const [actionError,setActionError]=useState('');
  const [actionMessage,setActionMessage]=useState('');
  const visible = useMemo(() => filterServices(scope.services, query, state), [scope.services, query, state]);
  const choose=(service:Service,operation:ServiceActionRequest['operation'])=>{setSelected({service,operation});setConfirmation('');setActionError('');};
  const run=async()=>{
    if(!selected || !onAction) return;
    const {service,operation}=selected;
    if(confirmation!==`${operation.toUpperCase()} ${scopeName}:${service.name}`) return;
    setBusy(true);setActionError('');setActionMessage('');
    try {await onAction({scope:scopeName,operation,name:service.name,expected_description:service.description,expected_fragment_path:service.fragment_path ?? '',confirmation});setSelected(null);setConfirmation('');setActionMessage(`${operation} requested for ${service.name}.`);}
    catch {setActionError('Service action was denied or the unit changed.');}
    finally {setBusy(false);}
  };
  if (scope.status !== 'available') return <section className="panel"><h2>{title}</h2><p className="empty">{scope.status === 'permission_denied' ? 'Permission denied' : 'Unavailable'} — systemd could not provide this scope.</p></section>;
  return <section className="panel"><div className="panel-heading"><div><h2>{title}</h2><p>{scope.running} running · {scope.failed} failed · {scope.services.length} total</p></div><span className="count">{visible.length} shown</span></div>
    <div className="filters"><label>Search services<input type="search" value={query} onChange={(event) => setQuery(event.target.value)} placeholder="Name or description" /></label><label>State<select value={state} onChange={(event) => setState(event.target.value)}><option value="all">All states</option><option value="active">Active</option><option value="inactive">Inactive</option><option value="failed">Failed</option></select></label></div>
    {actionError && <p role="alert" className="error">{actionError}</p>}{actionMessage && <p role="status">{actionMessage}</p>}
    {visible.length === 0 ? <p className="empty">No services match these filters.</p> : <div className="table-wrap"><table><thead><tr><th>Service</th><th>Description</th><th>State</th><th>Substate</th><th>Unit file</th><th>Uptime</th>{onAction && <th>Action</th>}</tr></thead><tbody>{visible.map((service) => <tr key={service.name}><td className="mono strong">{service.name}</td><td>{service.description || 'Unavailable'}</td><td><span className={`badge ${service.active_state === 'active' ? 'safe' : service.active_state === 'failed' ? 'warn' : ''}`}>{service.active_state}</span></td><td>{service.sub_state}</td><td>{service.unit_file_state}</td><td>{service.uptime_seconds===null||service.uptime_seconds===undefined?'Unavailable':`${service.uptime_seconds} s`}</td>{onAction && <td>{allowedTargets.includes(`${scopeName}:${service.name}`) && service.fragment_path && (service.active_state==='active'||service.active_state==='inactive') ? service.active_state==='active' ? <div className="filters"><button className="button secondary" aria-label={`Stop ${service.name}`} onClick={()=>choose(service,'stop')}>Stop</button><button className="button secondary" aria-label={`Restart ${service.name}`} onClick={()=>choose(service,'restart')}>Restart</button></div> : <button className="button secondary" aria-label={`Start ${service.name}`} onClick={()=>choose(service,'start')}>Start</button> : <span className="subtle">Unavailable</span>}</td>}</tr>)}</tbody></table></div>}
    {selected && <div className="dialog-backdrop"><div className="panel confirm-dialog" role="alertdialog" aria-modal="true" aria-labelledby="service-action-title"><h2 id="service-action-title">{selected.operation} {selected.service.name}?</h2><p>Systemd {scopeName} service. Existing operating-system authorization applies.</p><label htmlFor={`service-confirm-${scopeName}`}>Type {selected.operation.toUpperCase()} {scopeName}:{selected.service.name} to confirm</label><input id={`service-confirm-${scopeName}`} value={confirmation} onChange={(event)=>setConfirmation(event.target.value)} /><div className="filters"><button className="button secondary" disabled={busy} onClick={()=>{setSelected(null);setConfirmation('');}}>Cancel</button><button className="button primary" disabled={busy || confirmation!==`${selected.operation.toUpperCase()} ${scopeName}:${selected.service.name}`} onClick={()=>void run()}>Confirm service action</button></div></div></div>}
  </section>;
}

export default function ServicePanel({ snapshot, allowedTargets=[], onAction }: { snapshot: ServiceSnapshot; allowedTargets?:string[]; onAction?:(request:ServiceActionRequest)=>Promise<void> }) {
  return <><ScopePanel title="System services" scope={snapshot.system} scopeName="system" allowedTargets={allowedTargets} onAction={onAction} /><ScopePanel title="User services" scope={snapshot.user} scopeName="user" allowedTargets={allowedTargets} onAction={onAction} /></>;
}
