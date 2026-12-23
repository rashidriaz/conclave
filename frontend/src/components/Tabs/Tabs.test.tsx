import { render, screen } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { describe, expect, it, vi } from "vitest";
import { Tabs } from "./Tabs";

const TABS = [
  { id: "plan", label: "Plan", content: <p>Plan content</p> },
  { id: "agents", label: "Agents", content: <p>Agents content</p> },
  { id: "chat", label: "Chat", content: <p>Chat content</p> },
];

describe("Tabs", () => {
  it("renders every tab and the first tab's panel by default", () => {
    render(<Tabs tabs={TABS} />);
    expect(screen.getByRole("tab", { name: "Plan" })).toBeInTheDocument();
    expect(screen.getByRole("tab", { name: "Agents" })).toBeInTheDocument();
    expect(screen.getByRole("tab", { name: "Chat" })).toBeInTheDocument();
    expect(screen.getByText("Plan content")).toBeInTheDocument();
  });

  it("respects defaultTab", () => {
    render(<Tabs tabs={TABS} defaultTab="agents" />);
    expect(screen.getByText("Agents content")).toBeInTheDocument();
    expect(screen.getByRole("tab", { name: "Agents" })).toHaveAttribute("aria-selected", "true");
  });

  it("switches panels on tab click", async () => {
    render(<Tabs tabs={TABS} />);
    await userEvent.click(screen.getByRole("tab", { name: "Chat" }));
    expect(screen.getByText("Chat content")).toBeInTheDocument();
    expect(screen.queryByText("Plan content")).not.toBeInTheDocument();
  });

  it("navigates to the next tab with ArrowRight and wraps around", async () => {
    render(<Tabs tabs={TABS} />);
    const plan = screen.getByRole("tab", { name: "Plan" });
    plan.focus();
    await userEvent.keyboard("{ArrowRight}");
    expect(screen.getByRole("tab", { name: "Agents" })).toHaveFocus();
    await userEvent.keyboard("{ArrowRight}");
    await userEvent.keyboard("{ArrowRight}");
    expect(screen.getByRole("tab", { name: "Plan" })).toHaveFocus();
  });

  it("navigates to the previous tab with ArrowLeft and wraps around", async () => {
    render(<Tabs tabs={TABS} />);
    const plan = screen.getByRole("tab", { name: "Plan" });
    plan.focus();
    await userEvent.keyboard("{ArrowLeft}");
    expect(screen.getByRole("tab", { name: "Chat" })).toHaveFocus();
  });

  it("calls onChange when the active tab changes", async () => {
    const onChange = vi.fn();
    render(<Tabs tabs={TABS} onChange={onChange} />);
    await userEvent.click(screen.getByRole("tab", { name: "Agents" }));
    expect(onChange).toHaveBeenCalledWith("agents");
  });

  it("only the active tab is in the natural tab order", () => {
    render(<Tabs tabs={TABS} />);
    expect(screen.getByRole("tab", { name: "Plan" })).toHaveAttribute("tabindex", "0");
    expect(screen.getByRole("tab", { name: "Agents" })).toHaveAttribute("tabindex", "-1");
  });

  it("behaves as a controlled component when value is provided", async () => {
    const onChange = vi.fn();
    render(<Tabs tabs={TABS} value="plan" onChange={onChange} />);
    await userEvent.click(screen.getByRole("tab", { name: "Chat" }));
    expect(onChange).toHaveBeenCalledWith("chat");
    expect(screen.getByText("Plan content")).toBeInTheDocument();
  });

  it("falls back to the first new tab when the tabs prop changes and drops the active id", async () => {
    const { rerender } = render(<Tabs tabs={TABS} />);
    await userEvent.click(screen.getByRole("tab", { name: "Chat" }));
    expect(screen.getByText("Chat content")).toBeInTheDocument();

    const NEXT_TABS = [
      { id: "alpha", label: "Alpha", content: <p>Alpha content</p> },
      { id: "beta", label: "Beta", content: <p>Beta content</p> },
    ];
    rerender(<Tabs tabs={NEXT_TABS} />);

    expect(screen.getByText("Alpha content")).toBeInTheDocument();
    expect(screen.getByRole("tab", { name: "Alpha" })).toHaveAttribute("aria-selected", "true");
    expect(screen.queryByRole("tab", { name: "Chat" })).not.toBeInTheDocument();
  });

  it("keeps the active id when the tabs prop changes but still contains it", async () => {
    const { rerender } = render(<Tabs tabs={TABS} />);
    await userEvent.click(screen.getByRole("tab", { name: "Agents" }));

    rerender(<Tabs tabs={[...TABS].reverse()} />);

    expect(screen.getByText("Agents content")).toBeInTheDocument();
  });
});
