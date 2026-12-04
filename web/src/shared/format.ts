const nf = (d: number) => new Intl.NumberFormat("en-GB", { maximumFractionDigits: d, minimumFractionDigits: d });
export const num = (x: number, d = 0) => nf(d).format(x);
export const pct = (x: number, d = 0) => `${nf(d).format(x * 100)}%`;
export const usd = (x: number, d = 2) => `$${nf(d).format(x)}`;
export const signed = (x: number, d = 2) => `${x >= 0 ? "+" : "−"}${nf(d).format(Math.abs(x))}`;
export const topicName = (id: string) => id.replace(/_/g, " ");
