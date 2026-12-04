import { afterEach, describe, expect, it, vi } from "vitest";
import { render, screen, within } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { App } from "../app/App";
import report from "./report.fixture.json";
import example from "./example.fixture.json";

const json = (b: unknown, status = 200) => Promise.resolve(new Response(JSON.stringify(b), { status }));

function serve(files: Record<string, () => Promise<Response>>) {
  vi.stubGlobal("fetch", vi.fn((url: string) => {
    const key = Object.keys(files).find((k) => url.endsWith(k));
    return key ? files[key]() : json({}, 404);
  }));
}

afterEach(() => vi.unstubAllGlobals());

describe("console states", () => {
  it("shows a skeleton while loading", () => {
    serve({ "report.json": () => new Promise(() => {}) });
    render(<App />);
    expect(screen.getByLabelText("Loading the report")).toHaveAttribute("aria-busy", "true");
  });

  it("explains a failed load and retries", async () => {
    let n = 0;
    serve({ "report.json": () => (++n === 1 ? json({}, 500) : json(report)), "example.json": () => json(example) });
    render(<App />);
    expect(await screen.findByRole("alert")).toHaveTextContent("returned 500");
    await userEvent.click(screen.getByRole("button", { name: "Try again" }));
    expect(await screen.findByText("Against today's generic quiz")).toBeInTheDocument();
  });

  it("says what to run when there are no results, and when there is no example", async () => {
    serve({ "report.json": () => json({}) });
    const { unmount } = render(<App />);
    expect(await screen.findByText("No held-out results yet")).toBeInTheDocument();
    unmount();
    serve({ "report.json": () => json(report) });
    render(<App />);
    expect(await screen.findByText(/No example exchange yet/)).toBeInTheDocument();
  });
});

describe("console with results", () => {
  it("never shows the answer card before the student tries", async () => {
    serve({ "report.json": () => json(report), "example.json": () => json(example) });
    render(<App />);
    const help = (await screen.findByText("Help, as the student sees it")).closest("section")!;
    expect(within(help).queryByText(/✓/)).toBeNull();
    await userEvent.click(within(help).getByRole("radio", { name: "After a wrong answer" }));
    expect(await within(help).findByText("✓")).toBeInTheDocument();
    expect(within(help).getAllByText(example.after.cards.find((c) => c.kind === "answer")!.body!, { exact: false }).length).toBeGreaterThan(0);
  });

  it("marks the claim that did not hold", async () => {
    serve({ "report.json": () => json(report), "example.json": () => json(example) });
    render(<App />);
    await userEvent.click(await screen.findByRole("tab", { name: "Eval contract" }));
    const failed = report.contract.filter((c) => !c.passed).length;
    expect(await screen.findAllByText("did not hold")).toHaveLength(failed);
    expect(screen.getAllByText("holds")).toHaveLength(report.contract.length - failed);
  });
});
