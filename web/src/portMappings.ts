import type { Socket } from './components';
import type { DockerSnapshot } from './DockerPanel';

// Docker's published-port list is separate from procfs socket ownership.
// Match only an exact local address, port and transport to avoid attributing
// an unrelated listener to a container.
export function dockerMappingsForSocket(socket: Socket, docker: DockerSnapshot | null): string[] {
  if (!docker || docker.status !== 'available') return [];
  return docker.containers.flatMap((container) => {
    if (container.state !== 'running') return [];
    return container.ports
      .filter((mapping) => mapping.host_port === socket.port && mapping.host_ip === socket.address && mapping.protocol.toLowerCase() === socket.protocol.toLowerCase())
      .map((mapping) => `${container.name || container.id.slice(0, 12)} → ${mapping.container_port}/${mapping.protocol}`);
  });
}
