import { useMemo, useState } from 'react';

export type Container = { id:string; name:string; image:string; created_at:string; state:string; health:string|null; compose_project:string; ports:{container_port:number;host_port:number;host_ip:string;protocol:string}[] };
export type DockerSnapshot = { timestamp:string; status:'available'|'unavailable'|'permission_denied'; containers:Container[]; running:number; networks_status:string; networks:{id:string;name:string;driver:string}[]; volumes_status:string; volumes:{name:string;driver:string}[] };

export function filterContainers(containers:Container[],query:string,state:string):Container[] {
  const term=query.trim().toLowerCase();
  return containers.filter((item)=>(state==='all'||item.state===state)&&(!term||[item.name,item.image,item.compose_project,item.id].some((value)=>value.toLowerCase().includes(term))));
}

export default function DockerPanel({snapshot}:{snapshot:DockerSnapshot}) {
  const [query,setQuery]=useState('');
  const [state,setState]=useState('all');
  const visible=useMemo(()=>filterContainers(snapshot.containers,query,state),[snapshot.containers,query,state]);
  if(snapshot.status!=='available') return <section className="panel empty-state"><h2>Docker {snapshot.status==='permission_denied'?'Permission denied':'Unavailable'}</h2><p>Docker access requires existing local socket permissions. LocalOps does not change them.</p></section>;
  return <><section className="panel"><div className="panel-heading"><div><h2>Containers</h2><p>{snapshot.running} running · {snapshot.containers.length} total</p></div><span className="count">{visible.length} shown</span></div>
    <div className="filters"><label>Search containers<input type="search" value={query} onChange={(event)=>setQuery(event.target.value)} placeholder="Name, image, project, ID" /></label><label>State<select value={state} onChange={(event)=>setState(event.target.value)}><option value="all">All states</option><option value="running">Running</option><option value="exited">Exited</option><option value="created">Created</option></select></label></div>
    {visible.length===0?<p className="empty">No containers match these filters.</p>:<div className="table-wrap"><table><thead><tr><th>Name / ID</th><th>Image</th><th>State</th><th>Health</th><th>Compose project</th><th>Published ports</th></tr></thead><tbody>{visible.map((item)=><tr key={item.id}><td><strong>{item.name||'Unnamed'}</strong><small className="subtle mono">{item.id.slice(0,12)}</small></td><td>{item.image}</td><td><span className={`badge ${item.state==='running'?'safe':''}`}>{item.state}</span></td><td>{item.health??'Unavailable'}</td><td>{item.compose_project||'—'}</td><td>{item.ports.filter((port)=>port.host_port>0).map((port,index)=><div key={index} className="mono">{port.host_ip||'*'}:{port.host_port} → {port.container_port}/{port.protocol}</div>)}</td></tr>)}</tbody></table></div>}
  </section><div className="overview-grid"><section className="panel"><h2>Networks</h2>{snapshot.networks_status==='available'?snapshot.networks.length?<ul className="summary-list">{snapshot.networks.map((item)=><li key={item.id}><span>{item.name}</span><strong>{item.driver}</strong></li>)}</ul>:<p className="empty">No Docker networks.</p>:<p className="empty">{snapshot.networks_status==='permission_denied'?'Permission denied':'Unavailable'}</p>}</section><section className="panel"><h2>Volumes</h2>{snapshot.volumes_status==='available'?snapshot.volumes.length?<ul className="summary-list">{snapshot.volumes.map((item)=><li key={item.name}><span>{item.name}</span><strong>{item.driver}</strong></li>)}</ul>:<p className="empty">No Docker volumes.</p>:<p className="empty">{snapshot.volumes_status==='permission_denied'?'Permission denied':'Unavailable'}</p>}</section></div></>;
}
