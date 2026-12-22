import type { Meta, StoryObj } from "@storybook/react-vite";
import { Tabs } from "./Tabs";

const meta = {
  title: "Components/Tabs",
  component: Tabs,
  tags: ["autodocs"],
} satisfies Meta<typeof Tabs>;

export default meta;
type Story = StoryObj<typeof meta>;

export const DocumentGraphTabs: Story = {
  args: {
    tabs: [
      { id: "plan", label: "Plan", content: "Milestone roadmap and phase breakdown." },
      { id: "agents", label: "Agents", content: "Which agent owns each ticket right now." },
      { id: "chat", label: "Chat", content: "Conversation history for this ticket." },
      { id: "documents", label: "Documents", content: "Linked design docs and decision records." },
      { id: "activity", label: "Activity", content: "Recent commits, PRs, and status changes." },
    ],
  },
};

export const ThreeTabs: Story = {
  args: {
    tabs: [
      { id: "a", label: "Overview", content: "Overview content." },
      { id: "b", label: "Details", content: "Details content." },
      { id: "c", label: "History", content: "History content." },
    ],
  },
};
