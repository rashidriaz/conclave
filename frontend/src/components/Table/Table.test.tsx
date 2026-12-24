import { render, screen } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { describe, expect, it, vi } from "vitest";
import { Table, TableBody, TableCell, TableHead, TableHeaderCell, TableRow } from "./Table";

function renderTable(onRowClick?: () => void) {
  return render(
    <Table>
      <TableHead>
        <TableRow>
          <TableHeaderCell>Ticket</TableHeaderCell>
          <TableHeaderCell>Status</TableHeaderCell>
        </TableRow>
      </TableHead>
      <TableBody>
        <TableRow onClick={onRowClick}>
          <TableCell>Fix the login redirect</TableCell>
          <TableCell>In Review</TableCell>
        </TableRow>
      </TableBody>
    </Table>,
  );
}

describe("Table", () => {
  it("renders header and body cells", () => {
    renderTable();
    expect(screen.getByText("Ticket")).toBeInTheDocument();
    expect(screen.getByText("Status")).toBeInTheDocument();
    expect(screen.getByText("Fix the login redirect")).toBeInTheDocument();
    expect(screen.getByText("In Review")).toBeInTheDocument();
  });

  it("renders as a semantic table", () => {
    renderTable();
    expect(screen.getByRole("table")).toBeInTheDocument();
  });

  it("is not interactive (no role=button) without onClick", () => {
    renderTable();
    expect(screen.queryByRole("button")).not.toBeInTheDocument();
  });

  it("becomes interactive and calls onClick when a row is clicked, given onClick", async () => {
    const onClick = vi.fn();
    renderTable(onClick);
    await userEvent.click(screen.getByRole("button"));
    expect(onClick).toHaveBeenCalledTimes(1);
  });

  it("calls onClick when Enter or Space is pressed on an interactive row", async () => {
    const onClick = vi.fn();
    renderTable(onClick);
    const row = screen.getByRole("button");
    row.focus();
    await userEvent.keyboard("{Enter}");
    expect(onClick).toHaveBeenCalledTimes(1);
    await userEvent.keyboard(" ");
    expect(onClick).toHaveBeenCalledTimes(2);
  });

  it("is keyboard-focusable when interactive", () => {
    renderTable(vi.fn());
    expect(screen.getByRole("button")).toHaveAttribute("tabindex", "0");
  });
});
