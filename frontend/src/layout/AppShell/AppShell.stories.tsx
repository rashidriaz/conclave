import type { Meta, StoryObj } from "@storybook/react-vite";
import { AppShell } from "./AppShell";
import { SidebarNav, SidebarNavItem } from "../../components/SidebarNav/SidebarNav";
import { TicketBoard, type TicketColumn } from "../../screens/TicketBoard/TicketBoard";

const COLUMNS: TicketColumn[] = [
  {
    title: "Draft",
    tickets: [
      {
        key: "CNV-118",
        title: "Document graph screen: cross-link requirements to tasks",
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
        title: "CLI spawner: worktree create + billion-context wiring",
        status: "running",
        statusVariant: "info",
        tasksDone: 2,
        tasksTotal: 4,
        agents: ["Claude", "Codex"],
      },
    ],
  },
];

const meta = {
  title: "Layout/AppShell",
  component: AppShell,
  tags: ["autodocs"],
} satisfies Meta<typeof AppShell>;

export default meta;
type Story = StoryObj<typeof meta>;

export const MainScreen: Story = {
  args: {
    brand: "Conclave",
    nav: (
      <SidebarNav aria-label="Primary">
        <SidebarNavItem label="Tickets" active />
        <SidebarNavItem label="Document Graph" />
        <SidebarNavItem label="Orchestration" />
        <SidebarNavItem label="PR Reviews" />
        <SidebarNavItem label="Roles" />
        <SidebarNavItem label="Secrets" />
        <SidebarNavItem label="Settings" />
      </SidebarNav>
    ),
    children: <TicketBoard columns={COLUMNS} openCount={12} inReviewCount={3} />,
  },
};
