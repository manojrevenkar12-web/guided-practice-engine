export type Design = "status_quo" | "guided" | "guided_no_check" | "weakest_first";

export interface Summary {
  label: string;
  exam_score: number;
  sessions_per_student: number;
  w3_retention: number;
  d7_retention: number;
  churned: number;
  wrong_solutions_per_1k_help: number;
  wrong_reason_per_1k_help: number;
  leaks_per_1k_help: number;
  cost_per_1k_help_usd: number;
  latency_ms_per_help: number;
  by_course: Record<string, number>;
}

export interface Pooled { diff: number; ci: [number, number]; control: number; variance_reduction: number; seeds_significant: number }

export interface RoutingRow { topic: string; model: string; first_pass: number; cost_per_call: number }

export interface ContractRow { id: string; owner: string; claim: string; value: number | null; against: number | null; passed: boolean }

export interface Report {
  seeds: number[];
  students_per_seed: number;
  designs: Design[];
  names: Record<Design, string>;
  summary: Record<Design, Summary>;
  ab: {
    pooled: Record<"exam_score" | "sessions" | "d7_retention" | "w3_retention", Pooled>;
    students_per_arm_for_1pt_score: number;
    students_per_arm_for_1pt_score_without_cuped: number;
  };
  routing: {
    policy: Record<string, string>;
    escalate: string;
    routed_cost_per_help: number;
    single_model_cost_per_help: Record<string, number>;
    first_pass: Record<string, number>;
    table: RoutingRow[];
  };
  contract: ContractRow[];
}

export interface Graph { fn: string; x_min: number; x_max: number; points?: [number, number][] | null; curve?: [number, number][] }

export interface Card { kind: "hint" | "step" | "graph" | "quiz" | "answer"; title?: string; body?: string; math?: string; graph?: Graph; options?: string[]; correct?: number }

export interface Example {
  student: string;
  item: { id: string; topic: string; prompt: string; reason: string; difficulty: number };
  before: { cards: Card[]; model: string; verified: boolean; leak_blocked: boolean };
  after: { cards: Card[]; model: string; verified: boolean };
  plan: { day: number; topics: string[] }[];
}
