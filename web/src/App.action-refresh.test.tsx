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

const dockerID =
  "0123456789abcdef0123456789abcdef0123456789abcdef0123456789abcdef";
const processInventory = [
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
];
const dockerInventory = {
  timestamp: "2026-12-24T00:00:00Z",
  status: "available",
  running: 1,
  containers: [
    {
      id: dockerID,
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
const serviceInventory = {
  timestamp: "2026-12-24T00:00:00Z",
  system: { status: "available", services: [], running: 0, failed: 0 },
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
};

it.each([
  {
    page: "Processes",
    inventory: "processes",
    action: "processes/terminate",
    allowlist: "active_process_termination_allowlist",
    allowed: ["vite"],
    data: processInventory,
    trigger: "Terminate PID 42",
    label: "Type TERMINATE 42 to confirm",
    confirmation: "TERMINATE 42",
    submit: "Confirm termination",
    success: "Termination requested for PID 42.",
    toast: "Termination requested for PID 42.",
    denied: "Termination was denied",
    refreshError: "Process inventory could not be refreshed after the action.",
  },
  {
    page: "Docker",
    inventory: "docker",
    action: "docker/action",
    allowlist: "active_docker_lifecycle_allowlist",
    allowed: [dockerID],
    data: dockerInventory,
    trigger: "Stop web",
    label: `Type STOP ${dockerID} to confirm`,
    confirmation: `STOP ${dockerID}`,
    submit: "Confirm Docker action",
    success: "stop requested for web.",
    toast: "Docker stop requested.",
    denied: "Docker action was denied",
    refreshError: "Docker inventory could not be refreshed after the action.",
  },
  {
    page: "Services",
    inventory: "services",
    action: "services/action",
    allowlist: "active_service_lifecycle_allowlist",
    allowed: ["user:demo.service"],
    data: serviceInventory,
    trigger: "Stop demo.service",
    label: "Type STOP user:demo.service to confirm",
    confirmation: "STOP user:demo.service",
    submit: "Confirm service action",
    success: "stop requested for demo.service.",
    toast: "Service stop requested.",
    denied: "Service action was denied",
    refreshError: "Service inventory could not be refreshed after the action.",
  },
])(
  "reports a successful $page action even when its refresh fails",
  async ({
    page,
    inventory,
    action,
    allowlist,
    allowed,
    data,
    trigger,
    label,
    confirmation,
    submit,
    success,
    toast,
    denied,
    refreshError,
  }) => {
    let inventoryCalls = 0;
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
              },
              saved: {
                listen: "127.0.0.1:9876",
                collection_interval: "2s",
                history_retention: "168h",
              },
              restart_required: false,
              [allowlist]: allowed,
            }),
            { status: 200 },
          );
        if (input.endsWith("/" + action))
          return new Response(null, { status: 204 });
        if (input.endsWith("/" + inventory)) {
          inventoryCalls++;
          return inventoryCalls === 1
            ? new Response(JSON.stringify(data), { status: 200 })
            : new Response("", { status: 503 });
        }
        return new Response("", { status: 503 });
      }),
    );
    render(<App />);
    fireEvent.click(await screen.findByRole("button", { name: page }));
    fireEvent.click(await screen.findByRole("button", { name: trigger }));
    fireEvent.change(screen.getByLabelText(label), {
      target: { value: confirmation },
    });
    fireEvent.click(screen.getByRole("button", { name: submit }));
    await waitFor(() => expect(inventoryCalls).toBe(2));
    expect((await screen.findAllByText(success)).length).toBeGreaterThan(0);
    expect(
      document.querySelector('.action-toast[role="status"]')?.textContent,
    ).toContain(toast);
    expect(screen.getByRole("alert").textContent).toContain(refreshError);
    expect(screen.queryByText(new RegExp(denied))).toBeNull();
  },
);

it("shows a denial toast when a process action is rejected", async () => {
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
      if (input.endsWith("/processes/terminate"))
        return new Response("", { status: 403 });
      if (input.endsWith("/processes"))
        return new Response(JSON.stringify(processInventory), { status: 200 });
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
  expect(
    await screen.findByText("Termination was denied or the process changed."),
  ).toBeTruthy();
  expect(
    document.querySelector('.action-toast[role="alert"]')?.textContent,
  ).toContain("Process termination was denied or unavailable.");
});
