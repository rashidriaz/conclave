import type { Meta, StoryObj } from "@storybook/react-vite";
import { Tooltip } from "./Tooltip";
import { Button } from "../Button/Button";

const meta = {
  title: "Components/Tooltip",
  component: Tooltip,
  tags: ["autodocs"],
  argTypes: {
    placement: { control: "select", options: ["top", "bottom", "left", "right"] },
  },
} satisfies Meta<typeof Tooltip>;

export default meta;
type Story = StoryObj<typeof meta>;

export const Top: Story = {
  args: {
    content: "Delete this ticket",
    placement: "top",
    children: <Button variant="danger">Delete</Button>,
  },
};

export const Bottom: Story = {
  args: {
    content: "Delete this ticket",
    placement: "bottom",
    children: <Button variant="danger">Delete</Button>,
  },
};

export const Left: Story = {
  args: {
    content: "Delete this ticket",
    placement: "left",
    children: <Button variant="danger">Delete</Button>,
  },
};

export const Right: Story = {
  args: {
    content: "Delete this ticket",
    placement: "right",
    children: <Button variant="danger">Delete</Button>,
  },
};
