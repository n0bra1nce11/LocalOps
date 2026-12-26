// @vitest-environment jsdom
import { afterEach, expect, it, vi } from "vitest";
import {
  cleanup,
  fireEvent,
  render,
  screen,
  waitFor,
} from "@testing-library/react";
import PartitionPanel from "./PartitionPanel";

afterEach(() => {
  cleanup();
  vi.restoreAllMocks();
});

it("loads real partition records on request and distinguishes zero from unavailable", async () => {
  const load = vi.fn(async () => [
    {
      name: "sda1",
      device: "/dev/sda1",
      number: 1,
      major_minor: "8:1",
      size_bytes: 0,
    },
    {
      name: "sdb1",
      device: "/dev/sdb1",
      number: 1,
      major_minor: "8:17",
      size_bytes: null,
    },
  ]);
  render(<PartitionPanel onLoad={load} />);
  expect(load).not.toHaveBeenCalled();
  fireEvent.click(
    screen.getByRole("button", { name: "Load partition inventory" }),
  );
  await waitFor(() => expect(load).toHaveBeenCalledOnce());
  expect(screen.getByRole("row", { name: /sda1/ }).textContent).toContain(
    "0 B",
  );
  expect(screen.getByRole("row", { name: /sdb1/ }).textContent).toContain(
    "Unavailable",
  );
  fireEvent.change(
    screen.getByRole("searchbox", { name: "Search partitions" }),
    { target: { value: "sdb" } },
  );
  expect(screen.getAllByRole("row")).toHaveLength(2);
});
