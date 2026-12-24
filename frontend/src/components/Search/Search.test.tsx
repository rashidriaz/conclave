import { render, screen } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { describe, expect, it, vi } from "vitest";
import { Search } from "./Search";

describe("Search", () => {
  it("renders with a default accessible label", () => {
    render(<Search value="" onChange={vi.fn()} />);
    expect(screen.getByRole("searchbox", { name: "Search" })).toBeInTheDocument();
  });

  it("accepts a custom accessible label", () => {
    render(<Search label="Search tickets" value="" onChange={vi.fn()} />);
    expect(screen.getByRole("searchbox", { name: "Search tickets" })).toBeInTheDocument();
  });

  it("calls onChange with the typed text", async () => {
    const onChange = vi.fn();
    render(<Search value="" onChange={onChange} />);
    await userEvent.type(screen.getByRole("searchbox"), "bug");
    expect(onChange).toHaveBeenCalledWith("b");
    expect(onChange).toHaveBeenLastCalledWith("g");
  });

  it("does not show the clear button when empty", () => {
    render(<Search value="" onChange={vi.fn()} />);
    expect(screen.queryByRole("button", { name: "Clear search" })).not.toBeInTheDocument();
  });

  it("shows the clear button when there is a value, and clearing calls onChange('') and onClear", async () => {
    const onChange = vi.fn();
    const onClear = vi.fn();
    render(<Search value="login bug" onChange={onChange} onClear={onClear} />);
    const clearButton = screen.getByRole("button", { name: "Clear search" });
    await userEvent.click(clearButton);
    expect(onChange).toHaveBeenCalledWith("");
    expect(onClear).toHaveBeenCalledTimes(1);
  });

  it("uses a default placeholder", () => {
    render(<Search value="" onChange={vi.fn()} />);
    expect(screen.getByPlaceholderText("Search...")).toBeInTheDocument();
  });

  it("forwards a ref to the underlying input element", () => {
    let ref: HTMLInputElement | null = null;
    render(
      <Search
        value=""
        onChange={vi.fn()}
        ref={(el) => {
          ref = el;
        }}
      />,
    );
    expect(ref).toBeInstanceOf(HTMLInputElement);
  });
});
