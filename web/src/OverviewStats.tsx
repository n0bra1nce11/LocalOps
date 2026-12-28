import type { ReactNode } from "react";
import { formatBytes } from "./components";
import { Pane, type Tone } from "./ui";

type ServiceCount = {
  status: string;
  running: number;
  failed: number;
  services?: { name: string; active_state: string }[];
};
type Props = {
  docker: { status: string; running: number } | null;
  services: { system: ServiceCount; user: ServiceCount } | null;
  rootUsage: {
    used_bytes: number;
    total_bytes: number;
    percent: number;
  } | null;
  listening?: number | null;
  portsError?: string;
  go: (page: "Docker" | "Services" | "Storage" | "Ports") => void;
  dockerLoading?: boolean;
  servicesLoading?: boolean;
  storageLoading?: boolean;
};

export default function OverviewStats({
  docker,
  services,
  rootUsage,
  listening = null,
  portsError,
  go,
  dockerLoading,
  servicesLoading,
  storageLoading,
}: Props) {
  const availableScopes = services
    ? [services.system, services.user].filter(
        (scope) => scope.status === "available",
      )
    : [];
  const running = availableScopes.reduce(
    (sum, scope) => sum + scope.running,
    0,
  );
  const failed = availableScopes.reduce((sum, scope) => sum + scope.failed, 0);
  const failedNames = availableScopes
    .flatMap((scope) => scope.services ?? [])
    .filter((service) => service.active_state === "failed")
    .map((service) => service.name);
  const serviceDetail = servicesLoading
    ? "Loading…"
    : !availableScopes.length
      ? "Unavailable"
      : availableScopes.length === 1
        ? "Partial service data"
        : "";
  return (
    <Pane title="Status" tone={failed ? "red" : "green"}>
      {failed > 0 && (
        <button className="fault" onClick={() => go("Services")}>
          ✗ {failedNames.slice(0, 3).join(", ") || `${failed} services`} failed
          {failedNames.length > 3 && ` and ${failedNames.length - 3} more`}
        </button>
      )}
      <StatusRow
        label="Running services"
        value={availableScopes.length ? running : "—"}
        detail={serviceDetail}
        onClick={() => go("Services")}
      />
      <StatusRow
        label="Failed services"
        value={availableScopes.length ? failed : "—"}
        tone={failed ? "red" : "green"}
        onClick={() => go("Services")}
      />
      <StatusRow
        label="Running containers"
        value={docker?.status === "available" ? docker.running : "—"}
        detail={
          dockerLoading
            ? "Loading…"
            : docker?.status === "permission_denied"
              ? "Permission denied"
              : docker?.status !== "available"
                ? "Unavailable"
                : ""
        }
        onClick={() => go("Docker")}
      />
      <StatusRow
        label="Listening ports"
        value={listening ?? "—"}
        tone="cyan"
        detail={portsError}
        onClick={() => go("Ports")}
      />
      <StatusRow
        label="Root storage used"
        value={rootUsage ? `${Math.round(rootUsage.percent)}%` : "—"}
        tone="cyan"
        detail={
          storageLoading
            ? "Loading…"
            : rootUsage
              ? `${formatBytes(rootUsage.used_bytes)} of ${formatBytes(rootUsage.total_bytes)}`
              : "Unavailable"
        }
        onClick={() => go("Storage")}
      />
    </Pane>
  );
}

function StatusRow({
  label,
  value,
  detail,
  tone = "green",
  onClick,
}: {
  label: string;
  value: ReactNode;
  detail?: string;
  tone?: Tone;
  onClick: () => void;
}) {
  return (
    <button className="row-link" onClick={onClick}>
      <span>
        {label}
        {detail && <small>{detail}</small>}
      </span>
      <strong className={`tone-${tone}`}>{value}</strong>
    </button>
  );
}
