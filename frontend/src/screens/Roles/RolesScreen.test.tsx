import { render, screen } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { describe, expect, it } from "vitest";
import { RolesScreen, type Role } from "./RolesScreen";

const ROLES: Role[] = [
  {
    name: "Implementer + Reviewer",
    scope: "primary ticket work",
    permissions: [
      { label: "Spawn an AgentRun", mark: "allowed" },
      { label: "Review own PRs", mark: "denied" },
      { label: "Write-back to Jira", mark: "gated" },
    ],
  },
];

describe("RolesScreen", () => {
  it("renders each role with its scope and permissions", () => {
    render(<RolesScreen roles={ROLES} />);
    expect(screen.getByText("Implementer + Reviewer")).toBeInTheDocument();
    expect(screen.getByText("primary ticket work")).toBeInTheDocument();
    expect(screen.getByText("Spawn an AgentRun")).toBeInTheDocument();
  });

  it("opens the New role dialog", async () => {
    render(<RolesScreen roles={ROLES} />);
    await userEvent.click(screen.getByRole("button", { name: "+ New role" }));
    expect(screen.getByRole("dialog", { name: "New role" })).toBeInTheDocument();
  });

  it("disables Create role until a name and instructions are given", async () => {
    render(<RolesScreen roles={ROLES} />);
    await userEvent.click(screen.getByRole("button", { name: "+ New role" }));
    expect(screen.getByRole("button", { name: "Create role" })).toBeDisabled();
    await userEvent.type(screen.getByLabelText("Role name"), "Release Manager");
    await userEvent.type(screen.getByLabelText("Instructions"), "Can cut releases.");
    expect(screen.getByRole("button", { name: "Create role" })).toBeEnabled();
  });

  it("adds a new role to the list on confirm", async () => {
    render(<RolesScreen roles={ROLES} />);
    await userEvent.click(screen.getByRole("button", { name: "+ New role" }));
    await userEvent.type(screen.getByLabelText("Role name"), "Release Manager");
    await userEvent.type(screen.getByLabelText("Instructions"), "Can cut releases.");
    await userEvent.click(screen.getByRole("button", { name: "Create role" }));
    expect(screen.getByText("Release Manager")).toBeInTheDocument();
    expect(screen.queryByRole("dialog")).not.toBeInTheDocument();
  });

  it("switches to Import mode and requires a chosen file before enabling Create", async () => {
    render(<RolesScreen roles={ROLES} />);
    await userEvent.click(screen.getByRole("button", { name: "+ New role" }));
    await userEvent.click(screen.getByRole("button", { name: "Import a file" }));
    await userEvent.type(screen.getByLabelText("Role name"), "Release Manager");
    expect(screen.getByRole("button", { name: "Create role" })).toBeDisabled();
    await userEvent.click(screen.getByRole("button", { name: "Choose file…" }));
    expect(screen.getByRole("button", { name: "Create role" })).toBeEnabled();
  });
});
