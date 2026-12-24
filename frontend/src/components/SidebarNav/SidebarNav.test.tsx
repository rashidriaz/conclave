import { render, screen } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { describe, expect, it, vi } from "vitest";
import { SidebarNav, SidebarNavItem } from "./SidebarNav";

describe("SidebarNav", () => {
  it("renders as a labeled navigation landmark", () => {
    render(
      <SidebarNav aria-label="Primary">
        <SidebarNavItem label="Tickets" />
      </SidebarNav>,
    );
    expect(screen.getByRole("navigation", { name: "Primary" })).toBeInTheDocument();
  });

  it("renders each item's label", () => {
    render(
      <SidebarNav>
        <SidebarNavItem label="Tickets" />
        <SidebarNavItem label="Planning" />
      </SidebarNav>,
    );
    expect(screen.getByText("Tickets")).toBeInTheDocument();
    expect(screen.getByText("Planning")).toBeInTheDocument();
  });

  it("marks the active item with aria-current", () => {
    render(
      <SidebarNav>
        <SidebarNavItem label="Tickets" active />
        <SidebarNavItem label="Planning" />
      </SidebarNav>,
    );
    expect(screen.getByRole("button", { name: /Tickets/ })).toHaveAttribute("aria-current", "page");
    expect(screen.getByRole("button", { name: /Planning/ })).not.toHaveAttribute("aria-current");
  });

  it("renders a badge when given", () => {
    render(
      <SidebarNav>
        <SidebarNavItem label="Tickets" badge={7} />
      </SidebarNav>,
    );
    expect(screen.getByText("7")).toBeInTheDocument();
  });

  it("calls onClick when an item is activated", async () => {
    const onClick = vi.fn();
    render(
      <SidebarNav>
        <SidebarNavItem label="Tickets" onClick={onClick} />
      </SidebarNav>,
    );
    await userEvent.click(screen.getByRole("button", { name: "Tickets" }));
    expect(onClick).toHaveBeenCalledTimes(1);
  });

  it("applies the active class only to the active item", () => {
    render(
      <SidebarNav>
        <SidebarNavItem label="Tickets" active />
        <SidebarNavItem label="Planning" />
      </SidebarNav>,
    );
    expect(screen.getByRole("button", { name: "Tickets" })).toHaveClass("sidebar-nav__item--active");
    expect(screen.getByRole("button", { name: "Planning" })).not.toHaveClass("sidebar-nav__item--active");
  });
});
