// @vitest-environment jsdom
import { afterEach, expect, it, vi } from 'vitest';
import { cleanup, fireEvent, render, screen, waitFor } from '@testing-library/react';
import DockerPanel, { type DockerSnapshot } from './DockerPanel';

afterEach(() => { cleanup(); vi.restoreAllMocks(); });

const id='0123456789abcdef0123456789abcdef0123456789abcdef0123456789abcdef';
const snapshot:DockerSnapshot={timestamp:'2026-12-24T00:00:00Z',status:'available',running:1,containers:[{id,name:'web',image:'web:latest',created_at:'2026-12-24T00:00:00Z',state:'running',health:null,compose_project:'',ports:[]}],networks_status:'available',networks:[],volumes_status:'available',volumes:[]};

it('requires typed confirmation for an allowlisted container',async()=>{
  const action=vi.fn(async()=>{});
  render(<DockerPanel snapshot={snapshot} allowedIDs={[id]} onAction={action}/>);
  fireEvent.click(screen.getByRole('button',{name:'Stop web'}));
  expect((screen.getByRole('button',{name:'Confirm Docker action'}) as HTMLButtonElement).disabled).toBe(true);
  fireEvent.change(screen.getByLabelText(`Type STOP ${id} to confirm`),{target:{value:`STOP ${id}`}});
  fireEvent.click(screen.getByRole('button',{name:'Confirm Docker action'}));
  await waitFor(()=>expect(action).toHaveBeenCalledOnce());
  expect(action).toHaveBeenCalledWith({operation:'stop',id,expected_name:'web',expected_image:'web:latest',expected_created:'2026-12-24T00:00:00Z',confirmation:`STOP ${id}`});
});
