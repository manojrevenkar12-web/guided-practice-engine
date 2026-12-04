import { useState } from "react";
import { AnimatePresence, MotionConfig, motion } from "framer-motion";
import { useJSON } from "../shared/useJSON";
import type { Example, Report } from "../shared/types";
import { HelpPreview } from "../features/help/HelpPreview";
import { Outcomes } from "../features/outcomes/Outcomes";
import { Designs } from "../features/designs/Designs";
import { Experiment } from "../features/experiment/Experiment";
import { Routing } from "../features/routing/Routing";
import { Contract } from "../features/contract/Contract";
import styles from "./App.module.css";

const TABS = [
  { id: "designs", label: "Designs", View: Designs },
  { id: "ab", label: "A/B test", View: Experiment },
  { id: "routing", label: "Model routing", View: Routing },
  { id: "contract", label: "Eval contract", View: Contract },
] as const;
type TabId = (typeof TABS)[number]["id"];

export function App({ base = "./data" }: { base?: string }) {
  const [report, retryReport] = useJSON<Report>(`${base}/report.json`, (d) => !d.summary);
  const [example, retryExample] = useJSON<Example>(`${base}/example.json`, (d) => !d.before?.cards?.length);
  return (
    <MotionConfig reducedMotion="user">
      <div className={styles.page}>
        <header className={styles.header}>
          <h1>Guided practice</h1>
          <p>What a student practises next, help written as checked cards, and the cheapest model that gets the maths right.</p>
        </header>
        {report.status === "loading" && <Skeleton />}
        {report.status === "error" && (
          <div role="alert" className={styles.message}>
            <h2>The report did not load</h2>
            <p>{report.message}. Run <code>gpe-lab report</code> to write web/public/data/report.json, then try again.</p>
            <button className={styles.button} onClick={retryReport}>Try again</button>
          </div>
        )}
        {report.status === "empty" && (
          <div className={styles.message}>
            <h2>No held-out results yet</h2>
            <p>Run <code>gpe-lab dev</code>, <code>gpe-lab heldout</code> and <code>gpe-lab report</code>.</p>
          </div>
        )}
        {report.status === "ready" && (
          <main className={styles.main}>
            <div className={styles.top}>
              <div className={styles.sheet}>
                {example.status === "ready" && <HelpPreview example={example.data} />}
                {example.status === "loading" && <div className={styles.skCards} aria-busy="true" aria-label="Loading the example">{[0, 1, 2].map((i) => <span key={i} />)}</div>}
                {example.status === "empty" && <p className={styles.note}>No example exchange yet. Run <code>python -m gpe_lab.example</code> to record one from the service.</p>}
                {example.status === "error" && (
                  <p role="alert" className={styles.note}>The example did not load ({example.message}). <button className={styles.link} onClick={retryExample}>Try again</button></p>
                )}
              </div>
              <Outcomes report={report.data} />
            </div>
            <Tabs report={report.data} />
          </main>
        )}
      </div>
    </MotionConfig>
  );
}

function Tabs({ report }: { report: Report }) {
  const [tab, setTab] = useState<TabId>("designs");
  const active = TABS.find((t) => t.id === tab)!;
  return (
    <section className={styles.apps}>
      <div role="tablist" aria-label="Results" className={styles.tabs}>
        {TABS.map((t) => (
          <button key={t.id} role="tab" id={`tab-${t.id}`} aria-selected={t.id === tab} aria-controls={`panel-${t.id}`} className={styles.tab} onClick={() => setTab(t.id)}>
            {t.label}
            {t.id === tab && <motion.span layoutId="tab-line" className={styles.underline} />}
          </button>
        ))}
      </div>
      <AnimatePresence mode="wait" initial={false}>
        <motion.div key={tab} role="tabpanel" id={`panel-${tab}`} aria-labelledby={`tab-${tab}`}
          initial={{ opacity: 0, y: 6 }} animate={{ opacity: 1, y: 0, transition: { duration: 0.22, ease: [0.2, 0, 0, 1] } }} exit={{ opacity: 0, transition: { duration: 0.12 } }}>
          <active.View report={report} />
        </motion.div>
      </AnimatePresence>
    </section>
  );
}

function Skeleton() {
  return (
    <div className={styles.skeleton} aria-busy="true" aria-label="Loading the report">
      <div className={styles.skCards}>{[0, 1, 2, 3].map((i) => <span key={i} />)}</div>
      <div className={styles.skCards}>{[0, 1, 2, 3, 4].map((i) => <span key={i} />)}</div>
    </div>
  );
}
