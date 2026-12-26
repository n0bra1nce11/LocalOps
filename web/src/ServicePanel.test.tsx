import { renderToStaticMarkup } from "react-dom/server";
import { expect, it } from "vitest";
import ServicePanel, {
  filterServices,
  sortServices,
  type ServiceSnapshot,
} from "./ServicePanel";

const snapshot: ServiceSnapshot = {
  timestamp: "2026-12-24T00:00:00Z",
  system: {
    status: "available",
    running: 1,
    failed: 1,
    services: [
      {
        name: "alpha.service",
        description: "Alpha",
        active_state: "active",
        sub_state: "running",
        unit_file_state: "enabled",
        uptime_seconds: 90,
      },
      {
        name: "failed.service",
        description: "Failed unit",
        active_state: "failed",
        sub_state: "failed",
        unit_file_state: "disabled",
      },
    ],
  },
  user: { status: "permission_denied", running: 0, failed: 0, services: [] },
};

it("filters service inventory", () => {
  expect(
    filterServices(snapshot.system.services, "failed", "all").map(
      (s) => s.name,
    ),
  ).toEqual(["failed.service"]);
  expect(
    filterServices(snapshot.system.services, "", "failed").map((s) => s.name),
  ).toEqual(["failed.service"]);
});

it("sorts service rows by name, state and uptime", () => {
  const reversed = [...snapshot.system.services].reverse();
  expect(sortServices(reversed, "name").map((service) => service.name)).toEqual(
    ["alpha.service", "failed.service"],
  );
  expect(
    sortServices(reversed, "state").map((service) => service.name),
  ).toEqual(["alpha.service", "failed.service"]);
  expect(
    sortServices(reversed, "uptime").map((service) => service.name),
  ).toEqual(["alpha.service", "failed.service"]);
  expect(reversed[0].name).toBe("failed.service");
  expect(renderToStaticMarkup(<ServicePanel snapshot={snapshot} />)).toContain(
    "Sort services",
  );
});

it("shows actual scope status and failed units", () => {
  const html = renderToStaticMarkup(<ServicePanel snapshot={snapshot} />);
  expect(html).toContain("alpha.service");
  expect(html).toContain("failed.service");
  expect(html).toContain("Permission denied");
  expect(html).toContain("1 failed");
  expect(html).toContain("90 s");
  expect(html).toContain("Unavailable");
});
