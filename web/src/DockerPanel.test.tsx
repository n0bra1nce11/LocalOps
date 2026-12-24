import { renderToStaticMarkup } from 'react-dom/server';
import { expect, it } from 'vitest';
import DockerPanel, { filterContainers, type DockerSnapshot } from './DockerPanel';

const snapshot: DockerSnapshot = { timestamp:'2026-12-24T00:00:00Z', status:'available', running:1, containers:[
  { id:'1234567890abcdef',name:'web',image:'web:latest',created_at:'2026-12-24T00:00:00Z',state:'running',health:'healthy',compose_project:'demo',ports:[{container_port:80,host_port:8080,host_ip:'127.0.0.1',protocol:'tcp'}] },
  { id:'abc',name:'db',image:'postgres',created_at:'',state:'exited',health:null,compose_project:'demo',ports:[] },
],networks_status:'available',networks:[{id:'net',name:'bridge',driver:'bridge'}],volumes_status:'available',volumes:[{name:'data',driver:'local'}] };

it('filters container state and name', () => {
  expect(filterContainers(snapshot.containers,'web','all').map((c)=>c.name)).toEqual(['web']);
  expect(filterContainers(snapshot.containers,'','exited').map((c)=>c.name)).toEqual(['db']);
});

it('shows actual Docker inventory and denial state', () => {
  const html=renderToStaticMarkup(<DockerPanel snapshot={snapshot}/>);
  expect(html).toContain('web:latest');
  expect(html).toContain('127.0.0.1:8080');
  expect(html).toContain('bridge');
  expect(html).toContain('data');
  expect(renderToStaticMarkup(<DockerPanel snapshot={{...snapshot,status:'permission_denied',containers:[]}}/>)).toContain('Permission denied');
});
