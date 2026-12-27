import { useEffect, useState } from "react";
import { version } from "../package.json";

export type SettingsValues = {
  listen: string;
  collection_interval: string;
  history_retention: string;
  dashboard_landing?: string;
  hidden_modules?: string;
  disabled_modules?: string;
};
export type SettingsView = {
  active: SettingsValues;
  saved: SettingsValues;
  restart_required: boolean;
  active_process_termination_allowlist?: string[];
  active_docker_lifecycle_allowlist?: string[];
  active_service_lifecycle_allowlist?: string[];
};

export default function SettingsPanel({
  view,
  onSave,
}: {
  view: SettingsView;
  onSave: (values: SettingsValues) => Promise<SettingsView>;
}) {
  const [draft, setDraft] = useState(view.saved);
  const [current, setCurrent] = useState(view);
  const [saving, setSaving] = useState(false);
  const [error, setError] = useState("");
  const [message, setMessage] = useState("");
  useEffect(() => {
    setDraft(view.saved);
    setCurrent(view);
  }, [view]);
  const save = async (event: React.FormEvent) => {
    event.preventDefault();
    setSaving(true);
    setError("");
    setMessage("");
    try {
      const updated = await onSave(draft);
      setCurrent(updated);
      setDraft(updated.saved);
      setMessage(
        updated.restart_required
          ? "Settings saved. Restart LocalOps to apply changes."
          : "Settings saved.",
      );
    } catch {
      setError("Settings could not be saved. Check the values and try again.");
    } finally {
      setSaving(false);
    }
  };
  const modules = [
    "System",
    "Ports",
    "Processes",
    "Docker",
    "Services",
    "Storage",
    "Network",
    "Activity",
  ];
  const hidden = draft.hidden_modules?.split(",").filter(Boolean) ?? [];
  const disabled = draft.disabled_modules?.split(",").filter(Boolean) ?? [];
  const toggleModule = (module: string) =>
    setDraft({
      ...draft,
      hidden_modules: modules
        .filter((item) =>
          item !== module ? hidden.includes(item) : !hidden.includes(item),
        )
        .join(","),
    });
  const available = [
    "Ports",
    "Processes",
    "Docker",
    "Services",
    "Storage",
    "Network",
  ];
  const toggleAvailability = (module: string) =>
    setDraft({
      ...draft,
      disabled_modules: available
        .filter((item) =>
          item !== module ? disabled.includes(item) : !disabled.includes(item),
        )
        .join(","),
    });
  return (
    <section className="panel">
      <div className="panel-heading">
        <div>
          <h2>Application settings</h2>
          <p>Changes are stored in a protected local TOML file.</p>
        </div>
      </div>
      {current.restart_required && (
        <p role="status" className="badge warn">
          Restart LocalOps to apply saved settings.
        </p>
      )}
      <p>
        Active: {current.active.listen} · refresh{" "}
        {current.active.collection_interval} · history{" "}
        {current.active.history_retention}
      </p>
      <form onSubmit={(event) => void save(event)} className="settings-form">
        <label htmlFor="settings-listen">Listening address</label>
        <input
          id="settings-listen"
          value={draft.listen}
          onChange={(event) =>
            setDraft({ ...draft, listen: event.target.value })
          }
          required
        />
        <small>
          Numeric loopback address and port, such as 127.0.0.1:9876.
        </small>
        <label htmlFor="settings-interval">Collection interval</label>
        <input
          id="settings-interval"
          value={draft.collection_interval}
          onChange={(event) =>
            setDraft({ ...draft, collection_interval: event.target.value })
          }
          required
        />
        <small>1s to 1m.</small>
        <label htmlFor="settings-retention">History retention</label>
        <input
          id="settings-retention"
          value={draft.history_retention}
          onChange={(event) =>
            setDraft({ ...draft, history_retention: event.target.value })
          }
          required
        />
        <small>1h to 720h.</small>
        <label htmlFor="settings-landing">Start page</label>
        <select
          id="settings-landing"
          value={draft.dashboard_landing || "Overview"}
          onChange={(event) =>
            setDraft({ ...draft, dashboard_landing: event.target.value })
          }
        >
          {["Overview", ...modules, "Settings"]
            .filter(
              (item) => !hidden.includes(item) && !disabled.includes(item),
            )
            .map((item) => (
              <option key={item} value={item}>
                {item}
              </option>
            ))}
        </select>
        <fieldset>
          <legend>Show modules in navigation</legend>
          {modules.map((module) => (
            <label key={module}>
              <input
                type="checkbox"
                checked={!hidden.includes(module)}
                disabled={draft.dashboard_landing === module}
                onChange={() => toggleModule(module)}
              />
              {module}
            </label>
          ))}
        </fieldset>
        <small>
          Hidden modules remain available through the local API. Restart to
          apply navigation changes.
        </small>
        <fieldset>
          <legend>Enable optional modules</legend>
          {available.map((module) => (
            <label key={module}>
              <input
                type="checkbox"
                checked={!disabled.includes(module)}
                disabled={draft.dashboard_landing === module}
                onChange={() => toggleAvailability(module)}
              />
              {module}
            </label>
          ))}
        </fieldset>
        <small>
          Disabled modules have no API routes after restart. System, Activity
          and Settings remain enabled.
        </small>
        <button className="button primary" type="submit" disabled={saving}>
          {saving ? "Saving…" : "Save settings"}
        </button>
      </form>
      {error && (
        <p role="alert" className="error">
          {error}
        </p>
      )}
      {message && <p role="status">{message}</p>}
      <p className="subtle">
        Startup command-line flags override corresponding saved values. A
        changed listening address takes effect after restart.
      </p>
      <p className="subtle">
        Process termination allowlist:{" "}
        {view.active_process_termination_allowlist?.length
          ? view.active_process_termination_allowlist.join(", ")
          : "empty (actions disabled)"}
        . Edit the protected TOML file to change it, then restart.
      </p>
      <p className="subtle">
        Docker lifecycle allowlist:{" "}
        {view.active_docker_lifecycle_allowlist?.length
          ? `${view.active_docker_lifecycle_allowlist.length} container IDs`
          : "empty (actions disabled)"}
        . Edit the protected TOML file to change it, then restart.
      </p>
      <p className="subtle">
        Service lifecycle allowlist:{" "}
        {view.active_service_lifecycle_allowlist?.length
          ? `${view.active_service_lifecycle_allowlist.length} service targets`
          : "empty (actions disabled)"}
        . Edit the protected TOML file to change it, then restart.
      </p>
      <div className="settings-about">
        <h2>About LocalOps</h2>
        <dl className="detail-grid">
          <div>
            <dt>Dashboard version</dt>
            <dd>{version}</dd>
          </div>
          <div>
            <dt>Interface</dt>
            <dd>Local web dashboard</dd>
          </div>
          <div>
            <dt>History storage</dt>
            <dd>Local SQLite database</dd>
          </div>
        </dl>
      </div>
    </section>
  );
}
