// @vitest-environment jsdom
import { renderToStaticMarkup } from "react-dom/server";
import { expect, it, vi } from "vitest";
import { cleanup, fireEvent, render, screen } from "@testing-library/react";
import OverviewStats from "./OverviewStats";

it("shows actual counts and unavailable integrations distinctly", () => {
  const html = renderToStaticMarkup(
    <OverviewStats
      docker={{ status: "available", running: 3 }}
      services={{
        system: { status: "available", running: 10, failed: 1 },
        user: { status: "unavailable", running: 0, failed: 0 },
      }}
      rootUsage={{ used_bytes: 50, total_bytes: 100, percent: 50 }}
      go={vi.fn()}
    />,
  );
  expect(html).toContain("Running containers");
  expect(html).toContain("3");
  expect(html).toContain("10");
  expect(html).toContain("Partial service data");
  expect(html).toContain("50%");
  const unavailable = renderToStaticMarkup(
    <OverviewStats
      docker={{ status: "permission_denied", running: 0 }}
      services={null}
      rootUsage={null}
      go={vi.fn()}
    />,
  );
  expect(unavailable).toContain("Permission denied");
  expect(unavailable).toContain("Unavailable");
});

it("opens the corresponding detailed module", () => {
  const go = vi.fn();
  render(
    <OverviewStats docker={null} services={null} rootUsage={null} go={go} />,
  );
  fireEvent.click(screen.getByRole("button", { name: /Root storage used/ }));
  expect(go).toHaveBeenCalledWith("Storage");
  cleanup();
});

it("names failed services and links to them", () => {
  const go = vi.fn();
  const scope = { status: "available", running: 1, failed: 1 };
  render(
    <OverviewStats
      docker={null}
      services={{
        system: {
          ...scope,
          services: [{ name: "backup.service", active_state: "failed" }],
        },
        user: { status: "available", running: 0, failed: 0 },
      }}
      rootUsage={null}
      go={go}
    />,
  );
  fireEvent.click(
    screen.getByRole("button", { name: /backup.service failed/ }),
  );
  expect(go).toHaveBeenCalledWith("Services");
  cleanup();
});
