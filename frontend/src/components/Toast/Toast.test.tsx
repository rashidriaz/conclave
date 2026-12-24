import { act, render, screen } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { afterEach, beforeEach, describe, expect, it, vi } from "vitest";
import { ToastProvider, useToast } from "./ToastContext";

function Trigger() {
  const { toast } = useToast();
  return (
    <div>
      <button onClick={() => toast("Ticket saved", { variant: "success" })}>Save</button>
      <button onClick={() => toast("Something went wrong", { variant: "danger", duration: 0 })}>
        Fail
      </button>
    </div>
  );
}

describe("Toast", () => {
  beforeEach(() => {
    vi.useFakeTimers({ shouldAdvanceTime: true });
  });

  afterEach(() => {
    vi.useRealTimers();
  });

  it("renders nothing when there are no toasts", () => {
    render(
      <ToastProvider>
        <Trigger />
      </ToastProvider>,
    );
    expect(screen.queryByRole("region", { name: "Notifications" })).not.toBeInTheDocument();
  });

  it("shows a toast when triggered, with the success variant and role=status", async () => {
    const user = userEvent.setup({ advanceTimers: vi.advanceTimersByTime });
    render(
      <ToastProvider>
        <Trigger />
      </ToastProvider>,
    );
    await user.click(screen.getByText("Save"));
    const toastEl = screen.getByText("Ticket saved");
    expect(toastEl.closest(".toast")).toHaveClass("toast--success");
    expect(screen.getByRole("status")).toHaveTextContent("Ticket saved");
  });

  it("uses role=alert for the danger variant", async () => {
    const user = userEvent.setup({ advanceTimers: vi.advanceTimersByTime });
    render(
      <ToastProvider>
        <Trigger />
      </ToastProvider>,
    );
    await user.click(screen.getByText("Fail"));
    expect(screen.getByRole("alert")).toHaveTextContent("Something went wrong");
  });

  it("auto-dismisses after the default duration", async () => {
    const user = userEvent.setup({ advanceTimers: vi.advanceTimersByTime });
    render(
      <ToastProvider>
        <Trigger />
      </ToastProvider>,
    );
    await user.click(screen.getByText("Save"));
    expect(screen.getByText("Ticket saved")).toBeInTheDocument();
    act(() => {
      vi.advanceTimersByTime(4000);
    });
    expect(screen.queryByText("Ticket saved")).not.toBeInTheDocument();
  });

  it("does not auto-dismiss when duration is 0", async () => {
    const user = userEvent.setup({ advanceTimers: vi.advanceTimersByTime });
    render(
      <ToastProvider>
        <Trigger />
      </ToastProvider>,
    );
    await user.click(screen.getByText("Fail"));
    act(() => {
      vi.advanceTimersByTime(10000);
    });
    expect(screen.getByText("Something went wrong")).toBeInTheDocument();
  });

  it("dismisses on clicking the dismiss button", async () => {
    const user = userEvent.setup({ advanceTimers: vi.advanceTimersByTime });
    render(
      <ToastProvider>
        <Trigger />
      </ToastProvider>,
    );
    await user.click(screen.getByText("Fail"));
    await user.click(screen.getByRole("button", { name: "Dismiss notification" }));
    expect(screen.queryByText("Something went wrong")).not.toBeInTheDocument();
  });

  it("stacks multiple toasts", async () => {
    const user = userEvent.setup({ advanceTimers: vi.advanceTimersByTime });
    render(
      <ToastProvider>
        <Trigger />
      </ToastProvider>,
    );
    await user.click(screen.getByText("Save"));
    await user.click(screen.getByText("Fail"));
    expect(screen.getByText("Ticket saved")).toBeInTheDocument();
    expect(screen.getByText("Something went wrong")).toBeInTheDocument();
  });

  it("throws when useToast is called outside a ToastProvider", () => {
    function Bare() {
      useToast();
      return null;
    }
    expect(() => render(<Bare />)).toThrow("useToast must be used within a ToastProvider");
  });
});
