import { useMemo, useState } from "react";
import { formatUptime } from "./components";
import { Pane, Reveal } from "./ui";
import { useConfirmationDialog } from "./useConfirmationDialog";

export type Service = {
  name: string;
  description: string;
  active_state: string;
  sub_state: string;
  unit_file_state: string;
  fragment_path?: string;
  uptime_seconds?: number | null;
};
export type ServiceScope = {
  status: "available" | "unavailable" | "permission_denied";
  services: Service[];
  running: number;
  failed: number;
};
export type ServiceSnapshot = {
  timestamp: string;
  system: ServiceScope;
  user: ServiceScope;
};
export type ServiceActionRequest = {
  scope: "system" | "user";
  operation: "start" | "stop" | "restart";
  name: string;
  expected_description: string;
  expected_fragment_path: string;
  confirmation: string;
};
export type ServiceLogs = {
  scope: "system" | "user";
  name: string;
  text: string;
  truncated: boolean;
};

export function filterServices(
  services: Service[],
  query: string,
  state: string,
): Service[] {
  const term = query.trim().toLowerCase();
  return services.filter(
    (service) =>
      (state === "all" || service.active_state === state) &&
      (!term ||
        [service.name, service.description, service.active_state].some(
          (value) => value.toLowerCase().includes(term),
        )),
  );
}

export type ServiceSort = "name" | "state" | "uptime";
export function sortServices(
  services: Service[],
  sort: ServiceSort,
): Service[] {
  return [...services].sort((a, b) => {
    if (sort === "uptime")
      return (
        (b.uptime_seconds ?? -1) - (a.uptime_seconds ?? -1) ||
        a.name.localeCompare(b.name)
      );
    if (sort === "state")
      return (
        a.active_state.localeCompare(b.active_state) ||
        a.name.localeCompare(b.name)
      );
    return a.name.localeCompare(b.name);
  });
}

function ScopePanel({
  title,
  scope,
  scopeName,
  allowedTargets,
  onAction,
  onLogs,
}: {
  title: string;
  scope: ServiceScope;
  scopeName: "system" | "user";
  allowedTargets: string[];
  onAction?: (request: ServiceActionRequest) => Promise<void>;
  onLogs?: (scope: "system" | "user", name: string) => Promise<ServiceLogs>;
}) {
  const [query, setQuery] = useState("");
  const [state, setState] = useState("all");
  const [sort, setSort] = useState<ServiceSort>("name");
  const [selected, setSelected] = useState<{
    service: Service;
    operation: ServiceActionRequest["operation"];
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
  const [logs, setLogs] = useState<ServiceLogs | null>(null);
  const [logsError, setLogsError] = useState("");
  const [logsBusy, setLogsBusy] = useState(false);
  const visible = useMemo(
    () => sortServices(filterServices(scope.services, query, state), sort),
    [scope.services, query, state, sort],
  );
  const choose = (
    service: Service,
    operation: ServiceActionRequest["operation"],
  ) => {
    setSelected({ service, operation });
    setConfirmation("");
    setActionError("");
  };
  const run = async () => {
    if (!selected || !onAction) return;
    const { service, operation } = selected;
    if (
      confirmation !== `${operation.toUpperCase()} ${scopeName}:${service.name}`
    )
      return;
    setBusy(true);
    setActionError("");
    setActionMessage("");
    try {
      await onAction({
        scope: scopeName,
        operation,
        name: service.name,
        expected_description: service.description,
        expected_fragment_path: service.fragment_path ?? "",
        confirmation,
      });
      setSelected(null);
      setConfirmation("");
      setActionMessage(`${operation} requested for ${service.name}.`);
    } catch {
      setActionError("Service action was denied or the unit changed.");
    } finally {
      setBusy(false);
    }
  };
  const readLogs = async (name: string) => {
    if (!onLogs) return;
    setLogs(null);
    setLogsError("");
    setLogsBusy(true);
    try {
      setLogs(await onLogs(scopeName, name));
    } catch {
      setLogsError("Service logs are unavailable or permission was denied.");
    } finally {
      setLogsBusy(false);
    }
  };
  if (scope.status !== "available")
    return (
      <Pane title={title}>
        <p className="empty">
          {scope.status === "permission_denied"
            ? "Permission denied"
            : "Unavailable"}{" "}
          — systemd could not provide this scope.
        </p>
      </Pane>
    );
  return (
    <Pane
      title={title}
      tone={scope.failed ? "red" : "green"}
      meta={
        <>
          <span>{visible.length} shown</span>
        </>
      }
      description={
        <>
          {scope.running} running · {scope.failed} failed ·{" "}
          {scope.services.length} total
        </>
      }
    >
      <div className="filters">
        <label>
          Search services
          <input
            type="search"
            value={query}
            onChange={(event) => setQuery(event.target.value)}
            placeholder="Name or description"
          />
        </label>
        <label>
          State
          <select
            value={state}
            onChange={(event) => setState(event.target.value)}
          >
            <option value="all">All states</option>
            <option value="active">Active</option>
            <option value="inactive">Inactive</option>
            <option value="failed">Failed</option>
          </select>
        </label>
        <label>
          Sort services
          <select
            value={sort}
            onChange={(event) => setSort(event.target.value as ServiceSort)}
          >
            <option value="name">Name</option>
            <option value="state">Active state</option>
            <option value="uptime">Longest uptime</option>
          </select>
        </label>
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
      {logsBusy && <p role="status">Loading service logs…</p>}
      {logsError && (
        <p role="alert" className="error">
          {logsError}
        </p>
      )}
      {logs && (
        <Reveal key={logs.name}>
          <div className="reveal-head">
            <div>
              <h3>Recent service logs</h3>
              <p className="mono">
                {logs.scope}:{logs.name} · last 200 lines, capped at 64 KiB
              </p>
            </div>
            <button
              className="button secondary"
              aria-label="Hide service logs"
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
        <p className="empty">No services match these filters.</p>
      ) : (
        <div className="table-wrap" tabIndex={0}>
          <table>
            <thead>
              <tr>
                <th>Service</th>
                <th>Description</th>
                <th>State</th>
                <th>Substate</th>
                <th>Unit file</th>
                <th>Uptime</th>
                {onLogs && <th>Logs</th>}
                {onAction && <th>Action</th>}
              </tr>
            </thead>
            <tbody>
              {visible.map((service) => (
                <tr key={service.name}>
                  <td className="mono strong">{service.name}</td>
                  <td className="wrap">
                    {service.description || "Unavailable"}
                  </td>
                  <td>
                    <span
                      className={`badge ${service.active_state === "active" ? "safe" : service.active_state === "failed" ? "bad" : ""}`}
                    >
                      {service.active_state}
                    </span>
                  </td>
                  <td>{service.sub_state}</td>
                  <td>{service.unit_file_state}</td>
                  <td>
                    {service.uptime_seconds === null ||
                    service.uptime_seconds === undefined
                      ? "Unavailable"
                      : service.uptime_seconds < 120
                        ? `${service.uptime_seconds} s`
                        : formatUptime(service.uptime_seconds)}
                  </td>
                  {onLogs && (
                    <td>
                      <button
                        className="button secondary"
                        aria-label={`View logs for ${service.name}`}
                        disabled={logsBusy}
                        onClick={() => void readLogs(service.name)}
                      >
                        View logs
                      </button>
                    </td>
                  )}
                  {onAction && (
                    <td>
                      {allowedTargets.includes(
                        `${scopeName}:${service.name}`,
                      ) &&
                      service.fragment_path &&
                      (service.active_state === "active" ||
                        service.active_state === "inactive") ? (
                        service.active_state === "active" ? (
                          <div className="filters">
                            <button
                              className="button secondary"
                              aria-label={`Stop ${service.name}`}
                              onClick={() => choose(service, "stop")}
                            >
                              Stop
                            </button>
                            <button
                              className="button secondary"
                              aria-label={`Restart ${service.name}`}
                              onClick={() => choose(service, "restart")}
                            >
                              Restart
                            </button>
                          </div>
                        ) : (
                          <button
                            className="button secondary"
                            aria-label={`Start ${service.name}`}
                            onClick={() => choose(service, "start")}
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
      {selected && (
        <div className="dialog-backdrop">
          <div
            ref={dialogRef}
            onKeyDown={onDialogKeyDown}
            className="confirm-dialog"
            role="alertdialog"
            aria-modal="true"
            aria-labelledby="service-action-title"
          >
            <h2 id="service-action-title">
              {selected.operation} {selected.service.name}?
            </h2>
            <p>
              Systemd {scopeName} service. Existing operating-system
              authorization applies.
            </p>
            <label htmlFor={`service-confirm-${scopeName}`}>
              Type {selected.operation.toUpperCase()} {scopeName}:
              {selected.service.name} to confirm
            </label>
            <input
              id={`service-confirm-${scopeName}`}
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
                    `${selected.operation.toUpperCase()} ${scopeName}:${selected.service.name}`
                }
                onClick={() => void run()}
              >
                Confirm service action
              </button>
            </div>
          </div>
        </div>
      )}
    </Pane>
  );
}

export default function ServicePanel({
  snapshot,
  allowedTargets = [],
  onAction,
  onLogs,
}: {
  snapshot: ServiceSnapshot;
  allowedTargets?: string[];
  onAction?: (request: ServiceActionRequest) => Promise<void>;
  onLogs?: (scope: "system" | "user", name: string) => Promise<ServiceLogs>;
}) {
  return (
    <>
      <ScopePanel
        title="System services"
        scope={snapshot.system}
        scopeName="system"
        allowedTargets={allowedTargets}
        onAction={onAction}
        onLogs={onLogs}
      />
      <ScopePanel
        title="User services"
        scope={snapshot.user}
        scopeName="user"
        allowedTargets={allowedTargets}
        onAction={onAction}
        onLogs={onLogs}
      />
    </>
  );
}
