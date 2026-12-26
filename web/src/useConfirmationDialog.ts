import { useEffect, useRef, type KeyboardEvent } from "react";

// Keeps keyboard focus inside an active management confirmation and returns it
// to the action button when the confirmation closes.
export function useConfirmationDialog(
  open: boolean,
  busy: boolean,
  onCancel: () => void,
) {
  const dialogRef = useRef<HTMLDivElement>(null);

  useEffect(() => {
    if (!open) return;
    const previous =
      document.activeElement instanceof HTMLElement
        ? document.activeElement
        : null;
    const dialog = dialogRef.current;
    const firstInput = dialog?.querySelector<HTMLInputElement>("input");
    firstInput?.focus();
    const containFocus = (event: FocusEvent) => {
      if (
        dialog &&
        event.target instanceof Node &&
        !dialog.contains(event.target)
      )
        firstInput?.focus();
    };
    document.addEventListener("focusin", containFocus);
    return () => {
      document.removeEventListener("focusin", containFocus);
      previous?.focus();
    };
  }, [open]);

  const onDialogKeyDown = (event: KeyboardEvent<HTMLDivElement>) => {
    if (event.key === "Escape") {
      event.preventDefault();
      if (!busy) onCancel();
      return;
    }
    if (event.key !== "Tab") return;
    const controls = Array.from(
      dialogRef.current?.querySelectorAll<HTMLElement>(
        "input:not(:disabled), button:not(:disabled), a[href]",
      ) ?? [],
    );
    if (controls.length === 0) return;
    const first = controls[0];
    const last = controls[controls.length - 1];
    if (event.shiftKey && document.activeElement === first) {
      event.preventDefault();
      last.focus();
    } else if (!event.shiftKey && document.activeElement === last) {
      event.preventDefault();
      first.focus();
    }
  };

  return { dialogRef, onDialogKeyDown };
}
