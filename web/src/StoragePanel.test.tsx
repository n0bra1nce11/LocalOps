import { renderToStaticMarkup } from 'react-dom/server';
import { expect, it } from 'vitest';
import StoragePanel, { filterMounts, type Mount } from './StoragePanel';

const mounts: Mount[] = [
  { source: '/dev/sda1', filesystem: 'ext4', mount_point: '/', status: 'available', usage: { total_bytes: 1000, used_bytes: 400, available_bytes: 500, percent: 40 } },
  { source: '/dev/sdb1', filesystem: 'ext4', mount_point: '/mnt/data', status: 'unavailable', usage: null },
];

it('filters mounts by source and path', () => {
  expect(filterMounts(mounts, 'sdb1').map((m) => m.mount_point)).toEqual(['/mnt/data']);
});

it('shows unavailable usage instead of zero', () => {
  const html = renderToStaticMarkup(<StoragePanel mounts={mounts} />);
  expect(html).toContain('Unavailable');
  expect(html).toContain('/mnt/data');
  expect(html).toContain('40%');
});
