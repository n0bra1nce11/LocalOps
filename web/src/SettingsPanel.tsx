import { Fragment, useEffect, useState } from "react";
import { version } from "../package.json";
import { Pane } from "./ui";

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
  const field = (
    id: string,
    label: string,
    key: "listen" | "collection_interval" | "history_retention",
    hint: string,
  ) => (
    <div className="field">
      <label htmlFor={id}>{label}</label>
      <input
        id={id}
        value={draft[key]}
        aria-describedby={`${id}-hint`}
        onChange={(event) => setDraft({ ...draft, [key]: event.target.value })}
        required
      />
      <small id={`${id}-hint`}>{hint}</small>
    </div>
  );
  const allowlists = [
    {
      label: "processes",
      items: view.active_process_termination_allowlist,
      show: (items: string[]) => items.join(", "),
    },
    {
      label: "containers",
      items: view.active_docker_lifecycle_allowlist,
      show: (items: string[]) => `${items.length} container IDs`,
    },
    {
      label: "services",
      items: view.active_service_lifecycle_allowlist,
      show: (items: string[]) => `${items.length} service targets`,
    },
  ];
  return (
    <>
      <form onSubmit={(event) => void save(event)} className="settings-form">
        <div className="grid-2">
          <Pane
            title="Application settings"
            description="Saved to a protected local TOML file. Restart LocalOps to apply changes."
          >
            <div className="fields">
              {field(
                "settings-listen",
                "Listening address",
                "listen",
                `Numeric loopback address and port, such as 127.0.0.1:9876. Active: ${current.active.listen}`,
              )}
              {field(
                "settings-interval",
                "Collection interval",
                "collection_interval",
                `1s to 1m. Active: ${current.active.collection_interval}`,
              )}
              {field(
                "settings-retention",
                "History retention",
                "history_retention",
                `1h to 720h. Active: ${current.active.history_retention}`,
              )}
              <div className="field">
                <label htmlFor="settings-landing">Start page</label>
                <select
                  id="settings-landing"
                  value={draft.dashboard_landing || "Overview"}
                  onChange={(event) =>
                    setDraft({
                      ...draft,
                      dashboard_landing: event.target.value,
                    })
                  }
                >
                  {["Overview", ...modules, "Settings"]
                    .filter(
                      (item) =>
                        !hidden.includes(item) && !disabled.includes(item),
                    )
                    .map((item) => (
                      <option key={item} value={item}>
                        {item}
                      </option>
                    ))}
                </select>
              </div>
            </div>
          </Pane>
          <Pane title="Modules" tone="cyan">
            <div className="check-columns">
              <fieldset className="checks">
                <legend>Show in navigation</legend>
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
                <small>
                  Hidden modules remain available through the local API.
                </small>
              </fieldset>
              <fieldset className="checks">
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
                <small>
                  Disabled modules have no API routes after restart. System,
                  Activity and Settings remain enabled.
                </small>
              </fieldset>
            </div>
          </Pane>
        </div>
        <div>
          {current.restart_required && (
            <p role="status" className="notice">
              Restart LocalOps to apply saved settings.
            </p>
          )}
          {error && (
            <p role="alert" className="error">
              {error}
            </p>
          )}
          {message && (
            <p role="status" className="message">
              {message}
            </p>
          )}
          <button className="button primary" type="submit" disabled={saving}>
            {saving ? "Saving…" : "Save settings"}
          </button>
        </div>
      </form>
      <div className="grid-2">
        <Pane
          title="Action allowlists"
          tone="yellow"
          description="LocalOps can only act on these targets. To change them, edit the protected TOML file and restart."
        >
          <dl className="facts">
            {allowlists.map(({ label, items, show }) => (
              <Fragment key={label}>
                <dt>{label}</dt>
                <dd>
                  {items?.length ? show(items) : "empty (actions disabled)"}
                </dd>
              </Fragment>
            ))}
          </dl>
        </Pane>
        <Pane title="About LocalOps" tone="cyan">
          <dl className="facts">
            <dt>version</dt>
            <dd>{version}</dd>
            <dt>interface</dt>
            <dd>Local web dashboard</dd>
            <dt>history</dt>
            <dd>Local SQLite database</dd>
          </dl>
          <p className="pane-foot">
            Startup command-line flags override saved values.
          </p>
        </Pane>
      </div>
    </>
  );
}
