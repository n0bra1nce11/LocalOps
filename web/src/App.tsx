import { useEffect, useMemo, useRef, useState } from "react";
import {
  filterSockets,
  formatPercent,
  formatUptime,
  SystemPanel,
  type DiskUsage,
  type Socket,
  type SystemSnapshot,
} from "./components";
import ChangeTimeline, { type ChangeEvent } from "./ChangeTimeline";
import AlertPanel, { type AlertView, type AlertRules } from "./AlertPanel";
import PortBaselinePanel, { type PortBaselineView } from "./PortBaselinePanel";
import ProcessPanel, {
  type Process,
  type ProcessActionRequest,
} from "./ProcessPanel";
import StoragePanel, { type Mount, type HomeScan } from "./StoragePanel";
import { type Partition } from "./PartitionPanel";
import HistoryPlot from "./HistoryPlot";
import { Pane, Stats } from "./ui";
import OverviewStats from "./OverviewStats";
import NetworkPanel, {
  type NetworkInterface,
  type NetworkHistorySample,
} from "./NetworkPanel";
import ActivityPanel, { outcomeBadge, type AuditEvent } from "./ActivityPanel";
import ServicePanel, {
  type ServiceSnapshot,
  type ServiceActionRequest,
  type ServiceLogs,
} from "./ServicePanel";
import DockerPanel, {
  type DockerSnapshot,
  type DockerActionRequest,
  type DockerStats,
  type DockerDetails,
  type DockerLogs,
  type DockerStorage,
} from "./DockerPanel";
import { dockerMappingsForSocket, localHTTPURL } from "./portMappings";
import SettingsPanel, {
  type SettingsValues,
  type SettingsView,
} from "./SettingsPanel";

type Page =
  | "Overview"
  | "System"
  | "Ports"
  | "Processes"
  | "Docker"
  | "Services"
  | "Storage"
  | "Network"
  | "Activity"
  | "Settings";
type AuthState = "checking" | "signed_out" | "signed_in";
type ActionToastState = { kind: "success" | "error"; message: string };
type HistoryPoint = { at: string; cpu: number | null; memoryBytes: number };
type HistorySample = {
  at: string;
  cpu_percent: number | null;
  memory_used_bytes: number;
  swap_used_bytes: number;
};

const navigation: Page[] = [
  "Overview",
  "System",
  "Ports",
  "Processes",
  "Docker",
  "Services",
  "Storage",
  "Network",
  "Activity",
  "Settings",
];

async function readJSON<T>(path: string, init?: RequestInit): Promise<T> {
  const response = await fetch(path, {
    credentials: "same-origin",
    cache: "no-store",
    ...init,
  });
  if (!response.ok) throw new Error(`${response.status}`);
  return (await response.json()) as T;
}

function DockerPortCell({
  socket,
  docker,
}: {
  socket: Socket;
  docker: DockerSnapshot | null;
}) {
  const mappings = dockerMappingsForSocket(socket, docker);
  return (
    <td>
      {docker?.status === "available"
        ? mappings.length
          ? mappings.map((item) => <div key={item}>{item}</div>)
          : "—"
        : "Unavailable"}
    </td>
  );
}

function OpenHTTPCell({ socket }: { socket: Socket }) {
  const url = localHTTPURL(socket);
  return (
    <td>
      {url ? (
        <a
          className="button secondary"
          href={url}
          target="_blank"
          rel="noopener noreferrer"
          aria-label={`Open port ${socket.port} as HTTP on localhost`}
        >
          Open as HTTP
        </a>
      ) : (
        <span className="subtle">Unavailable</span>
      )}
    </td>
  );
}

function PortsPanel({
  sockets,
  docker,
}: {
  sockets: Socket[];
  docker: DockerSnapshot | null;
}) {
  const [query, setQuery] = useState("");
  const [binding, setBinding] = useState<"all" | Socket["binding"]>("all");
  const [descending, setDescending] = useState(false);
  const visible = useMemo(
    () =>
      filterSockets(sockets, query, binding).sort((a, b) =>
        descending ? b.port - a.port : a.port - b.port,
      ),
    [sockets, query, binding, descending],
  );
  const dockerTime = docker?.timestamp ? Date.parse(docker.timestamp) : NaN;
  const dockerAge =
    docker?.status === "available" && Number.isFinite(dockerTime)
      ? Math.max(0, Math.floor((Date.now() - dockerTime) / 1000))
      : null;
  const listening = sockets.filter((socket) => socket.state === "LISTEN");
  const exposed = listening.filter(
    (socket) => socket.binding === "non_loopback",
  ).length;
  return (
    <>
      {sockets.length > 0 && (
        <Stats
          items={[
            { label: "listening", value: listening.length },
            {
              label: "loopback only",
              value: listening.length - exposed,
              tone: "cyan",
            },
            {
              label: "beyond loopback",
              value: exposed,
              tone: exposed ? "yellow" : "plain",
            },
          ]}
        />
      )}
      <Pane
        title="Local socket inventory"
        meta={
          <>
            <span>{visible.length} shown</span>
          </>
        }
        description={
          <>
            Non-loopback binding does not confirm external reachability. Open as
            HTTP uses localhost; HTTP availability is not checked.{" "}
            {dockerAge === null
              ? "Docker inventory unavailable."
              : `Docker snapshot ${dockerAge}s old.${dockerAge > 30 ? " Mappings may be stale." : ""}`}
          </>
        }
      >
        <div className="filters">
          <label>
            Search ports or processes
            <input
              type="search"
              value={query}
              onChange={(event) => setQuery(event.target.value)}
              placeholder="Port, address, PID, process"
            />
          </label>
          <label>
            Binding
            <select
              value={binding}
              onChange={(event) =>
                setBinding(event.target.value as typeof binding)
              }
            >
              <option value="all">All bindings</option>
              <option value="loopback">Loopback</option>
              <option value="non_loopback">Non-loopback</option>
            </select>
          </label>
          <button
            className="button secondary"
            onClick={() => setDescending(!descending)}
          >
            Port {descending ? "↓" : "↑"}
          </button>
        </div>
        {visible.length === 0 ? (
          <p className="empty">No local sockets match these filters.</p>
        ) : (
          <div className="table-wrap" tabIndex={0}>
            <table>
              <thead>
                <tr>
                  <th>Port</th>
                  <th>Protocol</th>
                  <th>State</th>
                  <th>Address</th>
                  <th>Binding</th>
                  <th>Process</th>
                  <th>Docker mapping</th>
                  <th>Open</th>
                </tr>
              </thead>
              <tbody>
                {visible.map((socket, index) => (
                  <tr
                    key={`${socket.protocol}-${socket.address}-${socket.port}-${index}`}
                  >
                    <td className="mono strong">{socket.port}</td>
                    <td>
                      {socket.protocol.toUpperCase()} · {socket.family}
                    </td>
                    <td>{socket.state}</td>
                    <td className="mono">{socket.address}</td>
                    <td>
                      <span
                        className={`badge ${socket.binding === "loopback" ? "safe" : "warn"}`}
                      >
                        {socket.binding === "loopback"
                          ? "Loopback"
                          : "Non-loopback"}
                      </span>
                    </td>
                    <td>
                      {socket.process_name ?? "Unavailable"}
                      {socket.pid !== null ? ` · ${socket.pid}` : ""}
                    </td>
                    <DockerPortCell socket={socket} docker={docker} />
                    <OpenHTTPCell socket={socket} />
                  </tr>
                ))}
              </tbody>
            </table>
          </div>
        )}
      </Pane>
    </>
  );
}

export default function App() {
  const [auth, setAuth] = useState<AuthState>("checking");
  const [csrf, setCSRF] = useState("");
  const [password, setPassword] = useState("");
  const [authError, setAuthError] = useState("");
  const [signOutError, setSignOutError] = useState("");
  const [page, setPage] = useState<Page>("Overview");
  const landingApplied = useRef(false);
  const disabledRef = useRef(new Set<string>());
  const [theme, setTheme] = useState<"dark" | "light">(() =>
    typeof localStorage === "undefined"
      ? "dark"
      : localStorage.getItem("localops-theme") === "light"
        ? "light"
        : "dark",
  );
  const [system, setSystem] = useState<SystemSnapshot | null>(null);
  const [sockets, setSockets] = useState<Socket[]>([]);
  const [portsLoaded, setPortsLoaded] = useState(false);
  const [portBaseline, setPortBaseline] = useState<PortBaselineView | null>(
    null,
  );
  const [portBaselineError, setPortBaselineError] = useState("");
  const [alerts, setAlerts] = useState<AlertView | null>(null);
  const [alertsError, setAlertsError] = useState("");
  const [timeline, setTimeline] = useState<ChangeEvent[]>([]);
  const [timelineError, setTimelineError] = useState("");
  const [processes, setProcesses] = useState<Process[]>([]);
  const [processesLoaded, setProcessesLoaded] = useState(false);
  const [mounts, setMounts] = useState<Mount[]>([]);
  const [storageLoaded, setStorageLoaded] = useState(false);
  const [interfaces, setInterfaces] = useState<NetworkInterface[]>([]);
  const [events, setEvents] = useState<AuditEvent[]>([]);
  const [services, setServices] = useState<ServiceSnapshot | null>(null);
  const [docker, setDocker] = useState<DockerSnapshot | null>(null);
  const [settings, setSettings] = useState<SettingsView | null>(null);
  const [activityLoaded, setActivityLoaded] = useState(false);
  const [systemError, setSystemError] = useState("");
  const [portsError, setPortsError] = useState("");
  const [processError, setProcessError] = useState("");
  const [storageError, setStorageError] = useState("");
  const [networkError, setNetworkError] = useState("");
  const [activityError, setActivityError] = useState("");
  const [servicesError, setServicesError] = useState("");
  const [dockerError, setDockerError] = useState("");
  const [settingsError, setSettingsError] = useState("");
  const [history, setHistory] = useState<HistoryPoint[]>([]);
  const [actionToast, setActionToast] = useState<ActionToastState | null>(null);

  useEffect(() => {
    document.documentElement.dataset.theme = theme;
    localStorage.setItem("localops-theme", theme);
  }, [theme]);
  useEffect(() => {
    if (!actionToast) return;
    const timer = window.setTimeout(() => setActionToast(null), 6000);
    return () => window.clearTimeout(timer);
  }, [actionToast]);
  useEffect(() => {
    let active = true;
    readJSON<{ csrf: string }>("/api/v1/session")
      .then((value) => {
        if (active) {
          setCSRF(value.csrf);
          setAuth("signed_in");
        }
      })
      .catch(() => {
        if (active) setAuth("signed_out");
      });
    return () => {
      active = false;
    };
  }, []);
  useEffect(() => {
    if (auth !== "signed_in") return;
    let active = true;
    const applySystem = (value: SystemSnapshot) => {
      if (!active) return;
      setSystem(value);
      setSystemError("");
      setHistory((points) =>
        [
          ...points,
          {
            at: value.timestamp,
            cpu: value.cpu_percent,
            memoryBytes:
              value.memory_total_bytes - value.memory_available_bytes,
          },
        ].slice(-1000),
      );
    };
    const loadSystem = async () => {
      try {
        const value = await readJSON<SystemSnapshot>("/api/v1/system");
        applySystem(value);
      } catch (error) {
        if (active)
          setSystemError(
            error instanceof Error && error.message === "401"
              ? "Session expired. Sign in again."
              : "System data is unavailable.",
          );
      }
    };
    const loadPorts = async () => {
      if (disabledRef.current.has("Ports")) return;
      try {
        const value = await readJSON<Socket[]>("/api/v1/ports");
        if (active) {
          setSockets(value);
          setPortsLoaded(true);
          setPortsError("");
        }
      } catch {
        if (active) setPortsError("Port inventory is unavailable.");
      }
    };
    const loadPortBaseline = async () => {
      if (disabledRef.current.has("Ports")) return;
      try {
        const value = await readJSON<PortBaselineView>(
          "/api/v1/ports/baseline",
        );
        if (active) {
          setPortBaseline(value);
          setPortBaselineError("");
        }
      } catch {
        if (active) setPortBaselineError("Port baseline unavailable.");
      }
    };
    const loadAlerts = async () => {
      try {
        const value = await readJSON<AlertView>("/api/v1/alerts");
        if (active) {
          setAlerts(value);
          setAlertsError("");
        }
      } catch {
        if (active) setAlertsError("Alerts unavailable.");
      }
    };
    const loadTimeline = async () => {
      try {
        const value = await readJSON<ChangeEvent[]>(
          "/api/v1/timeline?hours=168&limit=100",
        );
        if (active) {
          setTimeline(value);
          setTimelineError("");
        }
      } catch {
        if (active) setTimelineError("Change timeline unavailable.");
      }
    };
    const loadProcesses = async () => {
      if (disabledRef.current.has("Processes")) return;
      try {
        const value = await readJSON<Process[]>("/api/v1/processes");
        if (active) {
          setProcesses(value);
          setProcessesLoaded(true);
          setProcessError("");
        }
      } catch {
        if (active) setProcessError("Process inventory is unavailable.");
      }
    };
    const loadStorage = async () => {
      if (disabledRef.current.has("Storage")) return;
      try {
        const value = await readJSON<Mount[]>("/api/v1/storage");
        if (active) {
          setMounts(value);
          setStorageLoaded(true);
          setStorageError("");
        }
      } catch {
        if (active) setStorageError("Storage information is unavailable.");
      }
    };
    const loadNetwork = async () => {
      if (disabledRef.current.has("Network")) return;
      try {
        const value = await readJSON<NetworkInterface[]>("/api/v1/network");
        if (active) {
          setInterfaces(value);
          setNetworkError("");
        }
      } catch {
        if (active) setNetworkError("Network information is unavailable.");
      }
    };
    const loadActivity = async () => {
      try {
        const value = await readJSON<AuditEvent[]>("/api/v1/activity");
        if (active) {
          setEvents(value);
          setActivityLoaded(true);
          setActivityError("");
        }
      } catch {
        if (active) setActivityError("Activity is unavailable.");
      }
    };
    const loadServices = async () => {
      if (disabledRef.current.has("Services")) return;
      try {
        const value = await readJSON<ServiceSnapshot>("/api/v1/services");
        if (active) {
          setServices(value);
          setServicesError("");
        }
      } catch {
        if (active) setServicesError("Service information is unavailable.");
      }
    };
    const loadDocker = async () => {
      if (disabledRef.current.has("Docker")) return;
      try {
        const value = await readJSON<DockerSnapshot>("/api/v1/docker");
        if (active) {
          setDocker(value);
          setDockerError("");
        }
      } catch {
        if (active) setDockerError("Docker information is unavailable.");
      }
    };
    const loadSettings = async () => {
      try {
        const value = await readJSON<SettingsView>("/api/v1/settings");
        if (active) {
          disabledRef.current = new Set(
            value.active.disabled_modules?.split(",").filter(Boolean) ?? [],
          );
          setSettings(value);
          setSettingsError("");
          if (!landingApplied.current) {
            landingApplied.current = true;
            const landing = value.active.dashboard_landing as Page;
            if (navigation.includes(landing))
              setPage((current) =>
                current === "Overview" ? landing : current,
              );
          }
        }
      } catch {
        if (active) setSettingsError("Settings are unavailable.");
      }
    };
    const loadHistory = async () => {
      try {
        const values = await readJSON<HistorySample[]>(
          "/api/v1/history?limit=1000",
        );
        if (active)
          setHistory((current) => {
            const byTime = new Map(current.map((point) => [point.at, point]));
            for (const value of values)
              byTime.set(value.at, {
                at: value.at,
                cpu: value.cpu_percent,
                memoryBytes: value.memory_used_bytes,
              });
            return [...byTime.values()]
              .sort((a, b) => Date.parse(a.at) - Date.parse(b.at))
              .slice(-1000);
          });
      } catch {
        /* Live samples remain visible when history is unavailable. */
      }
    };
    void loadSystem();
    void loadPorts();
    void loadPortBaseline();
    void loadAlerts();
    void loadTimeline();
    void loadProcesses();
    void loadStorage();
    void loadNetwork();
    void loadActivity();
    void loadServices();
    void loadDocker();
    void loadSettings();
    void loadHistory();
    let systemTimer: number | undefined;
    let stream: EventSource | undefined;
    if (typeof EventSource !== "undefined") {
      stream = new EventSource("/api/v1/system/events");
      stream.addEventListener("system", (event) => {
        try {
          applySystem(
            JSON.parse((event as MessageEvent).data) as SystemSnapshot,
          );
        } catch {
          setSystemError("Live system update was invalid.");
        }
      });
      stream.addEventListener("unavailable", () =>
        setSystemError("System data is unavailable."),
      );
      stream.onerror = () => {
        stream?.close();
        if (systemTimer === undefined)
          systemTimer = window.setInterval(() => {
            void loadSystem();
          }, 2000);
      };
    } else
      systemTimer = window.setInterval(() => {
        void loadSystem();
      }, 2000);
    const portsTimer = window.setInterval(() => {
      void loadPorts();
    }, 5000);
    const baselineTimer = window.setInterval(() => {
      void loadPortBaseline();
    }, 15000);
    const alertsTimer = window.setInterval(() => {
      void loadAlerts();
    }, 30000);
    const timelineTimer = window.setInterval(() => {
      void loadTimeline();
    }, 30000);
    const processTimer = window.setInterval(() => {
      void loadProcesses();
    }, 5000);
    const storageTimer = window.setInterval(() => {
      void loadStorage();
    }, 30000);
    const networkTimer = window.setInterval(() => {
      void loadNetwork();
    }, 2000);
    const activityTimer = window.setInterval(() => {
      void loadActivity();
    }, 30000);
    const servicesTimer = window.setInterval(() => {
      void loadServices();
    }, 30000);
    const dockerTimer = window.setInterval(() => {
      void loadDocker();
    }, 30000);
    return () => {
      active = false;
      stream?.close();
      if (systemTimer !== undefined) window.clearInterval(systemTimer);
      window.clearInterval(portsTimer);
      window.clearInterval(baselineTimer);
      window.clearInterval(alertsTimer);
      window.clearInterval(timelineTimer);
      window.clearInterval(processTimer);
      window.clearInterval(storageTimer);
      window.clearInterval(networkTimer);
      window.clearInterval(activityTimer);
      window.clearInterval(servicesTimer);
      window.clearInterval(dockerTimer);
    };
  }, [auth]);

  const signIn = async (event: React.FormEvent) => {
    event.preventDefault();
    setAuthError("");
    try {
      const value = await readJSON<{ csrf: string }>("/api/v1/login", {
        method: "POST",
        headers: { "Content-Type": "application/json" },
        body: JSON.stringify({ password }),
      });
      setPassword("");
      setCSRF(value.csrf);
      setAuth("signed_in");
    } catch {
      setPassword("");
      setAuthError(
        "Sign in failed. Check your passphrase or wait before trying again.",
      );
    }
  };
  const signOut = async () => {
    setSignOutError("");
    try {
      const response = await fetch("/api/v1/logout", {
        method: "POST",
        credentials: "same-origin",
        headers: { "X-CSRF-Token": csrf },
      });
      if (!response.ok && response.status !== 401)
        throw new Error("logout failed");
      setAuth("signed_out");
      setCSRF("");
      setActionToast(null);
      setSystem(null);
      setSockets([]);
      setPortsLoaded(false);
      setPortBaseline(null);
      setPortBaselineError("");
      setAlerts(null);
      setAlertsError("");
      setTimeline([]);
      setTimelineError("");
      setProcesses([]);
      setProcessesLoaded(false);
      setMounts([]);
      setInterfaces([]);
      setEvents([]);
      setActivityLoaded(false);
      setServices(null);
      setDocker(null);
      setSettings(null);
      setHistory([]);
      setPage("Overview");
    } catch {
      setSignOutError("Sign out failed. Try again.");
    }
  };
  const savePortBaseline = async () => {
    const value = await readJSON<PortBaselineView>("/api/v1/ports/baseline", {
      method: "POST",
      headers: { "Content-Type": "application/json", "X-CSRF-Token": csrf },
      body: JSON.stringify({ confirmation: "SAVE PORT BASELINE" }),
    });
    setPortBaseline(value);
    setPortBaselineError("");
  };
  const saveAlertRules = async (rules: AlertRules) => {
    const value = await readJSON<AlertView>("/api/v1/alerts/rules", {
      method: "PUT",
      headers: { "Content-Type": "application/json", "X-CSRF-Token": csrf },
      body: JSON.stringify(rules),
    });
    setAlerts(value);
    setAlertsError("");
  };
  const acknowledgeAlert = async (rule: string, target: string) => {
    const value = await readJSON<AlertView>("/api/v1/alerts/acknowledge", {
      method: "POST",
      headers: { "Content-Type": "application/json", "X-CSRF-Token": csrf },
      body: JSON.stringify({ rule, target }),
    });
    setAlerts(value);
    setAlertsError("");
  };
  const saveSettings = async (
    values: SettingsValues,
  ): Promise<SettingsView> => {
    const updated = await readJSON<SettingsView>("/api/v1/settings", {
      method: "PUT",
      headers: { "Content-Type": "application/json", "X-CSRF-Token": csrf },
      body: JSON.stringify(values),
    });
    setSettings(updated);
    return updated;
  };
  const submitAction = async (
    path: string,
    request: unknown,
    success: string,
    failure: string,
  ): Promise<void> => {
    try {
      const response = await fetch(path, {
        method: "POST",
        credentials: "same-origin",
        headers: { "Content-Type": "application/json", "X-CSRF-Token": csrf },
        body: JSON.stringify(request),
      });
      if (!response.ok) throw new Error(`action denied: ${response.status}`);
    } catch (error) {
      setActionToast({ kind: "error", message: failure });
      throw error;
    }
    setActionToast({ kind: "success", message: success });
  };
  const terminateProcess = async (
    request: ProcessActionRequest,
  ): Promise<void> => {
    await submitAction(
      "/api/v1/processes/terminate",
      request,
      `Termination requested for PID ${request.pid}.`,
      "Process termination was denied or unavailable.",
    );
    try {
      setProcesses(await readJSON<Process[]>("/api/v1/processes"));
      setProcessError("");
    } catch {
      setProcessError(
        "Process inventory could not be refreshed after the action.",
      );
    }
  };
  const performDockerAction = async (
    request: DockerActionRequest,
  ): Promise<void> => {
    await submitAction(
      "/api/v1/docker/action",
      request,
      `Docker ${request.operation} requested.`,
      "Docker action was denied or unavailable.",
    );
    try {
      setDocker(await readJSON<DockerSnapshot>("/api/v1/docker"));
      setDockerError("");
    } catch {
      setDockerError(
        "Docker inventory could not be refreshed after the action.",
      );
    }
  };
  const readDockerStats = (id: string): Promise<DockerStats> =>
    readJSON<DockerStats>(`/api/v1/docker/stats?id=${encodeURIComponent(id)}`);
  const readDockerDetails = (id: string): Promise<DockerDetails> =>
    readJSON<DockerDetails>(
      `/api/v1/docker/details?id=${encodeURIComponent(id)}`,
    );
  const readDockerLogs = (id: string): Promise<DockerLogs> =>
    readJSON<DockerLogs>(`/api/v1/docker/logs?id=${encodeURIComponent(id)}`);
  const readDockerStorage = (): Promise<DockerStorage> =>
    readJSON<DockerStorage>("/api/v1/docker/storage");
  const readPartitions = (): Promise<Partition[]> =>
    readJSON<Partition[]>("/api/v1/storage/partitions");
  const performServiceAction = async (
    request: ServiceActionRequest,
  ): Promise<void> => {
    await submitAction(
      "/api/v1/services/action",
      request,
      `Service ${request.operation} requested.`,
      "Service action was denied or unavailable.",
    );
    try {
      setServices(await readJSON<ServiceSnapshot>("/api/v1/services"));
      setServicesError("");
    } catch {
      setServicesError(
        "Service inventory could not be refreshed after the action.",
      );
    }
  };
  const readServiceLogs = (
    scope: "system" | "user",
    name: string,
  ): Promise<ServiceLogs> =>
    readJSON<ServiceLogs>(
      `/api/v1/services/logs?scope=${scope}&name=${encodeURIComponent(name)}`,
    );
  const readNetworkHistory = (name: string): Promise<NetworkHistorySample[]> =>
    readJSON<NetworkHistorySample[]>(
      `/api/v1/network/history?name=${encodeURIComponent(name)}&limit=1000`,
    );
  const readHomeScan = (): Promise<HomeScan> =>
    readJSON<HomeScan>("/api/v1/storage/home-scan");

  if (auth === "checking")
    return (
      <main className="auth-screen">
        <div className="auth-card">
          <h1>LocalOps</h1>
          <p>Checking your local session…</p>
        </div>
      </main>
    );
  if (auth === "signed_out")
    return (
      <main className="auth-screen">
        <form className="auth-card" onSubmit={signIn}>
          <h1>LocalOps</h1>
          <p>Sign in to view this machine.</p>
          <label htmlFor="password">Passphrase</label>
          <input
            id="password"
            type="password"
            autoComplete="current-password"
            value={password}
            onChange={(event) => setPassword(event.target.value)}
            required
          />
          {authError && (
            <p role="alert" className="error">
              {authError}
            </p>
          )}
          <button className="button primary" type="submit">
            Sign in
          </button>
          <small>{window.location.host} · no external telemetry</small>
        </form>
      </main>
    );

  const stale =
    system !== null &&
    Date.now() - new Date(system.timestamp).getTime() > 10000;
  const withheld = [
    ...(settings?.active.hidden_modules?.split(",") ?? []),
    ...(settings?.active.disabled_modules?.split(",") ?? []),
  ];
  const status = (
    <OverviewStats
      docker={docker}
      services={services}
      rootUsage={
        mounts.find((mount) => mount.mount_point === "/")?.usage ?? null
      }
      listening={
        portsLoaded ? sockets.filter((s) => s.state === "LISTEN").length : null
      }
      portsError={portsError}
      dockerLoading={!docker && !dockerError}
      servicesLoading={!services && !servicesError}
      storageLoading={!storageLoaded && !storageError}
      go={setPage}
    />
  );
  const chart = (
    <>
      <HistoryChart
        points={history}
        memoryTotalBytes={system?.memory_total_bytes ?? null}
      />
      <ChangeTimeline
        events={timeline}
        error={timelineError}
        onNavigate={(target) => setPage(target as Page)}
      />
    </>
  );
  const otherTheme = theme === "dark" ? "light" : "dark";
  return (
    <div className="app-shell">
      <a className="skip-link" href="#main-content">
        Skip to main content
      </a>
      <header className="menubar">
        <div className="brand">
          localops@<span>{system?.hostname ?? "localhost"}</span>
        </div>
        <nav aria-label="Main navigation">
          {navigation
            .filter((name) => !withheld.includes(name))
            .map((name) => (
              <button
                key={name}
                aria-current={page === name ? "page" : undefined}
                className={`nav-item ${page === name ? "selected" : ""}`}
                onClick={() => setPage(name)}
              >
                {name}
              </button>
            ))}
        </nav>
        <div className="top-actions">
          <button
            className="button"
            aria-label={`Switch to ${otherTheme} theme`}
            onClick={() => setTheme(otherTheme)}
          >
            {otherTheme}
          </button>
          <button className="button" onClick={() => void signOut()}>
            Sign out
          </button>
        </div>
      </header>
      <main className="workspace" id="main-content" tabIndex={-1}>
        <div className="topbar">
          <h1>{page}</h1>
          <div
            className={`status-row ${systemError || stale || !system ? "degraded" : ""}`}
          >
            {systemError
              ? systemError
              : stale
                ? "Data is stale"
                : system
                  ? `Live data · updated ${new Date(system.timestamp).toLocaleTimeString()}`
                  : "Loading live data…"}
          </div>
        </div>
        {signOutError && (
          <p role="alert" className="error">
            {signOutError}
          </p>
        )}
        <div className="content">
          {page === "Overview" && (
            <>
              <AlertPanel
                view={alerts}
                error={alertsError}
                onAcknowledge={acknowledgeAlert}
              />
              {system ? (
                <SystemPanel
                  snapshot={system}
                  disks={overviewDisks(mounts)}
                  history={chart}
                >
                  {status}
                </SystemPanel>
              ) : (
                <p className="empty">
                  {systemError || "Loading system metrics…"}
                </p>
              )}
              {!system && status}
              {!system && chart}
              <div className="grid-2">
                <OverviewExtras
                  processes={processes}
                  events={events}
                  processesLoaded={processesLoaded}
                  activityLoaded={activityLoaded}
                  processError={processError}
                  activityError={activityError}
                  go={setPage}
                />
              </div>
            </>
          )}
          {page === "System" &&
            (system ? (
              <>
                <SystemPanel snapshot={system} showCores />
                <HistoryChart
                  points={history}
                  memoryTotalBytes={system.memory_total_bytes}
                />
                <ChangeTimeline
                  events={timeline}
                  error={timelineError}
                  onNavigate={(target) => setPage(target as Page)}
                />
              </>
            ) : (
              <div className="empty">
                {systemError || "Loading system metrics…"}
              </div>
            ))}
          {page === "Ports" && (
            <>
              {portsError && (
                <p role="alert" className="error">
                  {portsError}
                </p>
              )}
              <PortBaselinePanel
                view={portBaseline}
                error={portBaselineError}
                onSave={savePortBaseline}
              />
              <PortsPanel sockets={sockets} docker={docker} />
            </>
          )}
          {page === "Processes" && (
            <>
              {processError && (
                <p role="alert" className="error">
                  {processError}
                </p>
              )}
              <ProcessPanel
                processes={processes}
                allowedNames={
                  settings?.active_process_termination_allowlist ?? []
                }
                onTerminate={
                  settings?.active_process_termination_allowlist?.length
                    ? terminateProcess
                    : undefined
                }
              />
            </>
          )}
          {page === "Storage" && (
            <>
              {storageError && (
                <p role="alert" className="error">
                  {storageError}
                </p>
              )}
              <StoragePanel
                mounts={mounts}
                onScanHome={readHomeScan}
                onLoadPartitions={readPartitions}
              />
            </>
          )}
          {page === "Network" && (
            <>
              {networkError && (
                <p role="alert" className="error">
                  {networkError}
                </p>
              )}
              <NetworkPanel
                interfaces={interfaces}
                onHistory={readNetworkHistory}
              />
            </>
          )}
          {page === "Services" && (
            <>
              {servicesError && (
                <p role="alert" className="error">
                  {servicesError}
                </p>
              )}
              {services ? (
                <ServicePanel
                  snapshot={services}
                  allowedTargets={
                    settings?.active_service_lifecycle_allowlist ?? []
                  }
                  onAction={
                    settings?.active_service_lifecycle_allowlist?.length
                      ? performServiceAction
                      : undefined
                  }
                  onLogs={readServiceLogs}
                />
              ) : (
                <section className="empty">
                  {servicesError || "Loading services…"}
                </section>
              )}
            </>
          )}
          {page === "Docker" && (
            <>
              {dockerError && (
                <p role="alert" className="error">
                  {dockerError}
                </p>
              )}
              {docker ? (
                <DockerPanel
                  snapshot={docker}
                  allowedIDs={settings?.active_docker_lifecycle_allowlist ?? []}
                  onAction={
                    settings?.active_docker_lifecycle_allowlist?.length
                      ? performDockerAction
                      : undefined
                  }
                  onStats={readDockerStats}
                  onDetails={readDockerDetails}
                  onLogs={readDockerLogs}
                  onStorage={readDockerStorage}
                />
              ) : (
                <section className="empty">
                  {dockerError || "Loading Docker…"}
                </section>
              )}
            </>
          )}
          {page === "Activity" && (
            <>
              {activityError && (
                <p role="alert" className="error">
                  {activityError}
                </p>
              )}
              <ActivityPanel events={events} />
            </>
          )}
          {page === "Settings" && (
            <>
              <AlertPanel
                view={alerts}
                error={alertsError}
                editable
                onSave={saveAlertRules}
                onAcknowledge={acknowledgeAlert}
              />
              {settings ? (
                <SettingsPanel view={settings} onSave={saveSettings} />
              ) : (
                <section className="empty">
                  {settingsError || "Loading settings…"}
                </section>
              )}
            </>
          )}
        </div>
      </main>
      <footer className="statusbar">
        <span>{window.location.host}</span>
        <span>
          Collection interval:{" "}
          {settings?.active.collection_interval ??
            (settingsError ? "unavailable" : "loading…")}
        </span>
        {system && <span>{system.os}</span>}
        {system && <span>up {formatUptime(system.uptime_seconds)}</span>}
      </footer>
      {actionToast && (
        <div
          className={`action-toast ${actionToast.kind}`}
          role={actionToast.kind === "error" ? "alert" : "status"}
        >
          {actionToast.message}
        </div>
      )}
    </div>
  );
}

function overviewDisks(mounts: Mount[]): DiskUsage[] {
  const seen = new Set<string>();
  return [...mounts]
    .sort(
      (a, b) =>
        Number(b.mount_point === "/") - Number(a.mount_point === "/") ||
        (b.usage?.total_bytes ?? 0) - (a.usage?.total_bytes ?? 0),
    )
    .flatMap((mount) => {
      if (!mount.usage || seen.has(mount.source)) return [];
      seen.add(mount.source);
      return [{ ...mount.usage, mount_point: mount.mount_point }];
    })
    .slice(0, 3);
}

function HistoryChart({
  points,
  memoryTotalBytes,
}: {
  points: HistoryPoint[];
  memoryTotalBytes: number | null;
}) {
  const data = points.map((point) => ({
    at: point.at,
    cpu: point.cpu,
    memory:
      memoryTotalBytes && memoryTotalBytes > 0
        ? (100 * point.memoryBytes) / memoryTotalBytes
        : null,
  }));
  return (
    <Pane
      title={
        <>
          History: <span className="tone-green">CPU</span> /{" "}
          <span className="tone-cyan">memory</span>
        </>
      }
      tone="plain"
      meta={<span>{points.length} samples</span>}
    >
      {points.length < 2 ? (
        <p className="empty">Waiting for another sample…</p>
      ) : (
        <HistoryPlot
          data={data}
          filled={{ key: "cpu", name: "CPU" }}
          line={{ key: "memory", name: "Memory" }}
          percent
          format={(value) => `${Math.round(value)}%`}
        />
      )}
    </Pane>
  );
}

function OverviewExtras({
  processes,
  events,
  processesLoaded,
  activityLoaded,
  processError,
  activityError,
  go,
}: {
  processes: Process[];
  events: AuditEvent[];
  processesLoaded: boolean;
  activityLoaded: boolean;
  processError: string;
  activityError: string;
  go: (page: Page) => void;
}) {
  const top = [...processes]
    .sort((a, b) => (b.cpu_percent ?? -1) - (a.cpu_percent ?? -1))
    .slice(0, 5);
  return (
    <>
      <Pane
        title="Top processes"
        tone="yellow"
        meta={
          <button className="link" onClick={() => go("Processes")}>
            all processes
          </button>
        }
      >
        {top.length ? (
          <ul className="lines">
            {top.map((item) => (
              <li key={item.pid} className="with-lead">
                <span className="muted">{item.pid}</span>
                <span>{item.name}</span>
                <strong className="tone-green">
                  {formatPercent(item.cpu_percent)}
                </strong>
              </li>
            ))}
          </ul>
        ) : (
          <p className="empty">
            {processError ||
              (processesLoaded
                ? "No processes visible."
                : "Loading processes…")}
          </p>
        )}
      </Pane>
      <Pane
        title="Recent activity"
        tone="cyan"
        meta={
          <button className="link" onClick={() => go("Activity")}>
            all activity
          </button>
        }
      >
        {events.length ? (
          <ul className="lines">
            {events.slice(0, 6).map((event, index) => (
              <li key={`${event.at}-${index}`} className="with-lead">
                <span
                  className="muted"
                  title={new Date(event.at).toLocaleString()}
                >
                  {new Date(event.at).toLocaleTimeString([], {
                    hour: "2-digit",
                    minute: "2-digit",
                  })}
                </span>
                <span>{event.type}</span>
                <span className={`badge ${outcomeBadge(event.outcome)}`}>
                  {event.outcome}
                </span>
              </li>
            ))}
          </ul>
        ) : (
          <p className="empty">
            {activityError ||
              (activityLoaded ? "No activity recorded." : "Loading activity…")}
          </p>
        )}
      </Pane>
    </>
  );
}
