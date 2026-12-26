import { formatBytes } from "./components";

type ServiceCount = { status: string; running: number; failed: number };
type Props = {
  docker: { status: string; running: number } | null;
  services: { system: ServiceCount; user: ServiceCount } | null;
  rootUsage: {
    used_bytes: number;
    total_bytes: number;
    percent: number;
  } | null;
  go: (page: "Docker" | "Services" | "Storage") => void;
  dockerLoading?: boolean;
  servicesLoading?: boolean;
  storageLoading?: boolean;
};

export default function OverviewStats({
  docker,
  services,
  rootUsage,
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
  const serviceDetail =
    services && availableScopes.length === 1
      ? "Partial service data"
      : "Open service inventory →";
  return (
    <div className="overview-grid">
      <button className="panel link-panel" onClick={() => go("Docker")}>
        <strong>Running containers</strong>
        <span>{docker?.status === "available" ? docker.running : "—"}</span>
        <small>
          {dockerLoading
            ? "Loading…"
            : docker?.status === "permission_denied"
              ? "Permission denied"
              : docker?.status === "unavailable" || !docker
                ? "Unavailable"
                : "Open Docker →"}
        </small>
      </button>
      <button className="panel link-panel" onClick={() => go("Services")}>
        <strong>Running services</strong>
        <span>
          {availableScopes.length
            ? availableScopes.reduce((sum, scope) => sum + scope.running, 0)
            : "—"}
        </span>
        <small>
          {servicesLoading
            ? "Loading…"
            : availableScopes.length
              ? serviceDetail
              : "Unavailable"}
        </small>
      </button>
      <button className="panel link-panel" onClick={() => go("Services")}>
        <strong>Failed services</strong>
        <span>
          {availableScopes.length
            ? availableScopes.reduce((sum, scope) => sum + scope.failed, 0)
            : "—"}
        </span>
        <small>
          {servicesLoading
            ? "Loading…"
            : availableScopes.length
              ? serviceDetail
              : "Unavailable"}
        </small>
      </button>
      <button className="panel link-panel" onClick={() => go("Storage")}>
        <strong>Root storage used</strong>
        <span>{rootUsage ? `${Math.round(rootUsage.percent)}%` : "—"}</span>
        <small>
          {storageLoading
            ? "Loading…"
            : rootUsage
              ? `${formatBytes(rootUsage.used_bytes)} of ${formatBytes(rootUsage.total_bytes)}`
              : "Unavailable"}
        </small>
      </button>
    </div>
  );
}
