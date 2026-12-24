import { useState } from "react";
import type { Meta, StoryObj } from "@storybook/react-vite";
import { Pagination } from "./Pagination";

const meta = {
  title: "Components/Pagination",
  component: Pagination,
  tags: ["autodocs"],
  args: { onPageChange: () => undefined },
} satisfies Meta<typeof Pagination>;

export default meta;
type Story = StoryObj<typeof meta>;

function ControlledPagination(props: React.ComponentProps<typeof Pagination>) {
  const [page, setPage] = useState(props.currentPage);
  return <Pagination {...props} currentPage={page} onPageChange={setPage} />;
}

export const FewPages: Story = {
  render: (args) => <ControlledPagination {...args} />,
  args: { currentPage: 1, totalPages: 5 },
};

export const ManyPages: Story = {
  render: (args) => <ControlledPagination {...args} />,
  args: { currentPage: 10, totalPages: 42 },
};
