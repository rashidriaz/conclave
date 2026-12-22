import type { ReactNode } from "react";
import "./SidebarNav.css";

export interface SidebarNavItemProps {
  label: string;
  icon?: ReactNode;
  active?: boolean;
  badge?: string | number;
  onClick?: () => void;
}

export function SidebarNavItem({ label, icon, active = false, badge, onClick }: SidebarNavItemProps) {
  return (
    <li>
      <button
        type="button"
        className={`sidebar-nav__item${active ? " sidebar-nav__item--active" : ""}`}
        aria-current={active ? "page" : undefined}
        onClick={onClick}
      >
        {icon && <span className="sidebar-nav__icon">{icon}</span>}
        <span className="sidebar-nav__label">{label}</span>
        {badge !== undefined && <span className="sidebar-nav__badge">{badge}</span>}
      </button>
    </li>
  );
}

export interface SidebarNavProps {
  children: ReactNode;
  "aria-label"?: string;
}

export function SidebarNav({ children, "aria-label": ariaLabel = "Main" }: SidebarNavProps) {
  return (
    <nav aria-label={ariaLabel}>
      <ul className="sidebar-nav">{children}</ul>
    </nav>
  );
}
