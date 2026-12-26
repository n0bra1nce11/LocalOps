import type { Socket } from "./components";
import type { DockerSnapshot } from "./DockerPanel";

// Docker's published-port list is separate from procfs socket ownership.
// Match only an exact local address, port and transport to avoid attributing
// an unrelated listener to a container.
export function dockerMappingsForSocket(
  socket: Socket,
  docker: DockerSnapshot | null,
): string[] {
  if (!docker || docker.status !== "available") return [];
  return docker.containers.flatMap((container) => {
    if (container.state !== "running") return [];
    return container.ports
      .filter(
        (mapping) =>
          mapping.host_port === socket.port &&
          mapping.host_ip === socket.address &&
          mapping.protocol.toLowerCase() === socket.protocol.toLowerCase(),
      )
      .map(
        (mapping) =>
          `${container.name || container.id.slice(0, 12)} → ${mapping.container_port}/${mapping.protocol}`,
      );
  });
}

export function localHTTPURL(socket: Socket): string | null {
  if (
    socket.protocol.toLowerCase() !== "tcp" ||
    socket.state !== "LISTEN" ||
    !Number.isInteger(socket.port) ||
    socket.port < 1 ||
    socket.port > 65535
  )
    return null;
  if (!["127.0.0.1", "0.0.0.0", "::1", "::"].includes(socket.address))
    return null;
  // Cookies are host-scoped, not port-scoped. LocalOps listens on a numeric
  // loopback host, so use the distinct localhost hostname for this navigation.
  return `http://localhost:${socket.port}/`;
}
