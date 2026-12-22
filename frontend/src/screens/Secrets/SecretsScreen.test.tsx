import { render, screen, within } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { describe, expect, it } from "vitest";
import { SecretsScreen, type Secret } from "./SecretsScreen";

const SECRETS: Secret[] = [
  { name: "ANTHROPIC_API_KEY", scope: "global", suffix: "a91f", rotated: "14d ago" },
  { name: "CNV-104_DEPLOY_KEY", scope: "per-ticket", suffix: "f04a", rotated: "2d ago" },
];

const TICKET_OPTIONS = [
  { value: "CNV-104", label: "CNV-104 — CLI spawner" },
  { value: "CNV-108", label: "CNV-108 — Local RAG retrieval" },
];

function renderScreen() {
  return render(<SecretsScreen secrets={SECRETS} ticketOptions={TICKET_OPTIONS} />);
}

describe("SecretsScreen", () => {
  it("renders each secret with a masked value", () => {
    renderScreen();
    expect(screen.getByText("ANTHROPIC_API_KEY")).toBeInTheDocument();
    expect(screen.getByText("••••••••a91f")).toBeInTheDocument();
    expect(screen.getByText("14d ago")).toBeInTheDocument();
  });

  it("rotates a secret, updating its rotated time and hiding Rotate", async () => {
    renderScreen();
    const row = screen.getByText("ANTHROPIC_API_KEY").closest("tr");
    if (!row) throw new Error("row not found");
    await userEvent.click(within(row).getByRole("button", { name: "Rotate" }));
    expect(within(row).getByText("just now")).toBeInTheDocument();
    expect(within(row).getByText("Rotated")).toBeInTheDocument();
  });

  it("opens the revoke confirm dialog and revokes on confirm", async () => {
    renderScreen();
    const row = screen.getByText("ANTHROPIC_API_KEY").closest("tr");
    if (!row) throw new Error("row not found");
    await userEvent.click(within(row).getByRole("button", { name: "Revoke" }));
    const dialog = screen.getByRole("dialog", { name: "Revoke ANTHROPIC_API_KEY?" });
    await userEvent.click(within(dialog).getByRole("button", { name: "Revoke" }));
    expect(within(row).getByText("revoked")).toBeInTheDocument();
  });

  it("opens the Add secret dialog and shows the ticket select only in per-ticket scope", async () => {
    renderScreen();
    await userEvent.click(screen.getByRole("button", { name: "+ Add secret" }));
    expect(screen.getByRole("dialog", { name: "Add a secret" })).toBeInTheDocument();
    expect(screen.queryByLabelText("Ticket")).not.toBeInTheDocument();
    await userEvent.selectOptions(screen.getByLabelText("Scope"), "per-ticket");
    expect(screen.getByLabelText("Ticket")).toBeInTheDocument();
  });

  it("adds a new secret to the table on save", async () => {
    renderScreen();
    await userEvent.click(screen.getByRole("button", { name: "+ Add secret" }));
    await userEvent.type(screen.getByLabelText("Name"), "NEW_API_KEY");
    await userEvent.click(screen.getByRole("button", { name: "Save to keychain" }));
    expect(screen.getByText("NEW_API_KEY")).toBeInTheDocument();
  });
});
