import { render, screen } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { describe, expect, it, vi } from "vitest";
import { Alert } from "./Alert";

describe("Alert", () => {
  it("renders a title and message", () => {
    render(<Alert title="Build failed">Check the logs for details.</Alert>);
    expect(screen.getByText("Build failed")).toBeInTheDocument();
    expect(screen.getByText("Check the logs for details.")).toBeInTheDocument();
  });

  it("defaults to the info variant with role=status", () => {
    render(<Alert title="Heads up">Something happened.</Alert>);
    const alert = screen.getByRole("status");
    expect(alert).toHaveClass("alert--info");
  });

  it("uses role=alert for the warning and danger variants", () => {
    const { rerender } = render(<Alert variant="warning">Careful.</Alert>);
    expect(screen.getByRole("alert")).toHaveClass("alert--warning");
    rerender(<Alert variant="danger">Failed.</Alert>);
    expect(screen.getByRole("alert")).toHaveClass("alert--danger");
  });

  it("uses role=status for the success variant", () => {
    render(<Alert variant="success">Saved.</Alert>);
    expect(screen.getByRole("status")).toHaveClass("alert--success");
  });

  it("does not render a dismiss button when onDismiss is not given", () => {
    render(<Alert title="No dismiss">Message</Alert>);
    expect(screen.queryByRole("button", { name: "Dismiss" })).not.toBeInTheDocument();
  });

  it("renders a dismiss button and calls onDismiss when clicked", async () => {
    const onDismiss = vi.fn();
    render(
      <Alert title="Dismissible" onDismiss={onDismiss}>
        Message
      </Alert>,
    );
    await userEvent.click(screen.getByRole("button", { name: "Dismiss" }));
    expect(onDismiss).toHaveBeenCalledTimes(1);
  });

  it("renders without a title", () => {
    render(<Alert>Just a message, no title.</Alert>);
    expect(screen.getByText("Just a message, no title.")).toBeInTheDocument();
  });
});
