import type { Meta, StoryObj } from "@storybook/react-vite";
import { useState } from "react";
import { SidebarNav, SidebarNavItem } from "./SidebarNav";

const meta = {
  title: "Components/SidebarNav",
  component: SidebarNav,
  tags: ["autodocs"],
  args: { children: null },
} satisfies Meta<typeof SidebarNav>;

export default meta;
type Story = StoryObj<typeof meta>;

export const Default: Story = {
  render: () => (
    <SidebarNav aria-label="Primary">
      <SidebarNavItem label="Tickets" active />
      <SidebarNavItem label="Planning" />
      <SidebarNavItem label="Document Graph" />
      <SidebarNavItem label="Orchestration" badge={3} />
      <SidebarNavItem label="Roles" />
      <SidebarNavItem label="Settings" />
    </SidebarNav>
  ),
};

export const Interactive: Story = {
  render: () => {
    function Demo() {
      const [activeLabel, setActiveLabel] = useState("Tickets");
      const items = ["Tickets", "Planning", "Document Graph", "Orchestration"];
      return (
        <SidebarNav aria-label="Primary">
          {items.map((label) => (
            <SidebarNavItem
              key={label}
              label={label}
              active={label === activeLabel}
              onClick={() => {
                setActiveLabel(label);
              }}
            />
          ))}
        </SidebarNav>
      );
    }
    return <Demo />;
  },
};
