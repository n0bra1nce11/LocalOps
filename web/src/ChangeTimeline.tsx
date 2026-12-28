import { useMemo, useState } from "react";
import { Pane } from "./ui";
export type ChangeEvent = {
  at: string;
  type: string;
  module: string;
  outcome: string;
  target?: string;
};
const destinations: Record<string, string> = {
  ports: "Ports",
  services: "Services",
  docker: "Docker",
};
export default function ChangeTimeline({
  events,
  error,
  onNavigate,
}: {
  events: ChangeEvent[];
  error?: string;
  onNavigate: (page: string) => void;
}) {
  const [module, setModule] = useState("all");
  const visible = useMemo(
    () =>
      events
        .filter((event) => module === "all" || event.module === module)
        .slice(0, 30),
    [events, module],
  );
  return (
    <Pane
      title="What changed?"
      description="Events near a resource spike are observations. Their timing does not prove cause."
      meta={<span>{visible.length} shown</span>}
    >
      {error && <p role="alert">{error}</p>}
      <label>
        Filter changes{" "}
        <select
          value={module}
          onChange={(event) => setModule(event.target.value)}
        >
          <option value="all">All</option>
          <option value="ports">Ports</option>
          <option value="services">Services</option>
          <option value="docker">Docker</option>
        </select>
      </label>
      {visible.length === 0 ? (
        <p>No local changes in this time window.</p>
      ) : (
        <ul className="lines">
          {visible.map((event, index) => (
            <li key={`${event.at}/${event.type}/${event.target}/${index}`}>
              <time dateTime={event.at}>
                {new Date(event.at).toLocaleString()}
              </time>{" "}
              · {event.outcome} ·{" "}
              <strong>{event.target || event.module}</strong>
              {destinations[event.module] && (
                <button
                  className="link"
                  onClick={() => onNavigate(destinations[event.module])}
                  aria-label={`Open ${destinations[event.module]}`}
                >
                  Open {destinations[event.module]}
                </button>
              )}
            </li>
          ))}
        </ul>
      )}
    </Pane>
  );
}
