import type { Meta, StoryObj } from "@storybook/react-vite";
import { Spinner } from "./Spinner";
import { ProgressBar } from "./ProgressBar";

const spinnerMeta = {
  title: "Components/Spinner",
  component: Spinner,
  tags: ["autodocs"],
  argTypes: {
    size: { control: "select", options: ["sm", "md", "lg"] },
  },
} satisfies Meta<typeof Spinner>;

export default spinnerMeta;
type SpinnerStory = StoryObj<typeof spinnerMeta>;

export const Default: SpinnerStory = { args: {} };

export const Sizes: SpinnerStory = {
  render: () => (
    <div style={{ display: "flex", gap: 16, alignItems: "center" }}>
      <Spinner size="sm" />
      <Spinner size="md" />
      <Spinner size="lg" />
    </div>
  ),
};

export const WithProgressBar: SpinnerStory = {
  render: () => (
    <div style={{ display: "flex", flexDirection: "column", gap: 16, width: 240 }}>
      <ProgressBar value={30} label="Indexing files" />
      <ProgressBar value={70} variant="success" label="Build complete" />
      <ProgressBar value={90} variant="danger" label="Storage nearly full" />
    </div>
  ),
};
