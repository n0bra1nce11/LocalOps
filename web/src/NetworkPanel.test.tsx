import { renderToStaticMarkup } from "react-dom/server";
import { expect, it } from "vitest";
import NetworkPanel, {
  filterInterfaces,
  sortInterfaces,
  type NetworkInterface,
} from "./NetworkPanel";

const items: NetworkInterface[] = [
  {
    name: "lo",
    status: "up",
    addresses: ["127.0.0.1/8"],
    counters_available: true,
    received_bytes: 1000,
    transmitted_bytes: 2000,
    download_bytes_per_second: null,
    upload_bytes_per_second: null,
  },
  {
    name: "eth0",
    status: "down",
    addresses: [],
    counters_available: false,
    received_bytes: 0,
    transmitted_bytes: 0,
    download_bytes_per_second: null,
    upload_bytes_per_second: null,
  },
];

it("filters local interfaces by name and address", () => {
  expect(filterInterfaces(items, "127.0.0.1").map((item) => item.name)).toEqual(
    ["lo"],
  );
});

it("sorts interfaces by name and available traffic counters", () => {
  expect(sortInterfaces(items, "name").map((item) => item.name)).toEqual([
    "eth0",
    "lo",
  ]);
  expect(sortInterfaces(items, "received").map((item) => item.name)).toEqual([
    "lo",
    "eth0",
  ]);
  expect(sortInterfaces(items, "transmitted").map((item) => item.name)).toEqual(
    ["lo", "eth0"],
  );
  expect(items[0].name).toBe("lo");
  expect(renderToStaticMarkup(<NetworkPanel interfaces={items} />)).toContain(
    "Sort interfaces",
  );
});

it("shows unavailable counters separately from zero", () => {
  const html = renderToStaticMarkup(<NetworkPanel interfaces={items} />);
  expect(html).toContain("Unavailable");
  expect(html).toContain("eth0");
});
