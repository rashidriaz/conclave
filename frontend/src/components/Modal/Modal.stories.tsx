import { useState } from "react";
import type { Meta, StoryObj } from "@storybook/react-vite";
import { Modal } from "./Modal";
import { Button } from "../Button/Button";

const meta = {
  title: "Components/Modal",
  component: Modal,
  tags: ["autodocs"],
  args: { open: true, onClose: () => undefined, title: "" },
} satisfies Meta<typeof Modal>;

export default meta;
type Story = StoryObj<typeof meta>;

function ModalDemo() {
  const [open, setOpen] = useState(true);
  return (
    <div>
      <Button onClick={() => { setOpen(true); }}>Open modal</Button>
      <Modal
        open={open}
        onClose={() => { setOpen(false); }}
        title="Delete ticket"
        footer={
          <>
            <Button variant="secondary" onClick={() => { setOpen(false); }}>
              Cancel
            </Button>
            <Button variant="danger" onClick={() => { setOpen(false); }}>
              Delete
            </Button>
          </>
        }
      >
        Are you sure you want to delete this ticket? This action cannot be undone.
      </Modal>
    </div>
  );
}

export const Default: Story = {
  render: () => <ModalDemo />,
};

function NoFooterDemo() {
  const [open, setOpen] = useState(true);
  return (
    <div>
      <Button onClick={() => { setOpen(true); }}>Open modal</Button>
      <Modal open={open} onClose={() => { setOpen(false); }} title="Build log">
        No footer actions - just informational content.
      </Modal>
    </div>
  );
}

export const WithoutFooter: Story = {
  render: () => <NoFooterDemo />,
};
