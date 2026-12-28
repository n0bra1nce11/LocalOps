import { useMemo, useState } from "react";
import { Pane } from "./ui";

export type AuditEvent = {
  at: string;
  type: string;
  module: string;
  outcome: string;
  target?: string;
};

export function filterEvents(
  events: AuditEvent[],
  query: string,
): AuditEvent[] {
  const term = query.trim().toLowerCase();
  return !term
    ? events
    : events.filter((event) =>
        [event.type, event.module, event.outcome, event.target ?? ""].some(
          (value) => value.toLowerCase().includes(term),
        ),
      );
}

export function outcomeBadge(outcome: string): string {
  if (["ok", "requested", "available"].includes(outcome)) return "safe";
  return ["failed", "denied"].includes(outcome) ? "bad" : "warn";
}

export type ActivitySort = "newest" | "oldest" | "module";
export function sortEvents(
  events: AuditEvent[],
  sort: ActivitySort,
): AuditEvent[] {
  return [...events].sort((a, b) => {
    if (sort === "module")
      return (
        a.module.localeCompare(b.module) ||
        (Date.parse(b.at) || 0) - (Date.parse(a.at) || 0)
      );
    const delta = (Date.parse(b.at) || 0) - (Date.parse(a.at) || 0);
    return sort === "newest" ? delta : -delta;
  });
}

export default function ActivityPanel({ events }: { events: AuditEvent[] }) {
  const [query, setQuery] = useState("");
  const [sort, setSort] = useState<ActivitySort>("newest");
  const visible = useMemo(
    () => sortEvents(filterEvents(events, query), sort),
    [events, query, sort],
  );
  return (
    <Pane
      title="Application activity"
      tone="cyan"
      meta={
        <>
          <span>{visible.length} shown</span>
        </>
      }
      description={<>Local audit events recorded by LocalOps.</>}
    >
      <div className="filters">
        <label>
          Search activity
          <input
            type="search"
            value={query}
            onChange={(event) => setQuery(event.target.value)}
            placeholder="Module, type, outcome"
          />
        </label>
        <label>
          Sort activity
          <select
            value={sort}
            onChange={(event) => setSort(event.target.value as ActivitySort)}
          >
            <option value="newest">Newest first</option>
            <option value="oldest">Oldest first</option>
            <option value="module">Module</option>
          </select>
        </label>
      </div>
      {visible.length === 0 ? (
        <p className="empty">No activity matches this search.</p>
      ) : (
        <div className="table-wrap" tabIndex={0}>
          <table>
            <thead>
              <tr>
                <th>Time</th>
                <th>Type</th>
                <th>Module</th>
                <th>Outcome</th>
                <th>Target</th>
              </tr>
            </thead>
            <tbody>
              {visible.map((event, index) => (
                <tr key={`${event.at}-${event.type}-${index}`}>
                  <td className="muted">
                    {new Date(event.at).toLocaleString()}
                  </td>
                  <td className="strong">{event.type}</td>
                  <td>{event.module}</td>
                  <td>
                    <span className={`badge ${outcomeBadge(event.outcome)}`}>
                      {event.outcome}
                    </span>
                  </td>
                  <td className="mono">{event.target || "—"}</td>
                </tr>
              ))}
            </tbody>
          </table>
        </div>
      )}
    </Pane>
  );
}
