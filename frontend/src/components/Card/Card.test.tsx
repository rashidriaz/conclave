import { render, screen } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { describe, expect, it, vi } from "vitest";
import { Card } from "./Card";

describe("Card", () => {
  it("renders its children", () => {
    render(<Card>Fix the login redirect</Card>);
    expect(screen.getByText("Fix the login redirect")).toBeInTheDocument();
  });

  it("renders a header and footer when given", () => {
    render(
      <Card header="Ticket CV-100" footer="Updated 2 hours ago">
        Fix the login redirect
      </Card>,
    );
    expect(screen.getByText("Ticket CV-100")).toBeInTheDocument();
    expect(screen.getByText("Updated 2 hours ago")).toBeInTheDocument();
  });

  it("is not interactive (no role=button) without onClick", () => {
    render(<Card>Fix the login redirect</Card>);
    expect(screen.queryByRole("button")).not.toBeInTheDocument();
  });

  it("becomes interactive and calls onClick when clicked, given onClick", async () => {
    const onClick = vi.fn();
    render(<Card onClick={onClick}>Fix the login redirect</Card>);
    const card = screen.getByRole("button");
    await userEvent.click(card);
    expect(onClick).toHaveBeenCalledTimes(1);
  });

  it("calls onClick when Enter or Space is pressed on an interactive card", async () => {
    const onClick = vi.fn();
    render(<Card onClick={onClick}>Fix the login redirect</Card>);
    const card = screen.getByRole("button");
    card.focus();
    await userEvent.keyboard("{Enter}");
    expect(onClick).toHaveBeenCalledTimes(1);
    await userEvent.keyboard(" ");
    expect(onClick).toHaveBeenCalledTimes(2);
  });

  it("is keyboard-focusable when interactive", () => {
    render(<Card onClick={vi.fn()}>Fix the login redirect</Card>);
    expect(screen.getByRole("button")).toHaveAttribute("tabindex", "0");
  });
});
