import type { Report } from "../../shared/types";
import { num, pct, usd } from "../../shared/format";
import t from "../../shared/table.module.css";

export function Designs({ report }: { report: Report }) {
  const s = report.summary;
  return (
    <div className={t.wrap}>
      <p className={t.lede}>
        The same simulated students under each design. Without the step checker, routing to cheaper models shows enough wrong
        solutions to make scores worse than today's quiz; drilling the weakest topic helps less than planning for the exam.
      </p>
      <table className={t.table}>
        <thead>
          <tr><th>Design</th><th className={t.r}>Exam score</th><th className={t.r}>Sessions</th><th className={t.r}>Week-3 active</th>
            <th className={t.r}>Wrong / 1k help</th><th className={t.r}>Leaks / 1k help</th><th className={t.r}>Cost / 1k help</th></tr>
        </thead>
        <tbody>
          {report.designs.map((d) => (
            <tr key={d}>
              <td className={d === "guided" ? t.us : undefined}>{report.names[d]}</td>
              <td className={`${t.r} ${d === "guided" ? t.us : ""}`}>{num(s[d].exam_score, 1)}</td>
              <td className={t.r}>{num(s[d].sessions_per_student, 1)}</td>
              <td className={t.r}>{pct(s[d].w3_retention, 1)}</td>
              <td className={`${t.r} ${s[d].wrong_solutions_per_1k_help > 1 ? t.bad : ""}`}>{num(s[d].wrong_solutions_per_1k_help, 1)}</td>
              <td className={`${t.r} ${s[d].leaks_per_1k_help > 1 ? t.bad : ""}`}>{num(s[d].leaks_per_1k_help, 1)}</td>
              <td className={t.r}>{usd(s[d].cost_per_1k_help_usd)}</td>
            </tr>
          ))}
        </tbody>
      </table>
    </div>
  );
}
