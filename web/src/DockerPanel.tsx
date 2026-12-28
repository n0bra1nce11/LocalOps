import { useEffect, useMemo, useState } from "react";
import { formatBytes } from "./components";
import { Pane, Reveal, Stats } from "./ui";
import { useConfirmationDialog } from "./useConfirmationDialog";

export type Container = {
  id: string;
  name: string;
  image: string;
  created_at: string;
  state: string;
  health: string | null;
  compose_project: string;
  ports: {
    container_port: number;
    host_port: number;
    host_ip: string;
    protocol: string;
  }[];
};
export type DockerSnapshot = {
  timestamp: string;
  status: "available" | "unavailable" | "permission_denied";
  containers: Container[];
  running: number;
  networks_status: string;
  networks: { id: string; name: string; driver: string }[];
  volumes_status: string;
  volumes: { name: string; driver: string }[];
};
export type DockerStats = {
  id: string;
  cpu_percent: number | null;
  memory_used_bytes: number;
  memory_limit_bytes: number;
  memory_percent: number | null;
};
export type DockerLogs = { id: string; text: string; truncated: boolean };
export type DockerStorage = {
  containers_bytes: number;
  images_bytes: number;
  volumes_bytes: number;
  build_cache_bytes: number;
  total_bytes: number;
  container_count: number;
  image_count: number;
  volume_count: number;
  build_cache_count: number;
};
export type DockerDetails = {
  id: string;
  state: string;
  created_at: string | null;
  started_at: string | null;
};
export type DockerActionRequest = {
  operation: "start" | "stop" | "restart";
  id: string;
  expected_name: string;
  expected_image: string;
  expected_created: string;
  confirmation: string;
};

export function filterContainers(
  containers: Container[],
  query: string,
  state: string,
): Container[] {
  const term = query.trim().toLowerCase();
  return containers.filter(
    (item) =>
      (state === "all" || item.state === state) &&
      (!term ||
        [item.name, item.image, item.compose_project, item.id].some((value) =>
          value.toLowerCase().includes(term),
        )),
  );
}

export type ContainerSort = "name" | "state" | "created";
export function sortContainers(
  containers: Container[],
  sort: ContainerSort,
): Container[] {
  return [...containers].sort((a, b) => {
    if (sort === "created")
      return (
        (Date.parse(b.created_at) || 0) - (Date.parse(a.created_at) || 0) ||
        a.name.localeCompare(b.name)
      );
    return a[sort].localeCompare(b[sort]) || a.name.localeCompare(b.name);
  });
}

function formatTimestamp(value: string | null): string {
  if (!value) return "Unavailable";
  const parsed = Date.parse(value);
  return Number.isFinite(parsed) && parsed > 0
    ? new Date(parsed).toLocaleString()
    : "Unavailable";
}

function StartedAtCell({
  item,
  details,
  onRead,
  busy,
}: {
  item: Container;
  details: DockerDetails | null;
  onRead?: (id: string) => void;
  busy: boolean;
}) {
  return (
    <td>
      {details?.id === item.id ? (
        formatTimestamp(details.started_at)
      ) : onRead ? (
        <button
          className="button secondary"
          aria-label={`View start time for ${item.name}`}
          disabled={busy}
          onClick={() => onRead(item.id)}
        >
          View time
        </button>
      ) : (
        "Unavailable"
      )}
    </td>
  );
}

export default function DockerPanel({
  snapshot,
  allowedIDs = [],
  onAction,
  onStats,
  onLogs,
  onStorage,
  onDetails,
}: {
  snapshot: DockerSnapshot;
  allowedIDs?: string[];
  onAction?: (request: DockerActionRequest) => Promise<void>;
  onStats?: (id: string) => Promise<DockerStats>;
  onLogs?: (id: string) => Promise<DockerLogs>;
  onStorage?: () => Promise<DockerStorage>;
  onDetails?: (id: string) => Promise<DockerDetails>;
}) {
  const [query, setQuery] = useState("");
  const [state, setState] = useState("all");
  const [sort, setSort] = useState<ContainerSort>("name");
  const [project, setProject] = useState("all");
  const [selected, setSelected] = useState<{
    container: Container;
    operation: DockerActionRequest["operation"];
  } | null>(null);
  const [confirmation, setConfirmation] = useState("");
  const [busy, setBusy] = useState(false);
  const [actionError, setActionError] = useState("");
  const [actionMessage, setActionMessage] = useState("");
  const closeDialog = () => {
    setSelected(null);
    setConfirmation("");
  };
  const { dialogRef, onDialogKeyDown } = useConfirmationDialog(
    selected !== null,
    busy,
    closeDialog,
  );
  const [stats, setStats] = useState<DockerStats | null>(null);
  const [statsError, setStatsError] = useState("");
  const [statsBusy, setStatsBusy] = useState(false);
  const [logs, setLogs] = useState<DockerLogs | null>(null);
  const [logsError, setLogsError] = useState("");
  const [logsBusy, setLogsBusy] = useState(false);
  const [storage, setStorage] = useState<DockerStorage | null>(null);
  const [storageError, setStorageError] = useState("");
  const [storageBusy, setStorageBusy] = useState(false);
  const [details, setDetails] = useState<{
    at: string;
    value: DockerDetails;
  } | null>(null);
  const [detailsBusyID, setDetailsBusyID] = useState("");
  const [detailsError, setDetailsError] = useState("");
  const projects = useMemo(() => {
    const counts = new Map<string, number>();
    for (const item of snapshot.containers) {
      const name = item.compose_project || "";
      counts.set(name, (counts.get(name) ?? 0) + 1);
    }
    return [...counts.entries()].sort(([a], [b]) =>
      a === b ? 0 : a === "" ? 1 : b === "" ? -1 : a.localeCompare(b),
    );
  }, [snapshot.containers]);
  useEffect(() => {
    if (
      project !== "all" &&
      !projects.some(
        ([name]) => project === (name ? `project:${name}` : "standalone"),
      )
    ) {
      setProject("all");
    }
  }, [project, projects]);
  const visible = useMemo(() => {
    const matching = filterContainers(snapshot.containers, query, state).filter(
      (item) =>
        project === "all" ||
        (project === "standalone"
          ? !item.compose_project
          : item.compose_project === project.slice("project:".length)),
    );
    return sortContainers(matching, sort);
  }, [snapshot.containers, query, state, sort, project]);
  const choose = (
    container: Container,
    operation: DockerActionRequest["operation"],
  ) => {
    setSelected({ container, operation });
    setConfirmation("");
    setActionError("");
  };
  const readStats = async (id: string) => {
    if (!onStats) return;
    setStats(null);
    setStatsError("");
    setStatsBusy(true);
    try {
      setStats(await onStats(id));
    } catch {
      setStatsError("Container stats are unavailable.");
    } finally {
      setStatsBusy(false);
    }
  };
  const readLogs = async (id: string) => {
    if (!onLogs) return;
    setLogs(null);
    setLogsError("");
    setLogsBusy(true);
    try {
      setLogs(await onLogs(id));
    } catch {
      setLogsError("Container logs are unavailable.");
    } finally {
      setLogsBusy(false);
    }
  };
  const readStorage = async () => {
    if (!onStorage) return;
    setStorageError("");
    setStorageBusy(true);
    try {
      setStorage(await onStorage());
    } catch {
      setStorageError("Docker storage usage is unavailable.");
    } finally {
      setStorageBusy(false);
    }
  };
  const readDetails = async (id: string) => {
    if (!onDetails) return;
    setDetailsBusyID(id);
    setDetailsError("");
    try {
      setDetails({ at: snapshot.timestamp, value: await onDetails(id) });
    } catch {
      setDetailsError("Container start time is unavailable.");
    } finally {
      setDetailsBusyID("");
    }
  };
  const run = async () => {
    if (!selected || !onAction) return;
    const { container, operation } = selected;
    if (confirmation !== `${operation.toUpperCase()} ${container.id}`) return;
    setBusy(true);
    setActionError("");
    setActionMessage("");
    try {
      await onAction({
        operation,
        id: container.id,
        expected_name: container.name,
        expected_image: container.image,
        expected_created: container.created_at,
        confirmation,
      });
      setDetails(null);
      setSelected(null);
      setConfirmation("");
      setActionMessage(`${operation} requested for ${container.name}.`);
    } catch {
      setActionError("Docker action was denied or the container changed.");
    } finally {
      setBusy(false);
    }
  };
  if (snapshot.status !== "available")
    return (
      <section className="pane">
        <h2>
          Docker{" "}
          {snapshot.status === "permission_denied"
            ? "Permission denied"
            : "Unavailable"}
        </h2>
        <p>
          Docker access requires existing local socket permissions. LocalOps
          does not change them.
        </p>
      </section>
    );
  return (
    <>
      <Stats
        items={[
          { label: "running", value: snapshot.running },
          {
            label: "stopped",
            value: Math.max(0, snapshot.containers.length - snapshot.running),
            tone: "plain",
          },
          ...(snapshot.networks_status === "available"
            ? [
                {
                  label: "networks",
                  value: snapshot.networks.length,
                  tone: "cyan" as const,
                },
              ]
            : []),
          ...(snapshot.volumes_status === "available"
            ? [
                {
                  label: "volumes",
                  value: snapshot.volumes.length,
                  tone: "cyan" as const,
                },
              ]
            : []),
        ]}
      />
      <Pane
        title="Containers"
        meta={
          <>
            <span>{visible.length} shown</span>
          </>
        }
      >
        <div className="filters">
          <label>
            Search containers
            <input
              type="search"
              value={query}
              onChange={(event) => setQuery(event.target.value)}
              placeholder="Name, image, project, ID"
            />
          </label>
          <label>
            State
            <select
              value={state}
              onChange={(event) => setState(event.target.value)}
            >
              <option value="all">All states</option>
              <option value="running">Running</option>
              <option value="exited">Exited</option>
              <option value="created">Created</option>
            </select>
          </label>
          <label>
            Sort containers
            <select
              value={sort}
              onChange={(event) => setSort(event.target.value as ContainerSort)}
            >
              <option value="name">Name</option>
              <option value="state">State</option>
              <option value="created">Newest created</option>
            </select>
          </label>
        </div>
        <div
          className="filters"
          role="group"
          aria-label="Compose project groups"
        >
          <strong>Compose projects</strong>
          <button
            type="button"
            className="button secondary"
            aria-pressed={project === "all"}
            onClick={() => setProject("all")}
          >
            All · {snapshot.containers.length}
          </button>
          {projects.map(([name, count]) => {
            const key = name ? `project:${name}` : "standalone";
            return (
              <button
                type="button"
                className="button secondary"
                aria-pressed={project === key}
                key={key}
                onClick={() => setProject(key)}
              >
                {name || "Standalone"} · {count}{" "}
                {count === 1 ? "container" : "containers"}
              </button>
            );
          })}
        </div>
        {actionError && (
          <p role="alert" className="error">
            {actionError}
          </p>
        )}
        {actionMessage && (
          <p role="status" className="message">
            {actionMessage}
          </p>
        )}
        {statsBusy && <p role="status">Loading container stats…</p>}
        {statsError && (
          <p role="alert" className="error">
            {statsError}
          </p>
        )}
        {stats && (
          <Reveal key={stats.id}>
            <h3>Container resources</h3>
            <p className="mono">{stats.id.slice(0, 12)}</p>
            <p>
              <span>
                {stats.cpu_percent === null
                  ? "CPU unavailable"
                  : `${stats.cpu_percent}% CPU`}
              </span>{" "}
              ·{" "}
              <span>
                {stats.memory_percent === null
                  ? "Memory percentage unavailable"
                  : `${stats.memory_percent}% memory`}
              </span>
            </p>
            <p>
              {formatBytes(stats.memory_used_bytes)} of{" "}
              {formatBytes(stats.memory_limit_bytes)}
            </p>
          </Reveal>
        )}
        {logsBusy && <p role="status">Loading container logs…</p>}
        {logsError && (
          <p role="alert" className="error">
            {logsError}
          </p>
        )}
        {logs && (
          <Reveal key={logs.id}>
            <div className="reveal-head">
              <div>
                <h3>Recent container logs</h3>
                <p className="mono">
                  {logs.id.slice(0, 12)} · last 200 lines, capped at 64 KiB
                </p>
              </div>
              <button
                className="button secondary"
                aria-label="Hide container logs"
                onClick={() => setLogs(null)}
              >
                Hide
              </button>
            </div>
            <p className="subtle">Logs can contain sensitive information.</p>
            {logs.truncated && <p role="status">Output truncated.</p>}
            <pre className="mono">{logs.text || "No recent logs."}</pre>
          </Reveal>
        )}
        {visible.length === 0 ? (
          <p className="empty">No containers match these filters.</p>
        ) : (
          <div className="table-wrap" tabIndex={0}>
            <table>
              <thead>
                <tr>
                  <th>Name / ID</th>
                  <th>Image</th>
                  <th>State</th>
                  <th>Created</th>
                  <th>Last started</th>
                  <th>Published ports</th>
                  {(onStats || onLogs) && <th>Inspect</th>}
                  {onAction && <th>Action</th>}
                </tr>
              </thead>
              <tbody>
                {visible.map((item) => (
                  <tr key={item.id}>
                    <td>
                      <strong className="strong">
                        {item.name || "Unnamed"}
                      </strong>
                      <small className="subtle mono">
                        {item.id.slice(0, 12)}
                      </small>
                    </td>
                    <td>
                      {item.image}
                      <small className="subtle">
                        {item.compose_project
                          ? `project ${item.compose_project}`
                          : "standalone"}
                      </small>
                    </td>
                    <td>
                      <span
                        className={`badge ${item.state === "running" ? "safe" : ""}`}
                      >
                        {item.state}
                      </span>
                      <small className="subtle">
                        health: {item.health ?? "Unavailable"}
                      </small>
                    </td>
                    <td>{formatTimestamp(item.created_at)}</td>
                    <StartedAtCell
                      item={item}
                      details={
                        details?.at === snapshot.timestamp
                          ? details.value
                          : null
                      }
                      onRead={onDetails ? readDetails : undefined}
                      busy={detailsBusyID === item.id}
                    />
                    <td>
                      {item.ports
                        .filter((port) => port.host_port > 0)
                        .map((port, index) => (
                          <div key={index} className="mono">
                            {port.host_ip || "*"}:{port.host_port} →{" "}
                            {port.container_port}/{port.protocol}
                          </div>
                        ))}
                    </td>
                    {(onStats || onLogs) && (
                      <td>
                        <div className="filters">
                          {onStats && item.state === "running" && (
                            <button
                              className="button secondary"
                              aria-label={`View stats for ${item.name}`}
                              disabled={statsBusy}
                              onClick={() => void readStats(item.id)}
                            >
                              Stats
                            </button>
                          )}
                          {onLogs && (
                            <button
                              className="button secondary"
                              aria-label={`View logs for ${item.name}`}
                              disabled={logsBusy}
                              onClick={() => void readLogs(item.id)}
                            >
                              Logs
                            </button>
                          )}
                        </div>
                      </td>
                    )}
                    {onAction && (
                      <td>
                        {allowedIDs.includes(item.id) ? (
                          item.state === "running" ? (
                            <div className="filters">
                              <button
                                className="button secondary"
                                aria-label={`Stop ${item.name}`}
                                onClick={() => choose(item, "stop")}
                              >
                                Stop
                              </button>
                              <button
                                className="button secondary"
                                aria-label={`Restart ${item.name}`}
                                onClick={() => choose(item, "restart")}
                              >
                                Restart
                              </button>
                            </div>
                          ) : (
                            <button
                              className="button secondary"
                              aria-label={`Start ${item.name}`}
                              onClick={() => choose(item, "start")}
                            >
                              Start
                            </button>
                          )
                        ) : (
                          <span className="subtle">Unavailable</span>
                        )}
                      </td>
                    )}
                  </tr>
                ))}
              </tbody>
            </table>
          </div>
        )}
        {detailsError && (
          <p role="alert" className="error">
            {detailsError}
          </p>
        )}
        {selected && (
          <div className="dialog-backdrop">
            <div
              ref={dialogRef}
              onKeyDown={onDialogKeyDown}
              className="confirm-dialog"
              role="alertdialog"
              aria-modal="true"
              aria-labelledby="docker-action-title"
            >
              <h2 id="docker-action-title">
                {selected.operation} {selected.container.name}?
              </h2>
              <p>
                Docker container {selected.container.id}. Existing socket
                permissions apply.
              </p>
              <label htmlFor="docker-confirm">
                Type {selected.operation.toUpperCase()} {selected.container.id}{" "}
                to confirm
              </label>
              <input
                id="docker-confirm"
                value={confirmation}
                onChange={(event) => setConfirmation(event.target.value)}
              />
              <div className="filters">
                <button
                  className="button secondary"
                  disabled={busy}
                  onClick={closeDialog}
                >
                  Cancel
                </button>
                <button
                  className={`button ${selected.operation === "start" ? "primary" : "danger"}`}
                  disabled={
                    busy ||
                    confirmation !==
                      `${selected.operation.toUpperCase()} ${selected.container.id}`
                  }
                  onClick={() => void run()}
                >
                  Confirm Docker action
                </button>
              </div>
            </div>
          </div>
        )}
      </Pane>
      <div className="grid-2">
        <Pane title="Networks" tone="cyan">
          {snapshot.networks_status === "available" ? (
            snapshot.networks.length ? (
              <ul className="lines">
                {snapshot.networks.map((item) => (
                  <li key={item.id}>
                    <span>{item.name}</span>
                    <strong>{item.driver}</strong>
                  </li>
                ))}
              </ul>
            ) : (
              <p className="empty">No Docker networks.</p>
            )
          ) : (
            <p className="empty">
              {snapshot.networks_status === "permission_denied"
                ? "Permission denied"
                : "Unavailable"}
            </p>
          )}
        </Pane>
        <Pane title="Volumes" tone="cyan">
          {snapshot.volumes_status === "available" ? (
            snapshot.volumes.length ? (
              <ul className="lines">
                {snapshot.volumes.map((item) => (
                  <li key={item.name}>
                    <span>{item.name}</span>
                    <strong>{item.driver}</strong>
                  </li>
                ))}
              </ul>
            ) : (
              <p className="empty">No Docker volumes.</p>
            )
          ) : (
            <p className="empty">
              {snapshot.volumes_status === "permission_denied"
                ? "Permission denied"
                : "Unavailable"}
            </p>
          )}
        </Pane>
      </div>
      {onStorage && (
        <Pane title="Docker storage">
          <div>
            <button
              className="button secondary"
              aria-label="View Docker storage usage"
              disabled={storageBusy}
              onClick={() => void readStorage()}
            >
              {storageBusy ? "Loading…" : "View usage"}
            </button>
          </div>
          {storageError && (
            <p role="alert" className="error">
              {storageError}
            </p>
          )}
          {storage ? (
            <>
              <p>{storage.total_bytes.toLocaleString()} bytes total</p>
              <ul className="lines">
                <li>
                  <span>Containers · {storage.container_count}</span>
                  <strong>
                    {storage.containers_bytes.toLocaleString()} bytes
                  </strong>
                </li>
                <li>
                  <span>Images · {storage.image_count}</span>
                  <strong>{storage.images_bytes.toLocaleString()} bytes</strong>
                </li>
                <li>
                  <span>Volumes · {storage.volume_count}</span>
                  <strong>
                    {storage.volumes_bytes.toLocaleString()} bytes
                  </strong>
                </li>
                <li>
                  <span>Build cache · {storage.build_cache_count}</span>
                  <strong>
                    {storage.build_cache_bytes.toLocaleString()} bytes
                  </strong>
                </li>
              </ul>
            </>
          ) : (
            <p className="empty">Usage loads on request.</p>
          )}
        </Pane>
      )}
    </>
  );
}
