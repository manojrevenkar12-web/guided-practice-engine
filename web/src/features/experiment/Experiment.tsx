import { motion, useReducedMotion } from "framer-motion";
import type { Report } from "../../shared/types";
import { num, pct, signed } from "../../shared/format";
import t from "../../shared/table.module.css";
import styles from "./Experiment.module.css";

const ROWS = [
  { key: "exam_score", label: "Exam score (points)", d: 2 },
  { key: "sessions", label: "Sessions per student", d: 2 },
  { key: "w3_retention", label: "Active in week 3", d: 3 },
] as const;

/** Each lift as a point with its 95% interval against zero, scaled to its own control so the rows compare. */
export function Experiment({ report }: { report: Report }) {
  const reduce = useReducedMotion();
  const p = report.ab.pooled;
  const rel = (x: number, c: number) => x / c;
  const span = Math.max(...ROWS.map((r) => Math.max(Math.abs(rel(p[r.key].ci[0], p[r.key].control)), Math.abs(rel(p[r.key].ci[1], p[r.key].control))))) * 1.15;
  const x = (v: number) => 50 + (v / span) * 50;
  return (
    <div className={t.wrap}>
      <p className={t.lede}>
        Students split by the same hash the service uses. Intervals pool {report.seeds.length} held-out terms; CUPED uses pre-period
        accuracy and sessions. Detecting +1 exam point needs {num(report.ab.students_per_arm_for_1pt_score)} students per arm with CUPED
        and {num(report.ab.students_per_arm_for_1pt_score_without_cuped)} without.
      </p>
      <div className={styles.plot}>
        {ROWS.map((r) => {
          const v = p[r.key];
          const clears = v.ci[0] > 0;
          return (
            <div key={r.key} className={styles.row}>
              <span className={styles.label}>{r.label}</span>
              <div className={styles.track} role="img" aria-label={`${r.label}: ${signed(v.diff, r.d)}, interval ${signed(v.ci[0], r.d)} to ${signed(v.ci[1], r.d)}`}>
                <span className={styles.zero} style={{ left: "50%" }} />
                <motion.span
                  className={`${styles.ci} ${clears ? styles.clear : ""}`}
                  style={{ left: `${x(rel(v.ci[0], v.control))}%`, width: `${x(rel(v.ci[1], v.control)) - x(rel(v.ci[0], v.control))}%` }}
                  initial={reduce ? false : { scaleX: 0 }}
                  animate={{ scaleX: 1 }}
                  transition={{ duration: 0.45, ease: [0.2, 0, 0, 1] }}
                />
                <span className={styles.dot} style={{ left: `${x(rel(v.diff, v.control))}%` }} />
              </div>
              <span className={styles.value}>
                {signed(v.diff, r.d)} <span className={t.muted}>({signed(rel(v.diff, v.control) * 100, 1)}%)</span>
                <span className={clears ? t.good : t.muted}>{clears ? " clears zero" : " includes zero"}</span>
              </span>
            </div>
          );
        })}
      </div>
      <p className={t.muted}>Variance removed by CUPED on exam score: {pct(p.exam_score.variance_reduction)}.</p>
    </div>
  );
}
