import { useEffect, useState } from "react";
import { Pane } from "./ui";
export type AlertRules = {
  disk_high: boolean;
  service_failed: boolean;
  container_unhealthy: boolean;
  desktop: boolean;
};
export type AlertItem = {
  rule: string;
  target: string;
  state: string;
  acknowledged: boolean;
};
export type AlertView = {
  rules: AlertRules;
  active: AlertItem[];
  desktop_status?: string;
};
export default function AlertPanel({
  view,
  error,
  editable = false,
  onSave,
  onAcknowledge,
}: {
  view: AlertView | null;
  error?: string;
  editable?: boolean;
  onSave?: (rules: AlertRules) => Promise<void>;
  onAcknowledge?: (rule: string, target: string) => Promise<void>;
}) {
  const [draft, setDraft] = useState<AlertRules>({
    disk_high: false,
    service_failed: false,
    container_unhealthy: false,
    desktop: false,
  });
  const [busy, setBusy] = useState(false);
  const [dirty, setDirty] = useState(false);
  const [message, setMessage] = useState("");
  useEffect(() => {
    if (view && !dirty) setDraft(view.rules);
  }, [view, dirty]);
  const save = async () => {
    if (!onSave || busy) return;
    setBusy(true);
    setMessage("");
    try {
      await onSave(draft);
      setDirty(false);
      setMessage("Alert rules saved.");
    } catch {
      setMessage("Alert rules could not be saved.");
    } finally {
      setBusy(false);
    }
  };
  const ack = async (item: AlertItem) => {
    if (!onAcknowledge || busy) return;
    setBusy(true);
    setMessage("");
    try {
      await onAcknowledge(item.rule, item.target);
      setMessage("Alert acknowledged.");
    } catch {
      setMessage("Alert could not be acknowledged.");
    } finally {
      setBusy(false);
    }
  };
  return (
    <Pane
      title={editable ? "Alert rules" : "Active alerts"}
      description={
        editable
          ? "Rules and desktop delivery are opt-in. New conditions require two observations."
          : "Local conditions requiring attention. Acknowledgement silences this episode."
      }
    >
      {error && <p role="alert">{error}</p>}
      {!view && !error && <p>Loading alerts…</p>}
      {view && (
        <>
          {editable && (
            <div className="stack">
              {(
                [
                  ["disk_high", "Disk usage above 90%"],
                  ["service_failed", "Failed services"],
                  ["container_unhealthy", "Unhealthy containers"],
                  ["desktop", "Desktop notifications"],
                ] as const
              ).map(([key, label]) => (
                <label key={key}>
                  <input
                    type="checkbox"
                    checked={draft[key]}
                    onChange={(event) => {
                      setDraft({ ...draft, [key]: event.target.checked });
                      setDirty(true);
                    }}
                  />{" "}
                  {label}
                </label>
              ))}
              <button
                className="button"
                disabled={busy || !onSave}
                onClick={() => void save()}
              >
                Save alert rules
              </button>
              <p className="subtle">
                Desktop delivery: {view.desktop_status ?? "off"}. Delivery
                requires a user session notification service.
              </p>
            </div>
          )}
          {view.active.length === 0 ? (
            <p>No active alerts.</p>
          ) : (
            <ul>
              {view.active.map((item) => (
                <li key={`${item.rule}/${item.target}`}>
                  <strong>{item.target}</strong> ·{" "}
                  {item.rule.replaceAll("_", " ")} ·{" "}
                  {item.acknowledged ? "Acknowledged" : "Needs review"}
                  {!item.acknowledged && onAcknowledge && (
                    <button
                      className="button secondary"
                      disabled={busy}
                      onClick={() => void ack(item)}
                      aria-label={`Acknowledge ${item.target}`}
                    >
                      Acknowledge
                    </button>
                  )}
                </li>
              ))}
            </ul>
          )}
        </>
      )}
      {message && (
        <p role={message.includes("could not") ? "alert" : "status"}>
          {message}
        </p>
      )}
    </Pane>
  );
}
