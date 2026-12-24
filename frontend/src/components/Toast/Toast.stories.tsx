import type { Meta, StoryObj } from "@storybook/react-vite";
import { ToastProvider, useToast } from "./ToastContext";
import { Button } from "../Button/Button";

function ToastDemo() {
  const { toast } = useToast();
  return (
    <div style={{ display: "flex", gap: 12, flexWrap: "wrap" }}>
      <Button variant="primary" onClick={() => toast("Ticket saved", { variant: "success" })}>
        Trigger success
      </Button>
      <Button variant="secondary" onClick={() => toast("New PR ready for review", { variant: "info" })}>
        Trigger info
      </Button>
      <Button
        variant="secondary"
        onClick={() => toast("Branch protection not applied", { variant: "warning" })}
      >
        Trigger warning
      </Button>
      <Button variant="danger" onClick={() => toast("Build failed", { variant: "danger", duration: 0 })}>
        Trigger danger (persistent)
      </Button>
    </div>
  );
}

const meta = {
  title: "Components/Toast",
  component: ToastDemo,
  tags: ["autodocs"],
  decorators: [
    (Story) => (
      <ToastProvider>
        <Story />
      </ToastProvider>
    ),
  ],
} satisfies Meta<typeof ToastDemo>;

export default meta;
type Story = StoryObj<typeof meta>;

export const Default: Story = {};
