import { useMemo, useState } from "react";
import { formatBytes } from "./components";

export type Partition = {
  name: string;
  device: string;
  number: number;
  major_minor: string;
  size_bytes: number | null;
};

export default function PartitionPanel({
  onLoad,
}: {
  onLoad: () => Promise<Partition[]>;
}) {
  const [items, setItems] = useState<Partition[] | null>(null);
  const [query, setQuery] = useState("");
  const [sort, setSort] = useState<"name" | "capacity">("name");
  const [loading, setLoading] = useState(false);
  const [error, setError] = useState("");
  const visible = useMemo(
    () =>
      [...(items ?? [])]
        .filter((item) =>
          [item.name, item.device, item.major_minor].some((value) =>
            value.toLowerCase().includes(query.trim().toLowerCase()),
          ),
        )
        .sort((a, b) =>
          sort === "capacity"
            ? (b.size_bytes ?? -1) - (a.size_bytes ?? -1) ||
              a.name.localeCompare(b.name)
            : a.name.localeCompare(b.name),
        ),
    [items, query, sort],
  );
  const load = async () => {
    setLoading(true);
    setError("");
    try {
      setItems(await onLoad());
    } catch {
      setItems(null);
      setError("Partition inventory is unavailable.");
    } finally {
      setLoading(false);
    }
  };
  return (
    <section className="panel">
      <div className="panel-heading">
        <div>
          <h2>Disk partitions</h2>
          <p>
            Local sysfs inventory, including partitions that are not mounted.
            Capacity is unavailable when sysfs cannot provide it.
          </p>
        </div>
        {items && <span className="count">{visible.length} shown</span>}
      </div>
      <button
        className="button secondary"
        aria-label="Load partition inventory"
        disabled={loading}
        onClick={() => void load()}
      >
        {loading
          ? "Loading…"
          : items
            ? "Refresh partitions"
            : "Load partitions"}
      </button>
      {error && (
        <p role="alert" className="error">
          {error}
        </p>
      )}
      {items && (
        <>
          <div className="filters">
            <label>
              Search partitions
              <input
                type="search"
                value={query}
                onChange={(event) => setQuery(event.target.value)}
                placeholder="Device or major:minor"
              />
            </label>
            <label>
              Sort partitions
              <select
                value={sort}
                onChange={(event) => setSort(event.target.value as typeof sort)}
              >
                <option value="name">Name</option>
                <option value="capacity">Largest capacity</option>
              </select>
            </label>
          </div>
          {visible.length === 0 ? (
            <p className="empty">No partitions match this search.</p>
          ) : (
            <div className="table-wrap" tabIndex={0}>
              <table>
                <thead>
                  <tr>
                    <th>Device</th>
                    <th>Partition</th>
                    <th>Major:minor</th>
                    <th>Capacity</th>
                  </tr>
                </thead>
                <tbody>
                  {visible.map((item) => (
                    <tr key={item.name}>
                      <td className="mono strong">{item.device}</td>
                      <td>{item.number}</td>
                      <td className="mono">
                        {item.major_minor || "Unavailable"}
                      </td>
                      <td>
                        {item.size_bytes === null
                          ? "Unavailable"
                          : formatBytes(item.size_bytes)}
                      </td>
                    </tr>
                  ))}
                </tbody>
              </table>
            </div>
          )}
        </>
      )}
    </section>
  );
}
