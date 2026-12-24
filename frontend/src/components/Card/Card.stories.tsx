import type { Meta, StoryObj } from "@storybook/react-vite";
import { fn } from "storybook/test";
import { Card } from "./Card";
import { Badge } from "../Badge/Badge";

const meta = {
  title: "Components/Card",
  component: Card,
  tags: ["autodocs"],
} satisfies Meta<typeof Card>;

export default meta;
type Story = StoryObj<typeof meta>;

export const Basic: Story = {
  args: { children: "Fix the login redirect" },
};

export const WithHeaderAndFooter: Story = {
  args: {
    header: "Fix the login redirect",
    children: "Users are redirected to the wrong page after signing in with SSO.",
    footer: "Updated 2 hours ago",
  },
};

export const Interactive: Story = {
  args: {
    onClick: fn(),
    header: (
      <>
        Fix the login redirect
        <Badge variant="warning">In Review</Badge>
      </>
    ),
    children: "Users are redirected to the wrong page after signing in with SSO.",
    footer: "Updated 2 hours ago",
  },
};
