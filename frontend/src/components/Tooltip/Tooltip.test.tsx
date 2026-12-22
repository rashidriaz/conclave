import { render, screen, fireEvent } from "@testing-library/react";
import { describe, expect, it } from "vitest";
import { Tooltip } from "./Tooltip";

describe("Tooltip", () => {
  it("does not render the tooltip content until triggered", () => {
    render(
      <Tooltip content="Delete this ticket">
        <button>Delete</button>
      </Tooltip>,
    );
    expect(screen.queryByRole("tooltip")).not.toBeInTheDocument();
  });

  it("shows the tooltip on mouse enter and hides it on mouse leave", () => {
    render(
      <Tooltip content="Delete this ticket">
        <button>Delete</button>
      </Tooltip>,
    );
    const wrapper = screen.getByText("Delete").closest(".tooltip-wrapper");
    if (!wrapper) throw new Error("tooltip wrapper not found");
    fireEvent.mouseEnter(wrapper);
    expect(screen.getByRole("tooltip")).toHaveTextContent("Delete this ticket");
    fireEvent.mouseLeave(wrapper);
    expect(screen.queryByRole("tooltip")).not.toBeInTheDocument();
  });

  it("shows the tooltip on focus and hides it on blur", () => {
    render(
      <Tooltip content="Delete this ticket">
        <button>Delete</button>
      </Tooltip>,
    );
    const button = screen.getByRole("button", { name: "Delete" });
    fireEvent.focus(button);
    expect(screen.getByRole("tooltip")).toBeInTheDocument();
    fireEvent.blur(button);
    expect(screen.queryByRole("tooltip")).not.toBeInTheDocument();
  });

  it("associates the trigger with the tooltip via aria-describedby", () => {
    render(
      <Tooltip content="Delete this ticket">
        <button>Delete</button>
      </Tooltip>,
    );
    const button = screen.getByRole("button", { name: "Delete" });
    fireEvent.focus(button);
    const tooltip = screen.getByRole("tooltip");
    expect(button).toHaveAttribute("aria-describedby", tooltip.id);
  });

  it("applies the given placement class", () => {
    render(
      <Tooltip content="Delete this ticket" placement="right">
        <button>Delete</button>
      </Tooltip>,
    );
    fireEvent.focus(screen.getByRole("button"));
    expect(screen.getByRole("tooltip")).toHaveClass("tooltip--right");
  });

  it("defaults to the top placement", () => {
    render(
      <Tooltip content="Delete this ticket">
        <button>Delete</button>
      </Tooltip>,
    );
    fireEvent.focus(screen.getByRole("button"));
    expect(screen.getByRole("tooltip")).toHaveClass("tooltip--top");
  });
});
