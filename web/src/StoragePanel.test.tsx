import { renderToStaticMarkup } from 'react-dom/server';
import { expect, it } from 'vitest';
import StoragePanel, { filterMounts, type Mount } from './StoragePanel';

const mounts: Mount[] = [
  { source: '/dev/sda1', filesystem: 'ext4', mount_point: '/', status: 'available', usage: { total_bytes: 1000, used_bytes: 400, available_bytes: 500, percent: 40 }, io: { reads: 2, read_bytes: 2048, writes: 3, write_bytes: 3072 } },
  { source: '/dev/sdb1', filesystem: 'ext4', mount_point: '/mnt/data', status: 'unavailable', usage: null, io: null },
];

it('filters mounts by source and path', () => {
  expect(filterMounts(mounts, 'sdb1').map((m) => m.mount_point)).toEqual(['/mnt/data']);
});

it('shows unavailable usage instead of zero', () => {
  const html = renderToStaticMarkup(<StoragePanel mounts={mounts} />);
  expect(html).toContain('Unavailable');
  expect(html).toContain('/mnt/data');
  expect(html).toContain('40%');
  expect(html).toContain('2.0 KiB');
  expect(html).toContain('3.0 KiB');
});
