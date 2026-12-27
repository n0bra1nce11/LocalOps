// @vitest-environment jsdom
import { afterEach, expect, it, vi } from "vitest";
import {
  cleanup,
  fireEvent,
  render,
  screen,
  waitFor,
} from "@testing-library/react";
import App from "./App";

afterEach(() => {
  cleanup();
  vi.restoreAllMocks();
});

it("shows the active collection interval instead of a fixed refresh claim", async () => {
  vi.stubGlobal(
    "fetch",
    vi.fn(async (input: string) => {
      if (input.endsWith("/session"))
        return new Response(JSON.stringify({ csrf: "test-csrf" }), {
          status: 200,
        });
      if (input.endsWith("/settings"))
        return new Response(
          JSON.stringify({
            active: { collection_interval: "5s" },
            saved: { collection_interval: "5s" },
            restart_required: false,
          }),
          { status: 200 },
        );
      return new Response("", { status: 503 });
    }),
  );
  render(<App />);
  expect(await screen.findByText("Collection interval: 5s")).toBeTruthy();
  expect(screen.queryByText("Refreshes every 2 seconds")).toBeNull();
});

it("marks collection interval unavailable when settings cannot load", async () => {
  vi.stubGlobal(
    "fetch",
    vi.fn(async (input: string) =>
      input.endsWith("/session")
        ? new Response(JSON.stringify({ csrf: "test-csrf" }), { status: 200 })
        : new Response("", { status: 503 }),
    ),
  );
  render(<App />);
  expect(
    await screen.findByText("Collection interval: unavailable"),
  ).toBeTruthy();
});

it("shows only exact Docker host-port mappings in the local socket table", async () => {
  vi.stubGlobal(
    "fetch",
    vi.fn(async (input: string) => {
      if (input.endsWith("/session"))
        return new Response(JSON.stringify({ csrf: "test-csrf" }), {
          status: 200,
        });
      if (input.endsWith("/ports"))
        return new Response(
          JSON.stringify([
            {
              port: 8080,
              protocol: "tcp",
              state: "LISTEN",
              address: "127.0.0.1",
              family: "ipv4",
              binding: "loopback",
              pid: null,
              process_name: null,
            },
          ]),
          { status: 200 },
        );
      if (input.endsWith("/docker"))
        return new Response(
          JSON.stringify({
            timestamp: "2026-12-25T00:00:00Z",
            status: "available",
            running: 1,
            containers: [
              {
                id: "0123456789abcdef",
                name: "web",
                image: "web:latest",
                created_at: "2026-12-24T00:00:00Z",
                state: "running",
                health: null,
                compose_project: "",
                ports: [
                  {
                    host_port: 8080,
                    host_ip: "127.0.0.1",
                    container_port: 80,
                    protocol: "tcp",
                  },
                ],
              },
            ],
            networks_status: "available",
            networks: [],
            volumes_status: "available",
            volumes: [],
          }),
          { status: 200 },
        );
      return new Response("", { status: 503 });
    }),
  );
  render(<App />);
  fireEvent.click(await screen.findByRole("button", { name: /^Ports$/ }));
  expect(await screen.findByText("web → 80/tcp")).toBeTruthy();
  expect(screen.getByText(/Docker snapshot \d+s old/)).toBeTruthy();
  const open = screen.getByRole("link", {
    name: "Open port 8080 as HTTP on localhost",
  });
  expect(open.getAttribute("href")).toBe("http://localhost:8080/");
  expect(open.getAttribute("rel")).toBe("noopener noreferrer");
});

it("applies saved landing page and navigation visibility", async () => {
  vi.stubGlobal(
    "fetch",
    vi.fn(async (input: string) => {
      if (input.endsWith("/session"))
        return new Response(JSON.stringify({ csrf: "test-csrf" }), {
          status: 200,
        });
      if (input.endsWith("/settings"))
        return new Response(
          JSON.stringify({
            active: {
              listen: "127.0.0.1:9876",
              collection_interval: "2s",
              history_retention: "168h",
              dashboard_landing: "Activity",
              hidden_modules: "Docker",
              disabled_modules: "Network",
            },
            saved: {
              listen: "127.0.0.1:9876",
              collection_interval: "2s",
              history_retention: "168h",
              dashboard_landing: "Activity",
              hidden_modules: "Docker",
              disabled_modules: "Network",
            },
            restart_required: false,
          }),
          { status: 200 },
        );
      return new Response("", { status: 503 });
    }),
  );
  render(<App />);
  await waitFor(() =>
    expect(screen.getByRole("heading", { name: "Activity" })).toBeTruthy(),
  );
  expect(screen.queryByRole("button", { name: "Docker" })).toBeNull();
  expect(screen.queryByRole("button", { name: "Network" })).toBeNull();
  expect(screen.getByRole("button", { name: "Settings" })).toBeTruthy();
});

it("loads saved network bandwidth history on demand", async () => {
  let calls = 0;
  vi.stubGlobal(
    "ResizeObserver",
    class {
      constructor(
        private callback: (
          entries: { contentRect: { width: number; height: number } }[],
        ) => void,
      ) {}
      observe() {
        this.callback([{ contentRect: { width: 600, height: 300 } }]);
      }
      unobserve() {}
      disconnect() {}
    },
  );
  vi.stubGlobal(
    "fetch",
    vi.fn(async (input: string) => {
      if (input.endsWith("/session"))
        return new Response(JSON.stringify({ csrf: "test-csrf" }), {
          status: 200,
        });
      if (input.endsWith("/network/history?name=eth0&limit=1000")) {
        calls++;
        return new Response(
          JSON.stringify([
            {
              at: "2026-12-24T00:00:00Z",
              name: "eth0",
              download_bytes_per_second: null,
              upload_bytes_per_second: null,
            },
            {
              at: "2026-12-24T00:01:00Z",
              name: "eth0",
              download_bytes_per_second: 100,
              upload_bytes_per_second: 50,
            },
          ]),
          { status: 200 },
        );
      }
      if (input.endsWith("/network"))
        return new Response(
          JSON.stringify([
            {
              name: "eth0",
              status: "up",
              addresses: [],
              counters_available: true,
              received_bytes: 100,
              transmitted_bytes: 50,
              download_bytes_per_second: 100,
              upload_bytes_per_second: 50,
            },
          ]),
          { status: 200 },
        );
      return new Response("", { status: 503 });
    }),
  );
  render(<App />);
  fireEvent.click(await screen.findByRole("button", { name: "Network" }));
  expect(calls).toBe(0);
  fireEvent.click(
    await screen.findByRole("button", { name: "Load bandwidth history" }),
  );
  await waitFor(() => expect(calls).toBe(1));
});

it("requests service logs only after the user opens them", async () => {
  let calls = 0;
  vi.stubGlobal(
    "fetch",
    vi.fn(async (input: string) => {
      if (input.endsWith("/session"))
        return new Response(JSON.stringify({ csrf: "test-csrf" }), {
          status: 200,
        });
      if (input.endsWith("/services/logs?scope=user&name=demo.service")) {
        calls++;
        return new Response(
          JSON.stringify({
            scope: "user",
            name: "demo.service",
            text: "hello\n",
            truncated: false,
          }),
          { status: 200 },
        );
      }
      if (input.endsWith("/services"))
        return new Response(
          JSON.stringify({
            timestamp: "2026-12-24T00:00:00Z",
            system: {
              status: "available",
              services: [],
              running: 0,
              failed: 0,
            },
            user: {
              status: "available",
              services: [
                {
                  name: "demo.service",
                  description: "Demo",
                  active_state: "active",
                  sub_state: "running",
                  unit_file_state: "enabled",
                },
              ],
              running: 1,
              failed: 0,
            },
          }),
          { status: 200 },
        );
      return new Response("", { status: 503 });
    }),
  );
  render(<App />);
  fireEvent.click(await screen.findByRole("button", { name: "Services" }));
  expect(calls).toBe(0);
  fireEvent.click(
    await screen.findByRole("button", { name: "View logs for demo.service" }),
  );
  await waitFor(() => expect(calls).toBe(1));
});

it("requests Docker storage totals on demand", async () => {
  let calls = 0;
  vi.stubGlobal(
    "fetch",
    vi.fn(async (input: string) => {
      if (input.endsWith("/session"))
        return new Response(JSON.stringify({ csrf: "test-csrf" }), {
          status: 200,
        });
      if (input.endsWith("/docker/storage")) {
        calls++;
        return new Response(
          JSON.stringify({
            containers_bytes: 100,
            images_bytes: 200,
            volumes_bytes: 300,
            build_cache_bytes: 400,
            total_bytes: 1000,
            container_count: 2,
            image_count: 3,
            volume_count: 4,
            build_cache_count: 5,
          }),
          { status: 200 },
        );
      }
      if (input.endsWith("/docker"))
        return new Response(
          JSON.stringify({
            timestamp: "2026-12-24T00:00:00Z",
            status: "available",
            running: 0,
            containers: [],
            networks_status: "available",
            networks: [],
            volumes_status: "available",
            volumes: [],
          }),
          { status: 200 },
        );
      return new Response("", { status: 503 });
    }),
  );
  render(<App />);
  fireEvent.click(await screen.findByRole("button", { name: "Docker" }));
  expect(calls).toBe(0);
  fireEvent.click(
    await screen.findByRole("button", { name: "View Docker storage usage" }),
  );
  await waitFor(() => expect(calls).toBe(1));
});

it("requests container logs only after the user opens them", async () => {
  const id = "0123456789abcdef0123456789abcdef0123456789abcdef0123456789abcdef";
  let calls = 0;
  vi.stubGlobal(
    "fetch",
    vi.fn(async (input: string) => {
      if (input.endsWith("/session"))
        return new Response(JSON.stringify({ csrf: "test-csrf" }), {
          status: 200,
        });
      if (input.endsWith("/docker/logs?id=" + id)) {
        calls++;
        return new Response(
          JSON.stringify({ id, text: "hello\n", truncated: false }),
          { status: 200 },
        );
      }
      if (input.endsWith("/docker"))
        return new Response(
          JSON.stringify({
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
          }),
          { status: 200 },
        );
      return new Response("", { status: 503 });
    }),
  );
  render(<App />);
  fireEvent.click(await screen.findByRole("button", { name: "Docker" }));
  expect(calls).toBe(0);
  fireEvent.click(
    await screen.findByRole("button", { name: "View logs for web" }),
  );
  await waitFor(() => expect(calls).toBe(1));
});

it("requests container stats only after the user opens them", async () => {
  const id = "0123456789abcdef0123456789abcdef0123456789abcdef0123456789abcdef";
  let statsCalls = 0;
  vi.stubGlobal(
    "fetch",
    vi.fn(async (input: string) => {
      if (input.endsWith("/session"))
        return new Response(JSON.stringify({ csrf: "test-csrf" }), {
          status: 200,
        });
      if (input.endsWith("/docker/stats?id=" + id)) {
        statsCalls++;
        return new Response(
          JSON.stringify({
            id,
            cpu_percent: 12.5,
            memory_used_bytes: 52428800,
            memory_limit_bytes: 104857600,
            memory_percent: 50,
          }),
          { status: 200 },
        );
      }
      if (input.endsWith("/docker"))
        return new Response(
          JSON.stringify({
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
          }),
          { status: 200 },
        );
      return new Response("", { status: 503 });
    }),
  );
  render(<App />);
  fireEvent.click(await screen.findByRole("button", { name: "Docker" }));
  expect(statsCalls).toBe(0);
  fireEvent.click(
    await screen.findByRole("button", { name: "View stats for web" }),
  );
  await waitFor(() => expect(statsCalls).toBe(1));
});

it("requests Docker start time only after explicit selection", async () => {
  const id = "0123456789abcdef0123456789abcdef0123456789abcdef0123456789abcdef";
  let detailCalls = 0;
  vi.stubGlobal(
    "fetch",
    vi.fn(async (input: string) => {
      if (input.endsWith("/session"))
        return new Response(JSON.stringify({ csrf: "test-csrf" }), {
          status: 200,
        });
      if (input.endsWith("/docker/details?id=" + id)) {
        detailCalls++;
        return new Response(
          JSON.stringify({
            id,
            state: "running",
            created_at: "2026-12-24T00:00:00Z",
            started_at: "2026-12-24T00:01:00Z",
          }),
          { status: 200 },
        );
      }
      if (input.endsWith("/docker"))
        return new Response(
          JSON.stringify({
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
          }),
          { status: 200 },
        );
      return new Response("", { status: 503 });
    }),
  );
  render(<App />);
  fireEvent.click(await screen.findByRole("button", { name: "Docker" }));
  expect(detailCalls).toBe(0);
  fireEvent.click(
    await screen.findByRole("button", { name: "View start time for web" }),
  );
  await waitFor(() => expect(detailCalls).toBe(1));
  expect(screen.getByRole("row", { name: /web/ }).textContent).toContain(
    new Date("2026-12-24T00:01:00Z").toLocaleString(),
  );
});

it("submits a confirmed service action with session CSRF", async () => {
  let called = false;
  vi.stubGlobal(
    "fetch",
    vi.fn(async (input: string, init?: RequestInit) => {
      if (input.endsWith("/session"))
        return new Response(JSON.stringify({ csrf: "test-csrf" }), {
          status: 200,
        });
      if (input.endsWith("/settings"))
        return new Response(
          JSON.stringify({
            active: {
              listen: "127.0.0.1:9876",
              collection_interval: "2s",
              history_retention: "168h",
            },
            saved: {
              listen: "127.0.0.1:9876",
              collection_interval: "2s",
              history_retention: "168h",
            },
            restart_required: false,
            active_service_lifecycle_allowlist: ["user:demo.service"],
          }),
          { status: 200 },
        );
      if (input.endsWith("/services/action")) {
        expect((init?.headers as Record<string, string>)["X-CSRF-Token"]).toBe(
          "test-csrf",
        );
        called = true;
        return new Response(null, { status: 204 });
      }
      if (input.endsWith("/services"))
        return new Response(
          JSON.stringify({
            timestamp: "2026-12-24T00:00:00Z",
            system: {
              status: "available",
              services: [],
              running: 0,
              failed: 0,
            },
            user: {
              status: "available",
              services: [
                {
                  name: "demo.service",
                  description: "Demo",
                  active_state: "active",
                  sub_state: "running",
                  unit_file_state: "enabled",
                  fragment_path: "/home/test/demo.service",
                },
              ],
              running: 1,
              failed: 0,
            },
          }),
          { status: 200 },
        );
      return new Response("", { status: 503 });
    }),
  );
  render(<App />);
  fireEvent.click(await screen.findByRole("button", { name: "Services" }));
  fireEvent.click(
    await screen.findByRole("button", { name: "Stop demo.service" }),
  );
  fireEvent.change(
    screen.getByLabelText("Type STOP user:demo.service to confirm"),
    { target: { value: "STOP user:demo.service" } },
  );
  fireEvent.click(
    screen.getByRole("button", { name: "Confirm service action" }),
  );
  await waitFor(() => expect(called).toBe(true));
  expect(
    await screen.findByText("stop requested for demo.service."),
  ).toBeTruthy();
});

it("submits a confirmed Docker action with session CSRF", async () => {
  const id = "0123456789abcdef0123456789abcdef0123456789abcdef0123456789abcdef";
  let called = false;
  vi.stubGlobal(
    "fetch",
    vi.fn(async (input: string, init?: RequestInit) => {
      if (input.endsWith("/session"))
        return new Response(JSON.stringify({ csrf: "test-csrf" }), {
          status: 200,
        });
      if (input.endsWith("/settings"))
        return new Response(
          JSON.stringify({
            active: {
              listen: "127.0.0.1:9876",
              collection_interval: "2s",
              history_retention: "168h",
            },
            saved: {
              listen: "127.0.0.1:9876",
              collection_interval: "2s",
              history_retention: "168h",
            },
            restart_required: false,
            active_docker_lifecycle_allowlist: [id],
          }),
          { status: 200 },
        );
      if (input.endsWith("/docker/action")) {
        expect((init?.headers as Record<string, string>)["X-CSRF-Token"]).toBe(
          "test-csrf",
        );
        called = true;
        return new Response(null, { status: 204 });
      }
      if (input.endsWith("/docker"))
        return new Response(
          JSON.stringify({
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
          }),
          { status: 200 },
        );
      return new Response("", { status: 503 });
    }),
  );
  render(<App />);
  fireEvent.click(await screen.findByRole("button", { name: "Docker" }));
  fireEvent.click(await screen.findByRole("button", { name: "Stop web" }));
  fireEvent.change(screen.getByLabelText(`Type STOP ${id} to confirm`), {
    target: { value: `STOP ${id}` },
  });
  fireEvent.click(
    screen.getByRole("button", { name: "Confirm Docker action" }),
  );
  await waitFor(() => expect(called).toBe(true));
  expect(await screen.findByText("stop requested for web.")).toBeTruthy();
});

it("submits a confirmed process action with the session CSRF token", async () => {
  let called = false;
  vi.stubGlobal(
    "fetch",
    vi.fn(async (input: string, init?: RequestInit) => {
      if (input.endsWith("/session"))
        return new Response(JSON.stringify({ csrf: "test-csrf" }), {
          status: 200,
        });
      if (input.endsWith("/settings"))
        return new Response(
          JSON.stringify({
            active: {
              listen: "127.0.0.1:9876",
              collection_interval: "2s",
              history_retention: "168h",
            },
            saved: {
              listen: "127.0.0.1:9876",
              collection_interval: "2s",
              history_retention: "168h",
            },
            restart_required: false,
            active_process_termination_allowlist: ["vite"],
          }),
          { status: 200 },
        );
      if (input.endsWith("/processes/terminate")) {
        expect((init?.headers as Record<string, string>)["X-CSRF-Token"]).toBe(
          "test-csrf",
        );
        called = true;
        return new Response(null, { status: 204 });
      }
      if (input.endsWith("/processes"))
        return new Response(
          JSON.stringify([
            {
              pid: 42,
              ppid: 1,
              name: "vite",
              uid: 1000,
              owner: "student",
              state: "running",
              start_time: "2026-12-24T00:00:00Z",
              start_ticks: 123,
              cpu_percent: 0,
              memory_bytes: 1024,
              memory_percent: 1,
            },
          ]),
          { status: 200 },
        );
      return new Response("", { status: 503 });
    }),
  );
  render(<App />);
  fireEvent.click(await screen.findByRole("button", { name: "Processes" }));
  fireEvent.click(
    await screen.findByRole("button", { name: "Terminate PID 42" }),
  );
  fireEvent.change(screen.getByLabelText("Type TERMINATE 42 to confirm"), {
    target: { value: "TERMINATE 42" },
  });
  fireEvent.click(screen.getByRole("button", { name: "Confirm termination" }));
  await waitFor(() => expect(called).toBe(true));
  expect(
    (await screen.findAllByText("Termination requested for PID 42.")).length,
  ).toBeGreaterThan(0);
});

it("loads protected settings and submits a CSRF-bound save", async () => {
  let saved = false;
  vi.stubGlobal(
    "fetch",
    vi.fn(async (input: string, init?: RequestInit) => {
      if (input.endsWith("/session"))
        return new Response(JSON.stringify({ csrf: "test-csrf" }), {
          status: 200,
        });
      if (input.endsWith("/settings")) {
        if (init?.method === "PUT") {
          expect((init.headers as Record<string, string>)["X-CSRF-Token"]).toBe(
            "test-csrf",
          );
          saved = true;
        }
        return new Response(
          JSON.stringify({
            active: {
              listen: "127.0.0.1:9876",
              collection_interval: "2s",
              history_retention: "168h0m0s",
            },
            saved: {
              listen: "127.0.0.1:9876",
              collection_interval: "2s",
              history_retention: "168h0m0s",
            },
            restart_required: saved,
          }),
          { status: 200 },
        );
      }
      return new Response("", { status: 503 });
    }),
  );
  render(<App />);
  fireEvent.click(await screen.findByRole("button", { name: "Settings" }));
  fireEvent.click(await screen.findByRole("button", { name: "Save settings" }));
  await waitFor(() => expect(saved).toBe(true));
});

it("keeps the signed-in view when logout fails", async () => {
  vi.stubGlobal(
    "fetch",
    vi.fn(async (input: string) => {
      if (input.endsWith("/session"))
        return new Response(JSON.stringify({ csrf: "test-csrf" }), {
          status: 200,
        });
      if (input.endsWith("/logout")) return new Response("", { status: 503 });
      return new Response("", { status: 503 });
    }),
  );
  render(<App />);
  fireEvent.click(await screen.findByRole("button", { name: "Sign out" }));
  await waitFor(() =>
    expect(screen.getByRole("alert").textContent).toContain("Sign out failed"),
  );
  expect(screen.getByRole("button", { name: "Sign out" })).toBeTruthy();
});

it("shows Docker denial without simulated containers", async () => {
  vi.stubGlobal(
    "fetch",
    vi.fn(async (input: string) => {
      if (input.endsWith("/session"))
        return new Response(JSON.stringify({ csrf: "test-csrf" }), {
          status: 200,
        });
      if (input.endsWith("/docker"))
        return new Response(
          JSON.stringify({
            timestamp: new Date().toISOString(),
            status: "permission_denied",
            containers: [],
            running: 0,
            networks_status: "unavailable",
            networks: [],
            volumes_status: "unavailable",
            volumes: [],
          }),
          { status: 200 },
        );
      return new Response("", { status: 503 });
    }),
  );
  render(<App />);
  fireEvent.click(await screen.findByRole("button", { name: "Docker" }));
  await waitFor(() =>
    expect(screen.getByText(/Docker Permission denied/)).toBeTruthy(),
  );
  expect(screen.queryByText("Docker is unavailable")).toBeNull();
});

it("shows real systemd services and unavailable user bus", async () => {
  vi.stubGlobal(
    "fetch",
    vi.fn(async (input: string) => {
      if (input.endsWith("/session"))
        return new Response(JSON.stringify({ csrf: "test-csrf" }), {
          status: 200,
        });
      if (input.endsWith("/services"))
        return new Response(
          JSON.stringify({
            timestamp: "2026-12-24T00:00:00Z",
            system: {
              status: "available",
              running: 1,
              failed: 0,
              services: [
                {
                  name: "demo.service",
                  description: "Demo",
                  active_state: "active",
                  sub_state: "running",
                  unit_file_state: "enabled",
                },
              ],
            },
            user: {
              status: "unavailable",
              running: 0,
              failed: 0,
              services: [],
            },
          }),
          { status: 200 },
        );
      return new Response("", { status: 503 });
    }),
  );
  render(<App />);
  fireEvent.click(await screen.findByRole("button", { name: "Services" }));
  await waitFor(() => expect(screen.getByText("demo.service")).toBeTruthy());
  expect(screen.getByText(/Unavailable — systemd/)).toBeTruthy();
});

it("shows authenticated real process data on the Processes page", async () => {
  vi.stubGlobal(
    "fetch",
    vi.fn(async (input: string) => {
      if (input.endsWith("/session"))
        return new Response(JSON.stringify({ csrf: "test-csrf" }), {
          status: 200,
        });
      if (input.endsWith("/system"))
        return new Response(
          JSON.stringify({
            timestamp: new Date().toISOString(),
            hostname: "kali",
            os: "Kali",
            kernel: "test",
            uptime_seconds: 60,
            cpu_percent: null,
            load_1: 0,
            load_5: 0,
            load_15: 0,
            memory_total_bytes: 1024,
            memory_available_bytes: 512,
            memory_cached_bytes: 0,
            swap_total_bytes: 0,
            swap_used_bytes: 0,
          }),
          { status: 200 },
        );
      if (input.endsWith("/ports")) return new Response("[]", { status: 200 });
      if (input.endsWith("/processes"))
        return new Response(
          JSON.stringify([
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
          ]),
          { status: 200 },
        );
      return new Response("", { status: 404 });
    }),
  );
  render(<App />);
  const processNav = await screen.findByRole("button", { name: "Processes" });
  fireEvent.click(processNav);
  await waitFor(() => expect(screen.getByText("dev server")).toBeTruthy());
  expect(screen.queryByText("Processes is unavailable")).toBeNull();
});

it("shows authenticated mount usage on the Storage page", async () => {
  vi.stubGlobal(
    "fetch",
    vi.fn(async (input: string) => {
      if (input.endsWith("/session"))
        return new Response(JSON.stringify({ csrf: "test-csrf" }), {
          status: 200,
        });
      if (input.endsWith("/storage"))
        return new Response(
          JSON.stringify([
            {
              source: "/dev/sdb1",
              filesystem: "ext4",
              mount_point: "/mnt/data",
              status: "available",
              usage: {
                total_bytes: 1024,
                used_bytes: 512,
                available_bytes: 512,
                percent: 50,
              },
            },
          ]),
          { status: 200 },
        );
      return new Response("", { status: 503 });
    }),
  );
  render(<App />);
  const storageNav = await screen.findByRole("button", { name: "Storage" });
  fireEvent.click(storageNav);
  await waitFor(() => expect(screen.getByText("/mnt/data")).toBeTruthy());
  expect(screen.queryByText("Storage is unavailable")).toBeNull();
});

it("loads unmounted partitions only on request", async () => {
  let calls = 0;
  vi.stubGlobal(
    "fetch",
    vi.fn(async (input: string) => {
      if (input.endsWith("/session"))
        return new Response(JSON.stringify({ csrf: "test-csrf" }), {
          status: 200,
        });
      if (input.endsWith("/storage/partitions")) {
        calls++;
        return new Response(
          JSON.stringify([
            {
              name: "sda1",
              device: "/dev/sda1",
              number: 1,
              major_minor: "8:1",
              size_bytes: 0,
            },
          ]),
          { status: 200 },
        );
      }
      if (input.endsWith("/storage"))
        return new Response("[]", { status: 200 });
      return new Response("", { status: 503 });
    }),
  );
  render(<App />);
  fireEvent.click(await screen.findByRole("button", { name: "Storage" }));
  expect(calls).toBe(0);
  fireEvent.click(
    await screen.findByRole("button", { name: "Load partition inventory" }),
  );
  await waitFor(() => expect(calls).toBe(1));
  expect(screen.getByText("/dev/sda1")).toBeTruthy();
});

it("shows authenticated local interface counters on the Network page", async () => {
  vi.stubGlobal(
    "fetch",
    vi.fn(async (input: string) => {
      if (input.endsWith("/session"))
        return new Response(JSON.stringify({ csrf: "test-csrf" }), {
          status: 200,
        });
      if (input.endsWith("/network"))
        return new Response(
          JSON.stringify([
            {
              name: "eth0",
              status: "up",
              addresses: ["192.0.2.10/24"],
              counters_available: true,
              received_bytes: 1024,
              transmitted_bytes: 2048,
              download_bytes_per_second: null,
              upload_bytes_per_second: null,
            },
          ]),
          { status: 200 },
        );
      return new Response("", { status: 503 });
    }),
  );
  render(<App />);
  const networkNav = await screen.findByRole("button", { name: "Network" });
  fireEvent.click(networkNav);
  await waitFor(() => expect(screen.getByText("192.0.2.10/24")).toBeTruthy());
  expect(screen.queryByText("Network is unavailable")).toBeNull();
});

it("shows recorded activity on the Activity page", async () => {
  vi.stubGlobal(
    "fetch",
    vi.fn(async (input: string) => {
      if (input.endsWith("/session"))
        return new Response(JSON.stringify({ csrf: "test-csrf" }), {
          status: 200,
        });
      if (input.endsWith("/activity"))
        return new Response(
          JSON.stringify([
            {
              at: "2026-12-24T00:00:00Z",
              type: "startup",
              module: "app",
              outcome: "ok",
            },
          ]),
          { status: 200 },
        );
      return new Response("", { status: 503 });
    }),
  );
  render(<App />);
  const activityNav = await screen.findByRole("button", { name: "Activity" });
  fireEvent.click(activityNav);
  await waitFor(() => expect(screen.getByText("startup")).toBeTruthy());
  expect(screen.queryByText("Activity is unavailable")).toBeNull();
});

it("loads persisted resource samples into the overview chart", async () => {
  vi.stubGlobal(
    "ResizeObserver",
    class {
      constructor(
        private callback: (
          entries: { contentRect: { width: number; height: number } }[],
        ) => void,
      ) {}
      observe() {
        this.callback([{ contentRect: { width: 600, height: 300 } }]);
      }
      unobserve() {}
      disconnect() {}
    },
  );
  vi.stubGlobal(
    "fetch",
    vi.fn(async (input: string) => {
      if (input.endsWith("/session"))
        return new Response(JSON.stringify({ csrf: "test-csrf" }), {
          status: 200,
        });
      if (input.endsWith("/history?limit=1000"))
        return new Response(
          JSON.stringify([
            {
              at: "2026-12-24T00:00:00Z",
              cpu_percent: null,
              memory_used_bytes: 100,
              swap_used_bytes: 0,
            },
            {
              at: "2026-12-24T00:00:02Z",
              cpu_percent: 10,
              memory_used_bytes: 120,
              swap_used_bytes: 0,
            },
            {
              at: "2026-12-24T00:00:04Z",
              cpu_percent: 12,
              memory_used_bytes: 130,
              swap_used_bytes: 0,
            },
          ]),
          { status: 200 },
        );
      return new Response("", { status: 503 });
    }),
  );
  render(<App />);
  await waitFor(() => expect(screen.getByText("3 samples")).toBeTruthy());
});

it("shows recent local processes and activity on overview", async () => {
  vi.stubGlobal(
    "fetch",
    vi.fn(async (input: string) => {
      if (input.endsWith("/session"))
        return new Response(JSON.stringify({ csrf: "test-csrf" }), {
          status: 200,
        });
      if (input.endsWith("/processes"))
        return new Response(
          JSON.stringify([
            {
              pid: 42,
              ppid: 1,
              name: "dev server",
              uid: 1000,
              owner: "student",
              state: "running",
              start_time: "2026-12-24T00:00:00Z",
              cpu_percent: 10,
              memory_bytes: 1024,
              memory_percent: 1,
            },
          ]),
          { status: 200 },
        );
      if (input.endsWith("/activity"))
        return new Response(
          JSON.stringify([
            {
              at: "2026-12-24T00:00:00Z",
              type: "startup",
              module: "app",
              outcome: "ok",
            },
          ]),
          { status: 200 },
        );
      return new Response("", { status: 503 });
    }),
  );
  render(<App />);
  await waitFor(() => expect(screen.getByText("dev server")).toBeTruthy());
  expect(screen.getByText("startup")).toBeTruthy();
});
