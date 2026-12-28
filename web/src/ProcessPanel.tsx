import { useMemo, useState } from "react";
import { formatBytes, formatPercent } from "./components";
import { loadTone, Meter, Pane, Stats } from "./ui";
import { useConfirmationDialog } from "./useConfirmationDialog";

export type Process = {
  pid: number;
  ppid: number;
  name: string;
  uid: number;
  owner: string;
  state: string;
  start_time: string;
  start_ticks?: number;
  cpu_percent: number | null;
  memory_bytes: number;
  memory_percent: number;
};

export type ProcessActionRequest = {
  pid: number;
  expected_name: string;
  expected_start_ticks: number;
  confirmation: string;
};

export function filterProcesses(items: Process[], query: string): Process[] {
  const term = query.trim().toLowerCase();
  return !term
    ? items
    : items.filter((item) =>
        [item.pid, item.ppid, item.name, item.owner, item.state].some((value) =>
          String(value).toLowerCase().includes(term),
        ),
      );
}

export default function ProcessPanel({
  processes,
  allowedNames = [],
  onTerminate,
}: {
  processes: Process[];
  allowedNames?: string[];
  onTerminate?: (request: ProcessActionRequest) => Promise<void>;
}) {
  const [query, setQuery] = useState("");
  const [sort, setSort] = useState<"cpu" | "memory" | "pid">("cpu");
  const [selected, setSelected] = useState<Process | null>(null);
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
  const visible = useMemo(
    () =>
      filterProcesses(processes, query).sort((a, b) =>
        sort === "pid"
          ? a.pid - b.pid
          : sort === "memory"
            ? b.memory_bytes - a.memory_bytes
            : (b.cpu_percent ?? -1) - (a.cpu_percent ?? -1),
      ),
    [processes, query, sort],
  );
  const act = async () => {
    if (
      !selected ||
      !onTerminate ||
      !selected.start_ticks ||
      confirmation !== `TERMINATE ${selected.pid}`
    )
      return;
    setBusy(true);
    setActionError("");
    setActionMessage("");
    try {
      await onTerminate({
        pid: selected.pid,
        expected_name: selected.name,
        expected_start_ticks: selected.start_ticks,
        confirmation,
      });
      setSelected(null);
      setConfirmation("");
      setActionMessage(`Termination requested for PID ${selected.pid}.`);
    } catch {
      setActionError("Termination was denied or the process changed.");
    } finally {
      setBusy(false);
    }
  };
  const inState = (state: string) =>
    processes.filter((item) => item.state === state).length;
  return (
    <>
      {processes.length > 0 && (
        <Stats
          items={[
            { label: "processes", value: processes.length },
            { label: "running", value: inState("running"), tone: "cyan" },
            { label: "sleeping", value: inState("sleeping"), tone: "plain" },
          ]}
        />
      )}
      <Pane
        title="Running processes"
        meta={
          <>
            <span>{visible.length} shown</span>
          </>
        }
        description={
          <>
            Local process inventory. Termination is limited to configured
            development process names.
          </>
        }
      >
        <div className="filters">
          <label>
            Search processes
            <input
              type="search"
              value={query}
              onChange={(event) => setQuery(event.target.value)}
              placeholder="Name, PID, owner, state"
            />
          </label>
          <label>
            Sort by
            <select
              value={sort}
              onChange={(event) => setSort(event.target.value as typeof sort)}
            >
              <option value="cpu">CPU usage</option>
              <option value="memory">Memory usage</option>
              <option value="pid">PID</option>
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
        {visible.length === 0 ? (
          <p className="empty">No processes match this search.</p>
        ) : (
          <div className="table-wrap" tabIndex={0}>
            <table>
              <thead>
                <tr>
                  <th>PID</th>
                  <th>Process</th>
                  <th>Owner</th>
                  <th>State</th>
                  <th>CPU</th>
                  <th>Memory</th>
                  <th>Started</th>
                  {onTerminate && <th>Action</th>}
                </tr>
              </thead>
              <tbody>
                {visible.map((process) => (
                  <tr key={process.pid}>
                    <td className="mono strong">{process.pid}</td>
                    <td>
                      {process.name}
                      <small className="subtle">Parent {process.ppid}</small>
                    </td>
                    <td>{process.owner}</td>
                    <td>{process.state}</td>
                    <td>
                      <div className="cell-meter">
                        <Meter percent={process.cpu_percent} />
                        <span
                          className={`tone-${loadTone(process.cpu_percent)}`}
                        >
                          {formatPercent(process.cpu_percent)}
                        </span>
                      </div>
                    </td>
                    <td>
                      {formatBytes(process.memory_bytes)}
                      <small className="subtle">
                        {formatPercent(process.memory_percent)}
                      </small>
                    </td>
                    <td>{new Date(process.start_time).toLocaleString()}</td>
                    {onTerminate && (
                      <td>
                        {allowedNames.includes(process.name) &&
                        process.pid > 2 &&
                        (process.start_ticks ?? 0) > 0 ? (
                          <button
                            className="button secondary"
                            aria-label={`Terminate PID ${process.pid}`}
                            onClick={() => {
                              setSelected(process);
                              setConfirmation("");
                              setActionError("");
                            }}
                          >
                            Terminate
                          </button>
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
              role="alertdialog"
              aria-modal="true"
              aria-labelledby="terminate-title"
              className="confirm-dialog"
            >
              <h2 id="terminate-title">Terminate {selected.name}?</h2>
              <p>
                PID {selected.pid} · {selected.owner}. This sends SIGTERM only
                if the process still matches its original identity.
              </p>
              <label htmlFor="terminate-confirm">
                Type TERMINATE {selected.pid} to confirm
              </label>
              <input
                id="terminate-confirm"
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
                  className="button danger"
                  disabled={
                    busy || confirmation !== `TERMINATE ${selected.pid}`
                  }
                  onClick={() => void act()}
                >
                  Confirm termination
                </button>
              </div>
            </div>
          </div>
        )}
      </Pane>
    </>
  );
}
