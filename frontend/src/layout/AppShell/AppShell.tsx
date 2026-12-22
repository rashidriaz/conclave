import type { ReactNode } from "react";
import "./AppShell.css";

export interface AppShellProps {
  brand: ReactNode;
  nav: ReactNode;
  children: ReactNode;
}

export function AppShell({ brand, nav, children }: AppShellProps) {
  return (
    <div className="app-shell">
      <aside className="app-shell__sidebar">
        <div className="app-shell__brand">{brand}</div>
        {nav}
      </aside>
      <main className="app-shell__content">{children}</main>
    </div>
  );
}
