import type { Report } from "../../shared/types";
import { pct, topicName, usd } from "../../shared/format";
import t from "../../shared/table.module.css";

export function Routing({ report }: { report: Report }) {
  const r = report.routing;
  const single = Object.entries(r.single_model_cost_per_help).sort((a, b) => a[1] - b[1]);
  return (
    <div className={t.wrap}>
      <p className={t.lede}>
        Each model was calibrated per topic through the same checker, on its own seed, before the evaluation terms. A topic goes to the
        cheapest model that passes at least 85% of the time on the first try; failures retry, then escalate to {r.escalate}, then fall back
        to the generator's own worked solution.
      </p>
      <table className={t.table}>
        <thead><tr><th>Topic</th><th>Model</th><th className={t.r}>Passes first time</th><th className={t.r}>Price per call</th></tr></thead>
        <tbody>
          {r.table.map((row) => (
            <tr key={row.topic}>
              <td>{topicName(row.topic)}</td><td>{row.model}</td>
              <td className={t.r}>{pct(row.first_pass)}</td><td className={t.r}>{usd(row.cost_per_call, 4)}</td>
            </tr>
          ))}
        </tbody>
      </table>
      <table className={t.table}>
        <thead><tr><th>Policy</th><th className={t.r}>Expected cost per checked answer</th><th className={t.r}>First-pass rate</th></tr></thead>
        <tbody>
          <tr><td className={t.us}>Routed per topic</td><td className={`${t.r} ${t.us}`}>{usd(r.routed_cost_per_help, 4)}</td><td /></tr>
          {single.map(([m, c]) => (
            <tr key={m}><td>Always {m}</td><td className={t.r}>{usd(c, 4)}</td><td className={t.r}>{pct(r.first_pass[m])}</td></tr>
          ))}
        </tbody>
      </table>
      <p className={t.muted}>Model profiles and prices are assumptions in config/models.json, not measurements of any provider.</p>
    </div>
  );
}
