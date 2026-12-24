import type { Decorator } from "@storybook/react-vite";
import { definePreview } from "@storybook/react-vite";
import a11yAddon from "@storybook/addon-a11y";
import "../src/theme/tokens.css";

const withTheme: Decorator = (Story, context) => {
  const theme = context.globals.theme as "light" | "dark" | "system" | undefined;
  if (!theme || theme === "system") {
    document.documentElement.removeAttribute("data-theme");
  } else {
    document.documentElement.setAttribute("data-theme", theme);
  }
  return <Story />;
};

export default definePreview({
  addons: [a11yAddon()],
  decorators: [withTheme],
  globalTypes: {
    theme: {
      description: "Theme mode",
      toolbar: {
        title: "Theme",
        icon: "mirror",
        items: [
          { value: "light", title: "Light" },
          { value: "dark", title: "Dark" },
          { value: "system", title: "System" },
        ],
        dynamicTitle: true,
      },
    },
  },
  initialGlobals: {
    theme: "light",
  },
  parameters: {
    controls: {
      matchers: {
        color: /(background|color)$/i,
        date: /Date$/i,
      },
    },
  },
});
