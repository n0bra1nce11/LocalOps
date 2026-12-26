import { expect, it } from "vitest";
import { dockerMappingsForSocket, localHTTPURL } from "./portMappings";
import type { Socket } from "./components";
import type { DockerSnapshot } from "./DockerPanel";

const socket: Socket = {
  port: 8080,
  protocol: "tcp",
  state: "LISTEN",
  address: "127.0.0.1",
  family: "ipv4",
  binding: "loopback",
  pid: null,
  process_name: null,
};
const docker: DockerSnapshot = {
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
};

it("matches Docker mapping only for the same local port, protocol and binding address", () => {
  expect(dockerMappingsForSocket(socket, docker)).toEqual(["web → 80/tcp"]);
  expect(dockerMappingsForSocket({ ...socket, port: 8081 }, docker)).toEqual(
    [],
  );
  expect(
    dockerMappingsForSocket({ ...socket, protocol: "udp" }, docker),
  ).toEqual([]);
  expect(
    dockerMappingsForSocket(
      { ...socket, address: "0.0.0.0", binding: "non_loopback" },
      docker,
    ),
  ).toEqual([]);
  expect(
    dockerMappingsForSocket(socket, { ...docker, status: "unavailable" }),
  ).toEqual([]);
});

it("offers HTTP only for eligible local TCP listeners using a separate hostname", () => {
  expect(localHTTPURL(socket)).toBe("http://localhost:8080/");
  expect(
    localHTTPURL({ ...socket, address: "0.0.0.0", binding: "non_loopback" }),
  ).toBe("http://localhost:8080/");
  expect(localHTTPURL({ ...socket, address: "::1", family: "ipv6" })).toBe(
    "http://localhost:8080/",
  );
  expect(localHTTPURL({ ...socket, protocol: "udp" })).toBeNull();
  expect(localHTTPURL({ ...socket, state: "ESTABLISHED" })).toBeNull();
  expect(
    localHTTPURL({
      ...socket,
      address: "192.168.1.5",
      binding: "non_loopback",
    }),
  ).toBeNull();
  expect(localHTTPURL({ ...socket, port: 0 })).toBeNull();
});
