import { render, screen } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { describe, expect, it, vi } from "vitest";
import { TicketBoard, type TicketColumn } from "./TicketBoard";

const COLUMNS: TicketColumn[] = [
  {
    title: "Draft",
    tickets: [
      {
        key: "CNV-118",
        title: "Document graph screen",
        status: "draft",
        statusVariant: "neutral",
        tasksDone: 0,
        tasksTotal: 3,
      },
    ],
  },
  {
    title: "In progress",
    tickets: [
      {
        key: "CNV-104",
        title: "CLI spawner: worktree create",
        status: "running",
        statusVariant: "info",
        tasksDone: 2,
        tasksTotal: 4,
        agents: ["Claude", "Codex"],
      },
    ],
  },
];

describe("TicketBoard", () => {
  it("renders the header counts", () => {
    render(<TicketBoard columns={COLUMNS} openCount={12} inReviewCount={3} />);
    expect(screen.getByText("12 open · 3 in review")).toBeInTheDocument();
  });

  it("renders each column with its title and ticket count", () => {
    render(<TicketBoard columns={COLUMNS} openCount={12} inReviewCount={3} />);
    expect(screen.getByText("Draft")).toBeInTheDocument();
    expect(screen.getByText("In progress")).toBeInTheDocument();
  });

  it("renders ticket keys, titles, and statuses", () => {
    render(<TicketBoard columns={COLUMNS} openCount={12} inReviewCount={3} />);
    expect(screen.getByText("CNV-118")).toBeInTheDocument();
    expect(screen.getByText("Document graph screen")).toBeInTheDocument();
    expect(screen.getByText("draft")).toBeInTheDocument();
  });

  it("renders task progress", () => {
    render(<TicketBoard columns={COLUMNS} openCount={12} inReviewCount={3} />);
    expect(screen.getByText("2/4 tasks")).toBeInTheDocument();
  });

  it("renders an avatar per assigned agent", () => {
    render(<TicketBoard columns={COLUMNS} openCount={12} inReviewCount={3} />);
    expect(screen.getByLabelText("Claude")).toBeInTheDocument();
    expect(screen.getByLabelText("Codex")).toBeInTheDocument();
  });

  it("calls onFetchTicket when the fetch button is clicked", async () => {
    const onFetchTicket = vi.fn();
    render(
      <TicketBoard columns={COLUMNS} openCount={12} inReviewCount={3} onFetchTicket={onFetchTicket} />,
    );
    await userEvent.click(screen.getByRole("button", { name: "Fetch ticket" }));
    expect(onFetchTicket).toHaveBeenCalledTimes(1);
  });

  it("calls onFetchTicket with the typed Jira key, not an empty string", async () => {
    const onFetchTicket = vi.fn();
    render(
      <TicketBoard columns={COLUMNS} openCount={12} inReviewCount={3} onFetchTicket={onFetchTicket} />,
    );
    await userEvent.type(screen.getByLabelText("Jira key"), "CNV-999");
    await userEvent.click(screen.getByRole("button", { name: "Fetch ticket" }));
    expect(onFetchTicket).toHaveBeenCalledWith("CNV-999");
  });
});
