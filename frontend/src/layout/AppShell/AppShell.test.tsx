import { render, screen } from "@testing-library/react";
import { describe, expect, it } from "vitest";
import { AppShell } from "./AppShell";

describe("AppShell", () => {
  it("renders the brand, nav, and content", () => {
    render(
      <AppShell brand="Conclave" nav={<nav>nav-content</nav>}>
        <p>main-content</p>
      </AppShell>,
    );
    expect(screen.getByText("Conclave")).toBeInTheDocument();
    expect(screen.getByText("nav-content")).toBeInTheDocument();
    expect(screen.getByText("main-content")).toBeInTheDocument();
  });

  it("renders content inside a main landmark", () => {
    render(
      <AppShell brand="Conclave" nav={<nav />}>
        <p>main-content</p>
      </AppShell>,
    );
    expect(screen.getByRole("main")).toContainElement(screen.getByText("main-content"));
  });
});
