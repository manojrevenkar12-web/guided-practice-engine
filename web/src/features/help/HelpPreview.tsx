import { useState } from "react";
import { AnimatePresence, motion } from "framer-motion";
import type { Card, Example } from "../../shared/types";
import { topicName } from "../../shared/format";
import { GraphCard } from "./GraphCard";
import styles from "./HelpPreview.module.css";

type Moment = "before" | "after";

function CardView({ card }: { card: Card }) {
  switch (card.kind) {
    case "hint":
      return <p>{card.body}</p>;
    case "step":
      return (
        <>
          {card.title && <span className={styles.label}>{card.title}</span>}
          <p>{card.body}</p>
          {card.math && <code className={styles.math}>{card.math}</code>}
        </>
      );
    case "graph":
      return card.graph ? <GraphCard graph={card.graph} /> : null;
    case "answer":
      return (
        <p className={styles.answer}>
          <span className={styles.check} aria-hidden="true">✓</span> {card.body}
        </p>
      );
    case "quiz":
      return (
        <>
          <span className={styles.label}>{card.title}</span>
          <p>{card.body}</p>
          <div className={styles.options}>
            {card.options?.map((o) => <span key={o} className={styles.option}>{o}</span>)}
          </div>
        </>
      );
  }
}

/** The help cards the engine returned for one item, before the student tried and after a wrong answer. */
export function HelpPreview({ example }: { example: Example }) {
  const [moment, setMoment] = useState<Moment>("before");
  const cards = example[moment].cards;
  return (
    <section className={styles.wrap} aria-labelledby="help-h">
      <div className={styles.head}>
        <h2 id="help-h">Help, as the student sees it</h2>
        <p className={styles.prompt}>
          {example.item.prompt} <span className={styles.meta}>{topicName(example.item.topic)}, chosen for: {example.item.reason}</span>
        </p>
        <div role="radiogroup" aria-label="When the student asks" className={styles.toggle}>
          {(["before", "after"] as const).map((m) => (
            <button key={m} role="radio" aria-checked={moment === m} className={styles.seg} onClick={() => setMoment(m)}>
              {m === "before" ? "Before trying" : "After a wrong answer"}
              {moment === m && <motion.span layoutId="seg" className={styles.segBg} transition={{ type: "spring", stiffness: 400, damping: 32 }} />}
            </button>
          ))}
        </div>
      </div>
      <ol className={styles.thread}>
        <AnimatePresence mode="popLayout" initial={false}>
          {cards.map((c, i) => (
            <motion.li
              key={`${moment}-${i}-${c.kind}`}
              layout
              className={`${styles.card} ${styles[c.kind]}`}
              initial={{ opacity: 0, y: 8 }}
              animate={{ opacity: 1, y: 0, transition: { duration: 0.22, delay: i * 0.04, ease: [0.2, 0, 0, 1] } }}
              exit={{ opacity: 0, transition: { duration: 0.12 } }}
            >
              <CardView card={c} />
            </motion.li>
          ))}
        </AnimatePresence>
      </ol>
      <p className={styles.foot}>
        {moment === "before"
          ? "No answer yet: a nudge, the first move with its numbers held back, and an unmarked sketch."
          : `Every step, the answer and the graph passed the checker. Written by ${example.after.model}.`}
      </p>
    </section>
  );
}
