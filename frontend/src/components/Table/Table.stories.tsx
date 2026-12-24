import type { Meta, StoryObj } from "@storybook/react-vite";
import { fn } from "storybook/test";
import { Table, TableBody, TableCell, TableHead, TableHeaderCell, TableRow } from "./Table";
import { Badge } from "../Badge/Badge";

const TICKETS = [
  { title: "Fix the login redirect", status: "In Review", variant: "warning" as const },
  { title: "Add worktree sync", status: "In Progress", variant: "info" as const },
  { title: "Record the pgvector decision", status: "Done", variant: "success" as const },
];

const meta = {
  title: "Components/Table",
  component: Table,
  tags: ["autodocs"],
} satisfies Meta<typeof Table>;

export default meta;
type Story = StoryObj<typeof meta>;

export const TicketList: Story = {
  render: () => (
    <Table>
      <TableHead>
        <TableRow>
          <TableHeaderCell>Ticket</TableHeaderCell>
          <TableHeaderCell>Status</TableHeaderCell>
        </TableRow>
      </TableHead>
      <TableBody>
        {TICKETS.map((ticket) => (
          <TableRow key={ticket.title}>
            <TableCell>{ticket.title}</TableCell>
            <TableCell>
              <Badge variant={ticket.variant}>{ticket.status}</Badge>
            </TableCell>
          </TableRow>
        ))}
      </TableBody>
    </Table>
  ),
};

export const InteractiveRows: Story = {
  render: () => (
    <Table>
      <TableHead>
        <TableRow>
          <TableHeaderCell>Ticket</TableHeaderCell>
          <TableHeaderCell>Status</TableHeaderCell>
        </TableRow>
      </TableHead>
      <TableBody>
        {TICKETS.map((ticket) => (
          <TableRow key={ticket.title} onClick={fn()}>
            <TableCell>{ticket.title}</TableCell>
            <TableCell>
              <Badge variant={ticket.variant}>{ticket.status}</Badge>
            </TableCell>
          </TableRow>
        ))}
      </TableBody>
    </Table>
  ),
};
