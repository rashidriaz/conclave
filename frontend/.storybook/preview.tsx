import { definePreview } from "@storybook/react-vite";
import a11yAddon from "@storybook/addon-a11y";

export default definePreview({
  addons: [a11yAddon()],
  parameters: {
    controls: {
      matchers: {
        color: /(background|color)$/i,
        date: /Date$/i,
      },
    },
  },
});
