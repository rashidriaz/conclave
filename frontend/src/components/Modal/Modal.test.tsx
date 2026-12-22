import { render, screen } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { describe, expect, it, vi } from "vitest";
import { Modal } from "./Modal";

describe("Modal", () => {
  it("renders nothing when closed", () => {
    render(
      <Modal open={false} onClose={vi.fn()} title="Delete ticket">
        Are you sure?
      </Modal>,
    );
    expect(screen.queryByRole("dialog")).not.toBeInTheDocument();
  });

  it("renders the title, body, and footer when open", () => {
    render(
      <Modal open onClose={vi.fn()} title="Delete ticket" footer={<button>Confirm</button>}>
        Are you sure?
      </Modal>,
    );
    expect(screen.getByRole("dialog")).toBeInTheDocument();
    expect(screen.getByText("Delete ticket")).toBeInTheDocument();
    expect(screen.getByText("Are you sure?")).toBeInTheDocument();
    expect(screen.getByRole("button", { name: "Confirm" })).toBeInTheDocument();
  });

  it("labels the dialog with its title via aria-labelledby", () => {
    render(
      <Modal open onClose={vi.fn()} title="Delete ticket">
        Are you sure?
      </Modal>,
    );
    const dialog = screen.getByRole("dialog");
    const titleId = dialog.getAttribute("aria-labelledby");
    expect(screen.getByText("Delete ticket")).toHaveAttribute("id", titleId);
  });

  it("calls onClose when the backdrop is clicked", async () => {
    const onClose = vi.fn();
    render(
      <Modal open onClose={onClose} title="Delete ticket">
        Are you sure?
      </Modal>,
    );
    const backdrop = screen.getByRole("dialog").parentElement;
    if (!backdrop) throw new Error("backdrop not found");
    await userEvent.click(backdrop);
    expect(onClose).toHaveBeenCalledTimes(1);
  });

  it("does not call onClose when clicking inside the dialog", async () => {
    const onClose = vi.fn();
    render(
      <Modal open onClose={onClose} title="Delete ticket">
        Are you sure?
      </Modal>,
    );
    await userEvent.click(screen.getByText("Are you sure?"));
    expect(onClose).not.toHaveBeenCalled();
  });

  it("calls onClose when the close button is clicked", async () => {
    const onClose = vi.fn();
    render(
      <Modal open onClose={onClose} title="Delete ticket">
        Are you sure?
      </Modal>,
    );
    await userEvent.click(screen.getByRole("button", { name: "Close" }));
    expect(onClose).toHaveBeenCalledTimes(1);
  });

  it("calls onClose when Escape is pressed", async () => {
    const onClose = vi.fn();
    render(
      <Modal open onClose={onClose} title="Delete ticket">
        Are you sure?
      </Modal>,
    );
    await userEvent.keyboard("{Escape}");
    expect(onClose).toHaveBeenCalledTimes(1);
  });

  it("focuses the first focusable element on open", () => {
    render(
      <Modal open onClose={vi.fn()} title="Delete ticket" footer={<button>Confirm</button>}>
        Are you sure?
      </Modal>,
    );
    expect(screen.getByRole("button", { name: "Close" })).toHaveFocus();
  });

  it("traps Tab focus within the dialog", async () => {
    render(
      <Modal open onClose={vi.fn()} title="Delete ticket" footer={<button>Confirm</button>}>
        Are you sure?
      </Modal>,
    );
    const close = screen.getByRole("button", { name: "Close" });
    const confirm = screen.getByRole("button", { name: "Confirm" });
    confirm.focus();
    await userEvent.tab();
    expect(close).toHaveFocus();
  });
});
