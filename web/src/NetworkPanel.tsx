import { useMemo, useState } from "react";
import { formatBytes } from "./components";
import HistoryPlot from "./HistoryPlot";
import { Pane } from "./ui";

export type NetworkHistorySample = {
  at: string;
  name: string;
  download_bytes_per_second: number | null;
  upload_bytes_per_second: number | null;
};

export type NetworkInterface = {
  name: string;
  status: "up" | "down";
  addresses: string[];
  counters_available: boolean;
  received_bytes: number;
  transmitted_bytes: number;
  download_bytes_per_second: number | null;
  upload_bytes_per_second: number | null;
};

export function filterInterfaces(
  items: NetworkInterface[],
  query: string,
): NetworkInterface[] {
  const term = query.trim().toLowerCase();
  return !term
    ? items
    : items.filter((item) =>
        [item.name, ...item.addresses].some((value) =>
          value.toLowerCase().includes(term),
        ),
      );
}

export type InterfaceSort = "name" | "received" | "transmitted";
export function sortInterfaces(
  items: NetworkInterface[],
  sort: InterfaceSort,
): NetworkInterface[] {
  return [...items].sort((a, b) => {
    if (sort === "name") return a.name.localeCompare(b.name);
    const aValue = a.counters_available
      ? sort === "received"
        ? a.received_bytes
        : a.transmitted_bytes
      : -1;
    const bValue = b.counters_available
      ? sort === "received"
        ? b.received_bytes
        : b.transmitted_bytes
      : -1;
    return bValue - aValue || a.name.localeCompare(b.name);
  });
}

function rate(value: number | null): string {
  return value === null ? "Unavailable" : `${formatBytes(value)}/s`;
}

export default function NetworkPanel({
  interfaces,
  onHistory,
}: {
  interfaces: NetworkInterface[];
  onHistory?: (name: string) => Promise<NetworkHistorySample[]>;
}) {
  const [query, setQuery] = useState("");
  const [sort, setSort] = useState<InterfaceSort>("name");
  const [selected, setSelected] = useState("");
  const [history, setHistory] = useState<NetworkHistorySample[] | null>(null);
  const [historyError, setHistoryError] = useState("");
  const [loading, setLoading] = useState(false);
  const visible = useMemo(
    () => sortInterfaces(filterInterfaces(interfaces, query), sort),
    [interfaces, query, sort],
  );
  const selectedName = selected || interfaces[0]?.name || "";
  const loadHistory = async () => {
    if (!onHistory || !selectedName) return;
    setLoading(true);
    setHistoryError("");
    setHistory(null);
    try {
      setHistory(await onHistory(selectedName));
    } catch {
      setHistoryError("Bandwidth history is unavailable.");
    } finally {
      setLoading(false);
    }
  };
  const chartData =
    history?.map((item) => ({
      at: item.at,
      download: item.download_bytes_per_second,
      upload: item.upload_bytes_per_second,
    })) ?? [];
  return (
    <>
      {interfaces.some((item) => item.status === "up") && (
        <div className="grid-3">
          {interfaces
            .filter((item) => item.status === "up")
            .sort(
              (a, b) =>
                b.received_bytes +
                b.transmitted_bytes -
                a.received_bytes -
                a.transmitted_bytes,
            )
            .slice(0, 3)
            .map((item) => (
              <Pane key={item.name} title={item.name} tone="cyan">
                <dl className="facts compact">
                  <dt>↓ download</dt>
                  <dd>{rate(item.download_bytes_per_second)}</dd>
                  <dt>↑ upload</dt>
                  <dd>{rate(item.upload_bytes_per_second)}</dd>
                </dl>
              </Pane>
            ))}
        </div>
      )}
      <Pane
        title="Local network interfaces"
        meta={
          <>
            <span>{visible.length} shown</span>
          </>
        }
        description={
          <>
            Addresses and transfer counters from this machine. No remote
            discovery.
          </>
        }
      >
        <div className="filters">
          <label>
            Search interfaces
            <input
              type="search"
              value={query}
              onChange={(event) => setQuery(event.target.value)}
              placeholder="Name or address"
            />
          </label>
          <label>
            Sort interfaces
            <select
              value={sort}
              onChange={(event) => setSort(event.target.value as InterfaceSort)}
            >
              <option value="name">Name</option>
              <option value="received">Most received</option>
              <option value="transmitted">Most transmitted</option>
            </select>
          </label>
        </div>
        {visible.length === 0 ? (
          <p className="empty">No interfaces match this search.</p>
        ) : (
          <div className="table-wrap" tabIndex={0}>
            <table>
              <thead>
                <tr>
                  <th>Interface</th>
                  <th>Status</th>
                  <th>Addresses</th>
                  <th>Received</th>
                  <th>Transmitted</th>
                  <th>Download</th>
                  <th>Upload</th>
                </tr>
              </thead>
              <tbody>
                {visible.map((item) => (
                  <tr key={item.name}>
                    <td className="mono strong">{item.name}</td>
                    <td>
                      <span
                        className={`badge ${item.status === "up" ? "safe" : ""}`}
                      >
                        {item.status}
                      </span>
                    </td>
                    <td className="wrap">
                      {item.addresses.length
                        ? item.addresses.join(", ")
                        : "Unavailable"}
                    </td>
                    <td>
                      {item.counters_available
                        ? formatBytes(item.received_bytes)
                        : "Unavailable"}
                    </td>
                    <td>
                      {item.counters_available
                        ? formatBytes(item.transmitted_bytes)
                        : "Unavailable"}
                    </td>
                    <td>{rate(item.download_bytes_per_second)}</td>
                    <td>{rate(item.upload_bytes_per_second)}</td>
                  </tr>
                ))}
              </tbody>
            </table>
          </div>
        )}
      </Pane>
      {onHistory && (
        <Pane
          title="Bandwidth history"
          tone="cyan"
          meta={<>{history && <span>{history.length} samples</span>}</>}
          description={
            <>Saved local interface samples, collected about once per minute.</>
          }
        >
          <div className="filters">
            <label>
              Interface
              <select
                value={selectedName}
                onChange={(event) => {
                  setSelected(event.target.value);
                  setHistory(null);
                }}
              >
                {interfaces.map((item) => (
                  <option key={item.name} value={item.name}>
                    {item.name}
                  </option>
                ))}
              </select>
            </label>
            <button
              className="button secondary"
              aria-label="Load bandwidth history"
              disabled={loading || !selectedName}
              onClick={() => void loadHistory()}
            >
              {loading ? "Loading…" : "Load history"}
            </button>
          </div>
          {historyError && (
            <p role="alert" className="error">
              {historyError}
            </p>
          )}
          {history &&
            (history.length < 2 ? (
              <p className="empty">Waiting for another saved sample.</p>
            ) : (
              <HistoryPlot
                data={chartData}
                filled={{ key: "download", name: "Download" }}
                line={{ key: "upload", name: "Upload" }}
                format={(value) => `${formatBytes(value)}/s`}
              />
            ))}
        </Pane>
      )}
    </>
  );
}
