import { render, screen } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { describe, expect, it } from "vitest";
import App from "./App";

describe("App", () => {
  it("renders the Tickets board by default", () => {
    render(<App />);
    expect(screen.getByRole("heading", { name: "Tickets" })).toBeInTheDocument();
    expect(screen.getByRole("button", { name: "Tickets" })).toHaveAttribute("aria-current", "page");
  });

  it("navigates to every top-level sidebar screen", async () => {
    render(<App />);
    const screens: [string, string][] = [
      ["Document Graph", "CLI spawner: worktree create + billion-context wiring"],
      ["Orchestration", "Orchestration"],
      ["PR Reviews", "PR Reviews"],
      ["Roles", "Roles"],
      ["Secrets", "Secrets"],
      ["Settings", "Settings"],
    ];
    for (const [navLabel, heading] of screens) {
      await userEvent.click(screen.getByRole("button", { name: navLabel }));
      expect(screen.getByRole("button", { name: navLabel })).toHaveAttribute(
        "aria-current",
        "page",
      );
      expect(screen.getByRole("heading", { name: heading })).toBeInTheDocument();
    }
  });

  it("drills from Tickets into Planning and back", async () => {
    render(<App />);
    await userEvent.click(
      screen.getByText("CLI spawner: worktree create + billion-context wiring"),
    );
    expect(screen.getByText("CNV-104")).toBeInTheDocument();
    expect(screen.getByRole("button", { name: "Tickets" })).toHaveAttribute("aria-current", "page");
    await userEvent.click(screen.getByRole("button", { name: "← All tickets" }));
    expect(screen.getByRole("heading", { name: "Tickets" })).toBeInTheDocument();
  });

  it("drills from Document Graph into Sub-task Detail, keeping Document Graph active, and back", async () => {
    render(<App />);
    await userEvent.click(screen.getByRole("button", { name: "Document Graph" }));
    await userEvent.click(
      screen.getByRole("button", { name: "Worktree spawner for per-task forks" }),
    );
    expect(screen.getByLabelText("Sub-task title")).toHaveValue(
      "Worktree spawner for per-task forks",
    );
    expect(screen.getByRole("button", { name: "Document Graph" })).toHaveAttribute(
      "aria-current",
      "page",
    );
    await userEvent.click(screen.getByRole("button", { name: /sub-tasks$/ }));
    expect(
      screen.getByText("CLI spawner: worktree create + billion-context wiring"),
    ).toBeInTheDocument();
  });

  it("drills from Document Graph's Sub-task Detail into Run Detail, keeping Orchestration active", async () => {
    render(<App />);
    await userEvent.click(screen.getByRole("button", { name: "Document Graph" }));
    await userEvent.click(
      screen.getByRole("button", { name: "Worktree spawner for per-task forks" }),
    );
    await userEvent.click(screen.getByRole("button", { name: "View linked run →" }));
    expect(screen.getByText("run-4471")).toBeInTheDocument();
    expect(screen.getByRole("button", { name: "Orchestration" })).toHaveAttribute(
      "aria-current",
      "page",
    );
  });

  it("drills from Orchestration into Run Detail and from there into PR Detail", async () => {
    render(<App />);
    await userEvent.click(screen.getByRole("button", { name: "Orchestration" }));
    await userEvent.click(screen.getByRole("button", { name: "View" }));
    expect(screen.getByText("run-4471")).toBeInTheDocument();
    await userEvent.click(screen.getByRole("button", { name: "View PR #142" }));
    expect(screen.getByText("conclave #142")).toBeInTheDocument();
    expect(screen.getByRole("button", { name: "PR Reviews" })).toHaveAttribute(
      "aria-current",
      "page",
    );
  });

  it("drills from Orchestration into a specific run's own Run Detail, not always the first run's", async () => {
    render(<App />);
    await userEvent.click(screen.getByRole("button", { name: "Orchestration" }));
    await userEvent.click(screen.getByRole("button", { name: "Review" }));
    expect(screen.getByText("run-4470")).toBeInTheDocument();
    expect(
      screen.getByRole("heading", { name: "Billion-context wiring into spawn payload" }),
    ).toBeInTheDocument();
    expect(screen.queryByText("run-4471")).not.toBeInTheDocument();
    expect(screen.queryByRole("button", { name: /View PR/ })).not.toBeInTheDocument();
  });

  it("drills from PR Reviews into PR Detail and back", async () => {
    render(<App />);
    await userEvent.click(screen.getByRole("button", { name: "PR Reviews" }));
    await userEvent.click(
      screen.getByRole("button", { name: "feat: worktree spawner for per-task forks (CNV-104)" }),
    );
    expect(screen.getByText("conclave #142")).toBeInTheDocument();
    await userEvent.click(screen.getByRole("button", { name: "← PR Reviews" }));
    expect(
      screen.getByText("Incoming pull requests under the cross-agent review council", {
        exact: false,
      }),
    ).toBeInTheDocument();
  });
});
