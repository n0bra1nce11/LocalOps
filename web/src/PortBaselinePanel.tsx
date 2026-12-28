import { useState } from "react";
import { Pane } from "./ui";
import { useConfirmationDialog } from "./useConfirmationDialog";

export type PortBinding = {
  protocol: string;
  family: string;
  address: string;
  port: number;
  binding: "loopback" | "non_loopback";
};
export type PortBaselineView = {
  configured: boolean;
  bindings: PortBinding[];
  new: PortBinding[];
};

export default function PortBaselinePanel({
  view,
  error,
  onSave,
}: {
  view: PortBaselineView | null;
  error?: string;
  onSave: () => Promise<void>;
}) {
  const [open, setOpen] = useState(false);
  const [confirmation, setConfirmation] = useState("");
  const [busy, setBusy] = useState(false);
  const [actionError, setActionError] = useState("");
  const [status, setStatus] = useState("");
  const close = () => {
    setOpen(false);
    setConfirmation("");
  };
  const { dialogRef, onDialogKeyDown } = useConfirmationDialog(
    open,
    busy,
    close,
  );
  const save = async () => {
    if (busy || confirmation !== "SAVE PORT BASELINE") return;
    setBusy(true);
    setActionError("");
    try {
      await onSave();
      setStatus("Port baseline saved.");
      close();
    } catch {
      setActionError(
        "Could not save the port baseline. Try again when the port inventory is available.",
      );
    } finally {
      setBusy(false);
    }
  };
  return (
    <Pane title="Listening port baseline" description="Change detection">
      {error && (
        <p role="alert" className="status-error">
          {error}
        </p>
      )}
      {!error && !view && <p className="subtle">Loading port baseline…</p>}
      {view && !error && (
        <>
          <p className="subtle">
            {view.configured
              ? `${view.bindings.length} saved bindings. New bindings require two successful observations.`
              : "No baseline saved. Save the current local listening ports to begin change detection."}
          </p>
          {view.new.length > 0 ? (
            <ul>
              {view.new.map((binding) => (
                <li
                  key={`${binding.protocol}/${binding.family}/${binding.address}/${binding.port}`}
                >
                  <strong>
                    {binding.address}:{binding.port}
                  </strong>{" "}
                  · {binding.protocol.toUpperCase()} · {binding.family} ·{" "}
                  {binding.binding === "loopback" ? "Loopback" : "Non-loopback"}
                </li>
              ))}
            </ul>
          ) : (
            view.configured && <p>No new listening bindings detected.</p>
          )}
          <p className="subtle">
            A non-loopback binding is not confirmed external reachability.
          </p>
          <button
            className="button secondary"
            onClick={() => {
              setConfirmation("");
              setActionError("");
              setStatus("");
              setOpen(true);
            }}
          >
            {view.configured ? "Replace port baseline" : "Save port baseline"}
          </button>
        </>
      )}
      {actionError && (
        <p role="alert" className="status-error">
          {actionError}
        </p>
      )}
      {status && <p role="status">{status}</p>}
      {open && (
        <div className="dialog-backdrop">
          <div
            ref={dialogRef}
            onKeyDown={onDialogKeyDown}
            role="alertdialog"
            aria-modal="true"
            aria-labelledby="baseline-title"
            className="confirm-dialog"
          >
            <h2 id="baseline-title">Save the current port baseline?</h2>
            <p>
              This replaces the saved local listening bindings. Future new
              bindings will be marked after two successful observations.
            </p>
            <label htmlFor="baseline-confirm">
              Type SAVE PORT BASELINE to confirm
            </label>
            <input
              id="baseline-confirm"
              value={confirmation}
              onChange={(event) => setConfirmation(event.target.value)}
            />
            <div className="filters">
              <button
                className="button secondary"
                disabled={busy}
                onClick={close}
              >
                Cancel
              </button>
              <button
                className="button"
                disabled={busy || confirmation !== "SAVE PORT BASELINE"}
                onClick={() => void save()}
              >
                Confirm baseline
              </button>
            </div>
          </div>
        </div>
      )}
    </Pane>
  );
}
