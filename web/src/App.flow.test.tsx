// @vitest-environment jsdom
import { afterEach, expect, it, vi } from 'vitest';
import { cleanup, fireEvent, render, screen, waitFor } from '@testing-library/react';
import App from './App';

afterEach(() => { cleanup(); vi.restoreAllMocks(); });

it('shows authenticated real process data on the Processes page', async () => {
  vi.stubGlobal('fetch', vi.fn(async (input: string) => {
    if (input.endsWith('/session')) return new Response(JSON.stringify({ csrf: 'test-csrf' }), { status: 200 });
    if (input.endsWith('/system')) return new Response(JSON.stringify({ timestamp: new Date().toISOString(), hostname: 'kali', os: 'Kali', kernel: 'test', uptime_seconds: 60, cpu_percent: null, load_1: 0, load_5: 0, load_15: 0, memory_total_bytes: 1024, memory_available_bytes: 512, memory_cached_bytes: 0, swap_total_bytes: 0, swap_used_bytes: 0 }), { status: 200 });
    if (input.endsWith('/ports')) return new Response('[]', { status: 200 });
    if (input.endsWith('/processes')) return new Response(JSON.stringify([{ pid: 42, ppid: 1, name: 'dev server', uid: 1000, owner: 'student', state: 'running', start_time: '2026-12-24T00:00:00Z', cpu_percent: null, memory_bytes: 1024, memory_percent: 1 }]), { status: 200 });
    return new Response('', { status: 404 });
  }));
  render(<App />);
  const processNav = await screen.findByRole('button', { name: 'Processes' });
  fireEvent.click(processNav);
  await waitFor(() => expect(screen.getByText('dev server')).toBeTruthy());
  expect(screen.queryByText('Processes is unavailable')).toBeNull();
});
