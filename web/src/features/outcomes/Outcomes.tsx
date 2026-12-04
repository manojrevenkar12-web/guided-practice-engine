import type { Report } from "../../shared/types";
import { num, signed, usd } from "../../shared/format";
import styles from "./Outcomes.module.css";

export function Outcomes({ report }: { report: Report }) {
  const sq = report.summary.status_quo;
  const g = report.summary.guided;
  const ex = report.ab.pooled.exam_score;
  const passed = report.contract.filter((c) => c.passed).length;
  return (
    <section className={styles.wrap} aria-labelledby="out-h">
      <h2 id="out-h">Against today's generic quiz</h2>
      <div className={styles.lift}>
        <span className={styles.big}><mark>{signed(ex.diff, 1)}</mark> exam points</span>
        <span className={styles.ci}>A/B test, 95% interval {signed(ex.ci[0], 2)} to {signed(ex.ci[1], 2)}, on a base of {num(ex.control, 1)}</span>
      </div>
      <dl className={styles.list}>
        <div><dt>Wrong worked solutions per 1,000 help requests</dt><dd><s>{num(sq.wrong_solutions_per_1k_help, 1)}</s> {num(g.wrong_solutions_per_1k_help, 2)}</dd></div>
        <div><dt>Answer given away before trying, per 1,000</dt><dd><s>{num(sq.leaks_per_1k_help, 1)}</s> {num(g.leaks_per_1k_help, 1)}</dd></div>
        <div><dt>Model cost per 1,000 help requests</dt><dd><s>{usd(sq.cost_per_1k_help_usd)}</s> {usd(g.cost_per_1k_help_usd)}</dd></div>
        <div><dt>Time to a help reply</dt><dd><s>{num(sq.latency_ms_per_help)} ms</s> {num(g.latency_ms_per_help)} ms</dd></div>
        <div><dt>Sessions per student</dt><dd><s>{num(sq.sessions_per_student, 1)}</s> {num(g.sessions_per_student, 1)}</dd></div>
      </dl>
      <p className={styles.note}>
        {report.seeds.length} held-out terms of {num(report.students_per_seed)} simulated students, run once. {passed} of {report.contract.length} pre-registered claims hold.
      </p>
    </section>
  );
}
