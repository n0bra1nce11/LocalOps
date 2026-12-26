import { renderToStaticMarkup } from "react-dom/server";
import { expect, it } from "vitest";
import ActivityPanel, {
  filterEvents,
  sortEvents,
  type AuditEvent,
} from "./ActivityPanel";

const events: AuditEvent[] = [
  { at: "2026-12-24T00:00:00Z", type: "startup", module: "app", outcome: "ok" },
  {
    at: "2026-12-24T01:00:00Z",
    type: "module_error",
    module: "docker",
    outcome: "unavailable",
  },
];

it("filters local activity by module and type", () => {
  expect(filterEvents(events, "docker").map((event) => event.type)).toEqual([
    "module_error",
  ]);
});

it("sorts audit events by time and module", () => {
  expect(sortEvents(events, "newest").map((event) => event.module)).toEqual([
    "docker",
    "app",
  ]);
  expect(sortEvents(events, "oldest").map((event) => event.module)).toEqual([
    "app",
    "docker",
  ]);
  expect(
    sortEvents([...events].reverse(), "module").map((event) => event.module),
  ).toEqual(["app", "docker"]);
  expect(events[0].module).toBe("app");
  expect(renderToStaticMarkup(<ActivityPanel events={events} />)).toContain(
    "Sort activity",
  );
});

it("renders audit outcomes without inventing details", () => {
  const html = renderToStaticMarkup(<ActivityPanel events={events} />);
  expect(html).toContain("module_error");
  expect(html).toContain("unavailable");
});
