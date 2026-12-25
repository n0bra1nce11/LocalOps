// @vitest-environment jsdom
import { cleanup, fireEvent, render, screen } from '@testing-library/react';
import { renderToStaticMarkup } from 'react-dom/server';
import { afterEach, expect, it } from 'vitest';
import DockerPanel, { filterContainers, sortContainers, type DockerSnapshot } from './DockerPanel';

afterEach(cleanup);

const snapshot: DockerSnapshot = { timestamp:'2026-12-24T00:00:00Z', status:'available', running:1, containers:[
  { id:'1234567890abcdef',name:'web',image:'web:latest',created_at:'2026-12-24T00:00:00Z',state:'running',health:'healthy',compose_project:'demo',ports:[{container_port:80,host_port:8080,host_ip:'127.0.0.1',protocol:'tcp'}] },
  { id:'abc',name:'db',image:'postgres',created_at:'',state:'exited',health:null,compose_project:'demo',ports:[] },
],networks_status:'available',networks:[{id:'net',name:'bridge',driver:'bridge'}],volumes_status:'available',volumes:[{name:'data',driver:'local'}] };

it('filters container state and name', () => {
  expect(filterContainers(snapshot.containers,'web','all').map((c)=>c.name)).toEqual(['web']);
  expect(filterContainers(snapshot.containers,'','exited').map((c)=>c.name)).toEqual(['db']);
});

it('sorts containers without changing the source inventory', () => {
  expect(sortContainers(snapshot.containers, 'name').map((c) => c.name)).toEqual(['db', 'web']);
  expect(sortContainers(snapshot.containers, 'state').map((c) => c.name)).toEqual(['db', 'web']);
  expect(sortContainers(snapshot.containers, 'created').map((c) => c.name)).toEqual(['web', 'db']);
  expect(snapshot.containers.map((c) => c.name)).toEqual(['web', 'db']);
  expect(renderToStaticMarkup(<DockerPanel snapshot={snapshot} />)).toContain('Sort containers');
});

it('reorders visible rows when the sort control changes', () => {
  render(<DockerPanel snapshot={snapshot} />);
  expect(screen.getAllByRole('row')[1].textContent).toContain('db');
  fireEvent.change(screen.getByLabelText('Sort containers'), { target: { value: 'created' } });
  expect(screen.getAllByRole('row')[1].textContent).toContain('web');
});

it('shows actual Docker inventory and denial state', () => {
  const html=renderToStaticMarkup(<DockerPanel snapshot={snapshot}/>);
  expect(html).toContain('web:latest');
  expect(html).toContain('127.0.0.1:8080');
  expect(html).toContain('bridge');
  expect(html).toContain('data');
  expect(renderToStaticMarkup(<DockerPanel snapshot={{...snapshot,status:'permission_denied',containers:[]}}/>)).toContain('Permission denied');
});
