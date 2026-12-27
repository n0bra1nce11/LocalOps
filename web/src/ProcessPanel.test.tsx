import { renderToStaticMarkup } from "react-dom/server";
import { expect, it } from "vitest";
import ProcessPanel, { filterProcesses, type Process } from "./ProcessPanel";

const items: Process[] = [
  {
    pid: 42,
    ppid: 1,
    name: "dev server",
    uid: 1000,
    owner: "student",
    state: "running",
    start_time: "2026-12-24T00:00:00Z",
    cpu_percent: null,
    memory_bytes: 1024,
    memory_percent: 1,
  },
  {
    pid: 7,
    ppid: 1,
    name: "daemon",
    uid: 0,
    owner: "root",
    state: "sleeping",
    start_time: "2026-12-23T00:00:00Z",
    cpu_percent: 4,
    memory_bytes: 2048,
    memory_percent: 2,
  },
];

it("filters by process name and owner", () => {
  expect(filterProcesses(items, "student").map((p) => p.pid)).toEqual([42]);
  expect(filterProcesses(items, "daemon").map((p) => p.pid)).toEqual([7]);
});

it("shows unavailable CPU separately from zero memory", () => {
  const html = renderToStaticMarkup(<ProcessPanel processes={items} />);
  expect(html).toContain("Unavailable");
  expect(html).toContain("dev server");
  expect(html).toContain("student");
});

it("shows the parent PID supplied by the process inventory", () => {
  const html = renderToStaticMarkup(
    <ProcessPanel processes={[{ ...items[0], ppid: 31415 }]} />,
  );
  expect(html).toContain("Parent 31415");
});
