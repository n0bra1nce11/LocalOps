import { renderToStaticMarkup } from 'react-dom/server';
import { describe, expect, it } from 'vitest';
import { filterSockets, formatBytes, SystemPanel, type SystemSnapshot, type Socket } from './components';

const snapshot: SystemSnapshot = {
  timestamp: '2026-12-24T00:00:00Z', hostname: 'kali', os: 'Kali GNU/Linux Rolling', kernel: '7.1-test',
  uptime_seconds: 3600, cpu_percent: null, load_1: 0.1, load_5: 0.2, load_15: 0.3,
  memory_total_bytes: 1024 * 1024 * 1024, memory_available_bytes: 512 * 1024 * 1024,
  memory_cached_bytes: 128 * 1024 * 1024, swap_total_bytes: 0, swap_used_bytes: 0,
};

describe('system presentation', () => {
  it('distinguishes unavailable CPU from zero swap', () => {
    const html = renderToStaticMarkup(<SystemPanel snapshot={snapshot} />);
    expect(html).toContain('Unavailable');
    expect(html).toContain('0%');
    expect(html).toContain('Kali GNU/Linux Rolling');
  });

  it('formats binary bytes without hiding zero', () => {
    expect(formatBytes(0)).toBe('0 B');
    expect(formatBytes(1024 * 1024 * 1024)).toBe('1.0 GiB');
  });
});

describe('socket filtering', () => {
  const sockets: Socket[] = [
    { port: 9876, protocol: 'tcp', state: 'LISTEN', address: '127.0.0.1', family: 'ipv4', binding: 'loopback', pid: 42, process_name: 'localops' },
    { port: 53, protocol: 'udp', state: 'UNCONN', address: '0.0.0.0', family: 'ipv4', binding: 'non_loopback', pid: null, process_name: null },
  ];

  it('matches process names and binding filters', () => {
    expect(filterSockets(sockets, 'localops', 'all').map((s) => s.port)).toEqual([9876]);
    expect(filterSockets(sockets, '', 'non_loopback').map((s) => s.port)).toEqual([53]);
  });
});
