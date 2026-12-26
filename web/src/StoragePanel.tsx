import { useMemo, useState } from "react";
import { formatBytes } from "./components";
import PartitionPanel, { type Partition } from "./PartitionPanel";

export type Mount = {
  source: string;
  filesystem: string;
  mount_point: string;
  status: "available" | "unavailable";
  usage: {
    total_bytes: number;
    used_bytes: number;
    available_bytes: number;
    percent: number;
  } | null;
  io?: {
    reads: number;
    read_bytes: number;
    writes: number;
    write_bytes: number;
  } | null;
};

export type HomeScan = {
  items: { name: string; bytes: number; files: number }[];
  entries: number;
  complete: boolean;
};

export function filterMounts(mounts: Mount[], query: string): Mount[] {
  const term = query.trim().toLowerCase();
  return !term
    ? mounts
    : mounts.filter((mount) =>
        [mount.source, mount.filesystem, mount.mount_point].some((value) =>
          value.toLowerCase().includes(term),
        ),
      );
}

export type MountSort = "point" | "used" | "capacity";
export function sortMounts(mounts: Mount[], sort: MountSort): Mount[] {
  return [...mounts].sort((a, b) => {
    if (sort === "point") return a.mount_point.localeCompare(b.mount_point);
    const aValue = sort === "used" ? a.usage?.used_bytes : a.usage?.total_bytes;
    const bValue = sort === "used" ? b.usage?.used_bytes : b.usage?.total_bytes;
    return (
      (bValue ?? -1) - (aValue ?? -1) ||
      a.mount_point.localeCompare(b.mount_point)
    );
  });
}

export default function StoragePanel({
  mounts,
  onScanHome,
  onLoadPartitions,
}: {
  mounts: Mount[];
  onScanHome?: () => Promise<HomeScan>;
  onLoadPartitions?: () => Promise<Partition[]>;
}) {
  const [query, setQuery] = useState("");
  const [sort, setSort] = useState<MountSort>("point");
  const [scan, setScan] = useState<HomeScan | null>(null);
  const [scanError, setScanError] = useState("");
  const [scanLoading, setScanLoading] = useState(false);
  const loadScan = async () => {
    if (!onScanHome) return;
    setScanLoading(true);
    setScanError("");
    setScan(null);
    try {
      setScan(await onScanHome());
    } catch {
      setScanError("Home directory scan is unavailable.");
    } finally {
      setScanLoading(false);
    }
  };
  const visible = useMemo(
    () => sortMounts(filterMounts(mounts, query), sort),
    [mounts, query, sort],
  );
  return (
    <>
      <section className="panel">
        <div className="panel-heading">
          <div>
            <h2>Mounted filesystems</h2>
            <p>
              Capacity and availability reported by the local operating system.
            </p>
          </div>
          <span className="count">{visible.length} shown</span>
        </div>
        <div className="filters">
          <label>
            Search mounts
            <input
              type="search"
              value={query}
              onChange={(event) => setQuery(event.target.value)}
              placeholder="Mount point, device, filesystem"
            />
          </label>
          <label>
            Sort mounts
            <select
              value={sort}
              onChange={(event) => setSort(event.target.value as MountSort)}
            >
              <option value="point">Mount point</option>
              <option value="used">Most used</option>
              <option value="capacity">Largest capacity</option>
            </select>
          </label>
        </div>
        {visible.length === 0 ? (
          <p className="empty">No mounts match this search.</p>
        ) : (
          <div className="table-wrap" tabIndex={0}>
            <table>
              <thead>
                <tr>
                  <th>Mount point</th>
                  <th>Source</th>
                  <th>Filesystem</th>
                  <th>Used</th>
                  <th>Available</th>
                  <th>Capacity</th>
                  <th>Read since boot</th>
                  <th>Written since boot</th>
                </tr>
              </thead>
              <tbody>
                {visible.map((mount, index) => (
                  <tr key={`${mount.mount_point}-${index}`}>
                    <td className="mono strong">{mount.mount_point}</td>
                    <td className="mono">{mount.source}</td>
                    <td>{mount.filesystem}</td>
                    <td>
                      {mount.usage ? (
                        <div className="usage-cell">
                          <span>
                            {formatBytes(mount.usage.used_bytes)} ·{" "}
                            {Math.round(mount.usage.percent)}%
                          </span>
                          <span className="progress">
                            <span
                              style={{
                                width: `${Math.min(100, Math.max(0, mount.usage.percent))}%`,
                              }}
                            />
                          </span>
                        </div>
                      ) : (
                        "Unavailable"
                      )}
                    </td>
                    <td>
                      {mount.usage
                        ? formatBytes(mount.usage.available_bytes)
                        : "Unavailable"}
                    </td>
                    <td>
                      {mount.usage
                        ? formatBytes(mount.usage.total_bytes)
                        : "Unavailable"}
                    </td>
                    <td>
                      {mount.io
                        ? formatBytes(mount.io.read_bytes)
                        : "Unavailable"}
                    </td>
                    <td>
                      {mount.io
                        ? formatBytes(mount.io.write_bytes)
                        : "Unavailable"}
                    </td>
                  </tr>
                ))}
              </tbody>
            </table>
          </div>
        )}
      </section>
      {onLoadPartitions && <PartitionPanel onLoad={onLoadPartitions} />}
      {onScanHome && (
        <section className="panel">
          <div className="panel-heading">
            <div>
              <h2>Home directory breakdown</h2>
              <p>
                On-demand metadata scan. Limited to 10,000 entries, four levels
                and two seconds. Symbolic links are skipped.
              </p>
            </div>
          </div>
          <button
            className="button secondary"
            disabled={scanLoading}
            onClick={() => void loadScan()}
            aria-label="Scan home directory"
          >
            {scanLoading ? "Scanning…" : "Scan home directory"}
          </button>
          {scanError && (
            <p role="alert" className="error">
              {scanError}
            </p>
          )}
          {scan && (
            <>
              <p>
                {scan.complete
                  ? `Scanned ${scan.entries} entries.`
                  : `Partial result after ${scan.entries} entries; a scan limit or unreadable directory was reached.`}
              </p>
              {scan.items.length === 0 ? (
                <p className="empty">No files were counted.</p>
              ) : (
                <div className="table-wrap" tabIndex={0}>
                  <table>
                    <thead>
                      <tr>
                        <th>Top-level entry</th>
                        <th>Files</th>
                        <th>Size scanned</th>
                      </tr>
                    </thead>
                    <tbody>
                      {[...scan.items]
                        .sort((a, b) => b.bytes - a.bytes)
                        .map((item) => (
                          <tr key={item.name}>
                            <td className="mono">{item.name}</td>
                            <td>{item.files}</td>
                            <td>{formatBytes(item.bytes)}</td>
                          </tr>
                        ))}
                    </tbody>
                  </table>
                </div>
              )}
            </>
          )}
        </section>
      )}
    </>
  );
}
