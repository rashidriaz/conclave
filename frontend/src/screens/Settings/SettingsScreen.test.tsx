import { render, screen } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { describe, expect, it, vi } from "vitest";
import { SettingsScreen, type ClaudeAccount, type SettingsSection } from "./SettingsScreen";

const ACCOUNTS: ClaudeAccount[] = [
  { label: "console-key-1 (primary)", auth: "Console API key · sk-ant-…a91f", status: "idle" },
  {
    label: "claude-1",
    auth: "OAuth · CLAUDE_CONFIG_DIR=~/.claude-profiles/claude-1",
    status: "idle",
  },
];

const SECTIONS: SettingsSection[] = [
  {
    title: "Agents",
    fields: [
      {
        kind: "input",
        label: "Claude Code CLI path",
        hint: "binary path",
        defaultValue: "/usr/local/bin/claude",
      },
      {
        kind: "fixed",
        label: "Opposite-provider review",
        hint: "Claude reviews Codex, Codex reviews Claude",
      },
    ],
  },
  {
    title: "Local RAG",
    fields: [
      {
        kind: "toggle",
        id: "ragEnabled",
        label: "Enable pgvector retrieval",
        hint: "context search",
        defaultOn: true,
      },
      {
        kind: "select",
        label: "Embedding model",
        hint: "used to index documents",
        defaultValue: "text-embedding-3-large",
        options: ["text-embedding-3-large", "text-embedding-3-small"],
      },
    ],
  },
];

function renderScreen(onSave?: () => void, onResetToDefaults?: () => void) {
  return render(
    <SettingsScreen
      claudeAccounts={ACCOUNTS}
      sections={SECTIONS}
      onSave={onSave}
      onResetToDefaults={onResetToDefaults}
    />,
  );
}

describe("SettingsScreen", () => {
  it("renders Claude accounts with their auth details", () => {
    renderScreen();
    expect(screen.getByText("console-key-1 (primary)")).toBeInTheDocument();
    expect(screen.getByText("Console API key · sk-ant-…a91f")).toBeInTheDocument();
  });

  it("disconnects and reconnects an account", async () => {
    renderScreen();
    await userEvent.click(screen.getByRole("button", { name: "Disconnect claude-1" }));
    expect(screen.getByText("disconnected")).toBeInTheDocument();
    await userEvent.click(screen.getByRole("button", { name: "Reconnect claude-1" }));
    expect(screen.queryByText("disconnected")).not.toBeInTheDocument();
  });

  it("disables the pool toggle once the primary console key is disconnected", async () => {
    renderScreen();
    await userEvent.click(
      screen.getByRole("button", { name: "Disconnect console-key-1 (primary)" }),
    );
    expect(screen.getByRole("button", { name: "Distribute runs across the pool" })).toBeDisabled();
    expect(screen.getByText(/no Console API key connected/)).toBeInTheDocument();
  });

  it("toggles human-in-the-loop off and shows the warning", async () => {
    renderScreen();
    expect(screen.queryByText(/Agents can make mistakes/)).not.toBeInTheDocument();
    await userEvent.click(screen.getByRole("button", { name: "Human-in-the-loop by default" }));
    expect(screen.getByText(/Agents can make mistakes/)).toBeInTheDocument();
  });

  it("renders section fields: input, fixed badge, toggle, and select", () => {
    renderScreen();
    expect(screen.getByLabelText("Claude Code CLI path")).toHaveValue("/usr/local/bin/claude");
    expect(screen.getByText("always on · not configurable")).toBeInTheDocument();
    expect(screen.getByRole("button", { name: "Enable pgvector retrieval" })).toHaveAttribute(
      "aria-pressed",
      "true",
    );
    expect(screen.getByLabelText("Embedding model")).toHaveValue("text-embedding-3-large");
  });

  it("toggles a section field independently of others", async () => {
    renderScreen();
    const toggle = screen.getByRole("button", { name: "Enable pgvector retrieval" });
    await userEvent.click(toggle);
    expect(toggle).toHaveAttribute("aria-pressed", "false");
  });

  it("calls onSave and onResetToDefaults", async () => {
    const onSave = vi.fn();
    const onResetToDefaults = vi.fn();
    renderScreen(onSave, onResetToDefaults);
    await userEvent.click(screen.getByRole("button", { name: "Save changes" }));
    await userEvent.click(screen.getByRole("button", { name: "Reset to defaults" }));
    expect(onSave).toHaveBeenCalledTimes(1);
    expect(onResetToDefaults).toHaveBeenCalledTimes(1);
  });
});
