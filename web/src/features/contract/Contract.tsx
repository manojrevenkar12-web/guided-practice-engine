import type { Report } from "../../shared/types";
import { num } from "../../shared/format";
import t from "../../shared/table.module.css";

const show = (x: number | null) => (x === null ? "n/a" : Math.abs(x) < 10 ? num(x, 3) : num(x, 1));

export function Contract({ report }: { report: Report }) {
  return (
    <div className={t.wrap}>
      <p className={t.lede}>Written after the dev terms and before the held-out terms ran. A claim that did not hold stays here as it came out.</p>
      <table className={t.table}>
        <thead><tr><th>Claim</th><th>Owner</th><th className={t.r}>Held-out</th><th className={t.r}>Threshold</th><th>Result</th></tr></thead>
        <tbody>
          {report.contract.map((c) => (
            <tr key={c.id}>
              <td>{c.claim}</td><td className={t.muted}>{c.owner}</td>
              <td className={`${t.r} ${t.us}`}>{show(c.value)}</td><td className={t.r}>{show(c.against)}</td>
              <td className={c.passed ? t.good : t.bad}>{c.passed ? "holds" : "did not hold"}</td>
            </tr>
          ))}
        </tbody>
      </table>
    </div>
  );
}
