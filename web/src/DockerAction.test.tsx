// @vitest-environment jsdom
import { afterEach, expect, it, vi } from "vitest";
import {
  cleanup,
  fireEvent,
  render,
  screen,
  waitFor,
} from "@testing-library/react";
import DockerPanel, { type DockerSnapshot } from "./DockerPanel";

afterEach(() => {
  cleanup();
  vi.restoreAllMocks();
});

const id = "0123456789abcdef0123456789abcdef0123456789abcdef0123456789abcdef";
const snapshot: DockerSnapshot = {
  timestamp: "2026-12-24T00:00:00Z",
  status: "available",
  running: 1,
  containers: [
    {
      id,
      name: "web",
      image: "web:latest",
      created_at: "2026-12-24T00:00:00Z",
      state: "running",
      health: null,
      compose_project: "",
      ports: [],
    },
  ],
  networks_status: "available",
  networks: [],
  volumes_status: "available",
  volumes: [],
};

it("requires typed confirmation for an allowlisted container", async () => {
  const action = vi.fn(async () => {});
  render(
    <DockerPanel snapshot={snapshot} allowedIDs={[id]} onAction={action} />,
  );
  fireEvent.click(screen.getByRole("button", { name: "Stop web" }));
  expect(
    (
      screen.getByRole("button", {
        name: "Confirm Docker action",
      }) as HTMLButtonElement
    ).disabled,
  ).toBe(true);
  fireEvent.change(screen.getByLabelText(`Type STOP ${id} to confirm`), {
    target: { value: `STOP ${id}` },
  });
  fireEvent.click(
    screen.getByRole("button", { name: "Confirm Docker action" }),
  );
  await waitFor(() => expect(action).toHaveBeenCalledOnce());
  expect(action).toHaveBeenCalledWith({
    operation: "stop",
    id,
    expected_name: "web",
    expected_image: "web:latest",
    expected_created: "2026-12-24T00:00:00Z",
    confirmation: `STOP ${id}`,
  });
});

it("keeps Docker confirmation focus inside and supports Escape", () => {
  const action = vi.fn(async () => {});
  render(
    <DockerPanel snapshot={snapshot} allowedIDs={[id]} onAction={action} />,
  );
  const trigger = screen.getByRole("button", { name: "Stop web" });
  trigger.focus();
  fireEvent.click(trigger);
  const input = screen.getByLabelText(`Type STOP ${id} to confirm`);
  expect(document.activeElement).toBe(input);
  trigger.focus();
  expect(document.activeElement).toBe(input);
  fireEvent.keyDown(input, { key: "Escape" });
  expect(screen.queryByRole("alertdialog")).toBeNull();
  expect(document.activeElement).toBe(trigger);
  expect(action).not.toHaveBeenCalled();
});

it("loads actual container resource stats on demand", async () => {
  const readStats = vi.fn(async () => ({
    id,
    cpu_percent: 12.5,
    memory_used_bytes: 52428800,
    memory_limit_bytes: 104857600,
    memory_percent: 50,
  }));
  render(<DockerPanel snapshot={snapshot} onStats={readStats} />);
  fireEvent.click(screen.getByRole("button", { name: "View stats for web" }));
  await waitFor(() => expect(readStats).toHaveBeenCalledWith(id));
  expect(await screen.findByText("12.5% CPU")).toBeTruthy();
  expect(screen.getByText("50% memory")).toBeTruthy();
});

it("loads a bounded log tail on demand and can hide it", async () => {
  const readLogs = vi.fn(async () => ({
    id,
    text: "hello\nerror\n",
    truncated: false,
  }));
  render(<DockerPanel snapshot={snapshot} onLogs={readLogs} />);
  fireEvent.click(screen.getByRole("button", { name: "View logs for web" }));
  await waitFor(() => expect(readLogs).toHaveBeenCalledWith(id));
  expect(
    await screen.findByText(
      (_, node) =>
        node?.tagName === "PRE" && node.textContent === "hello\nerror\n",
    ),
  ).toBeTruthy();
  fireEvent.click(screen.getByRole("button", { name: "Hide container logs" }));
  expect(
    screen.queryByText(
      (_, node) =>
        node?.tagName === "PRE" && node.textContent === "hello\nerror\n",
    ),
  ).toBeNull();
});

it("shows Docker storage totals only after request", async () => {
  const readStorage = vi.fn(async () => ({
    containers_bytes: 100,
    images_bytes: 200,
    volumes_bytes: 300,
    build_cache_bytes: 400,
    total_bytes: 1000,
    container_count: 2,
    image_count: 3,
    volume_count: 4,
    build_cache_count: 5,
  }));
  render(<DockerPanel snapshot={snapshot} onStorage={readStorage} />);
  expect(screen.queryByText("1,000 bytes total")).toBeNull();
  fireEvent.click(
    screen.getByRole("button", { name: "View Docker storage usage" }),
  );
  await waitFor(() => expect(readStorage).toHaveBeenCalledOnce());
  expect(await screen.findByText("1,000 bytes total")).toBeTruthy();
});
