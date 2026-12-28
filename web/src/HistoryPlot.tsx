import {
  Area,
  CartesianGrid,
  ComposedChart,
  Line,
  ResponsiveContainer,
  Tooltip,
  XAxis,
  YAxis,
} from "recharts";

type Series = { key: string; name: string };

export default function HistoryPlot({
  data,
  filled,
  line,
  percent = false,
  format = (value) => String(value),
}: {
  data: { at: string; [key: string]: string | number | null }[];
  filled: Series;
  line: Series;
  percent?: boolean;
  format?: (value: number) => string;
}) {
  const first = Date.parse(data[0]?.at ?? "");
  const last = Date.parse(data[data.length - 1]?.at ?? "");
  const multiDay = last - first > 24 * 60 * 60 * 1000;
  const tick = (at: string) =>
    new Date(at).toLocaleString(
      [],
      multiDay
        ? { month: "short", day: "numeric", hour: "2-digit" }
        : { hour: "2-digit", minute: "2-digit" },
    );
  const axis = {
    stroke: "var(--line)",
    tick: { fill: "var(--muted)", fontSize: 12 },
    tickLine: false,
  };
  return (
    <div className="chart">
      <ResponsiveContainer width="100%" height="100%">
        <ComposedChart
          data={data}
          margin={{ top: 8, right: 8, bottom: 0, left: 0 }}
        >
          <CartesianGrid vertical={false} stroke="var(--grid)" />
          <XAxis dataKey="at" tickFormatter={tick} minTickGap={60} {...axis} />
          <YAxis
            domain={percent ? [0, 100] : [0, "auto"]}
            tickFormatter={format}
            width={percent ? 48 : 92}
            {...axis}
          />
          <Tooltip
            labelFormatter={(at) => new Date(String(at)).toLocaleString()}
            formatter={(value) => format(Number(value))}
            contentStyle={{
              background: "var(--bar)",
              borderColor: "var(--line)",
              borderRadius: 4,
              color: "var(--text)",
            }}
          />
          <Area
            type="monotone"
            dataKey={filled.key}
            name={filled.name}
            stroke="var(--green)"
            strokeWidth={2}
            fill="var(--green)"
            fillOpacity={0.2}
            dot={false}
            connectNulls={false}
            isAnimationActive={false}
          />
          <Line
            type="monotone"
            dataKey={line.key}
            name={line.name}
            stroke="var(--cyan)"
            strokeWidth={2}
            dot={false}
            connectNulls={false}
            isAnimationActive={false}
          />
        </ComposedChart>
      </ResponsiveContainer>
    </div>
  );
}
