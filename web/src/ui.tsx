import { useEffect, useRef, type ReactNode } from "react";

export type Tone = "green" | "cyan" | "yellow" | "red" | "plain";

export function Pane({
  title,
  tone = "green",
  meta,
  description,
  className = "",
  children,
}: {
  title: ReactNode;
  tone?: Tone;
  meta?: ReactNode;
  description?: ReactNode;
  className?: string;
  children?: ReactNode;
}) {
  return (
    <section className={`pane ${className}`}>
      <div className="pane-head">
        <h2 className={`tone-${tone}`}>{title}</h2>
        {meta && <div className="pane-meta">{meta}</div>}
      </div>
      {description && <p className="pane-note">{description}</p>}
      {children}
    </section>
  );
}

export function loadTone(percent: number | null, normal: Tone = "green"): Tone {
  if (percent === null) return "plain";
  return percent >= 90 ? "red" : percent >= 70 ? "yellow" : normal;
}

export function Meter({
  percent,
  tone,
}: {
  percent: number | null;
  tone?: Tone;
}) {
  return (
    <span
      className={`meter tone-${tone ?? loadTone(percent)}`}
      aria-hidden="true"
    >
      <span style={{ width: `${Math.max(0, Math.min(100, percent ?? 0))}%` }} />
    </span>
  );
}

export function MeterRow({
  label,
  percent,
  value,
  tone,
}: {
  label: ReactNode;
  percent: number | null;
  value: ReactNode;
  tone?: Tone;
}) {
  const shown = tone ?? loadTone(percent);
  return (
    <div className="meter-row">
      <span className="meter-label">{label}</span>
      <Meter percent={percent} tone={shown} />
      <span className={`meter-value tone-${shown}`}>{value}</span>
    </div>
  );
}

export function Stats({
  items,
}: {
  items: { label: string; value: ReactNode; tone?: Tone }[];
}) {
  return (
    <dl className="stats">
      {items.map((item) => (
        <div key={item.label}>
          <dt>{item.label}</dt>
          <dd className={`tone-${item.tone ?? "green"}`}>{item.value}</dd>
        </div>
      ))}
    </dl>
  );
}

// Results open above long tables, so bring them into view for the reader.
export function Reveal({ children }: { children: ReactNode }) {
  const ref = useRef<HTMLDivElement>(null);
  useEffect(() => {
    ref.current?.scrollIntoView?.({ block: "nearest" });
  }, []);
  return (
    <div ref={ref} className="reveal">
      {children}
    </div>
  );
}
