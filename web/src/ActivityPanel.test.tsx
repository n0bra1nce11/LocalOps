import { renderToStaticMarkup } from 'react-dom/server';
import { expect, it } from 'vitest';
import ActivityPanel, { filterEvents, type AuditEvent } from './ActivityPanel';

const events: AuditEvent[] = [
  { at: '2026-12-24T00:00:00Z', type: 'startup', module: 'app', outcome: 'ok' },
  { at: '2026-12-24T01:00:00Z', type: 'module_error', module: 'docker', outcome: 'unavailable' },
];

it('filters local activity by module and type', () => {
  expect(filterEvents(events, 'docker').map((event) => event.type)).toEqual(['module_error']);
});

it('renders audit outcomes without inventing details', () => {
  const html = renderToStaticMarkup(<ActivityPanel events={events} />);
  expect(html).toContain('module_error');
  expect(html).toContain('unavailable');
});
