import { renderToStaticMarkup } from "react-dom/server";
import { expect, it } from "vitest";
import StoragePanel, {
  filterMounts,
  sortMounts,
  type Mount,
} from "./StoragePanel";

const mounts: Mount[] = [
  {
    source: "/dev/sda1",
    filesystem: "ext4",
    mount_point: "/",
    status: "available",
    usage: {
      total_bytes: 1000,
      used_bytes: 400,
      available_bytes: 500,
      percent: 40,
    },
    io: { reads: 2, read_bytes: 2048, writes: 3, write_bytes: 3072 },
  },
  {
    source: "/dev/sdb1",
    filesystem: "ext4",
    mount_point: "/mnt/data",
    status: "unavailable",
    usage: null,
    io: null,
  },
];

it("filters mounts by source and path", () => {
  expect(filterMounts(mounts, "sdb1").map((m) => m.mount_point)).toEqual([
    "/mnt/data",
  ]);
});

it("sorts mounts by path and available usage values", () => {
  const reversed = [...mounts].reverse();
  expect(
    sortMounts(reversed, "point").map((mount) => mount.mount_point),
  ).toEqual(["/", "/mnt/data"]);
  expect(
    sortMounts(reversed, "used").map((mount) => mount.mount_point),
  ).toEqual(["/", "/mnt/data"]);
  expect(
    sortMounts(reversed, "capacity").map((mount) => mount.mount_point),
  ).toEqual(["/", "/mnt/data"]);
  expect(reversed[0].mount_point).toBe("/mnt/data");
  expect(renderToStaticMarkup(<StoragePanel mounts={mounts} />)).toContain(
    "Sort mounts",
  );
});

it("shows unavailable usage instead of zero", () => {
  const html = renderToStaticMarkup(<StoragePanel mounts={mounts} />);
  expect(html).toContain("Unavailable");
  expect(html).toContain("/mnt/data");
  expect(html).toContain("40%");
  expect(html).toContain("2.0 KiB");
  expect(html).toContain("3.0 KiB");
});
