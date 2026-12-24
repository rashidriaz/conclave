import { useId, useRef, useState, type KeyboardEvent, type ReactNode } from "react";
import "./Tabs.css";

export interface TabItem {
  id: string;
  label: string;
  content: ReactNode;
}

export interface TabsProps {
  tabs: TabItem[];
  defaultTab?: string;
  value?: string;
  onChange?: (id: string) => void;
}

export function Tabs({ tabs, defaultTab, value, onChange }: TabsProps) {
  const baseId = useId();
  const [internalValue, setInternalValue] = useState(defaultTab ?? tabs[0]?.id);
  const tabRefs = useRef<Record<string, HTMLButtonElement | null>>({});

  const fallbackValue = defaultTab ?? tabs[0]?.id;
  const reconciledInternalValue = tabs.some((tab) => tab.id === internalValue)
    ? internalValue
    : fallbackValue;
  const activeId = value ?? reconciledInternalValue;

  const selectTab = (id: string) => {
    if (value === undefined) setInternalValue(id);
    onChange?.(id);
  };

  const handleKeyDown = (e: KeyboardEvent<HTMLButtonElement>, index: number) => {
    if (e.key !== "ArrowRight" && e.key !== "ArrowLeft") return;
    e.preventDefault();
    const delta = e.key === "ArrowRight" ? 1 : -1;
    const nextIndex = (index + delta + tabs.length) % tabs.length;
    const nextTab = tabs[nextIndex];
    selectTab(nextTab.id);
    tabRefs.current[nextTab.id]?.focus();
  };

  const activeTab = tabs.find((t) => t.id === activeId);

  return (
    <div className="tabs">
      <div className="tabs__list" role="tablist">
        {tabs.map((tab, index) => {
          const selected = tab.id === activeId;
          return (
            <button
              key={tab.id}
              ref={(el) => {
                tabRefs.current[tab.id] = el;
              }}
              type="button"
              role="tab"
              id={`${baseId}-tab-${tab.id}`}
              aria-selected={selected}
              aria-controls={`${baseId}-panel-${tab.id}`}
              tabIndex={selected ? 0 : -1}
              className={["tabs__tab", selected ? "tabs__tab--active" : ""]
                .filter(Boolean)
                .join(" ")}
              onClick={() => { selectTab(tab.id); }}
              onKeyDown={(e) => { handleKeyDown(e, index); }}
            >
              {tab.label}
            </button>
          );
        })}
      </div>
      {activeTab && (
        <div
          className="tabs__panel"
          role="tabpanel"
          id={`${baseId}-panel-${activeTab.id}`}
          aria-labelledby={`${baseId}-tab-${activeTab.id}`}
          tabIndex={0}
        >
          {activeTab.content}
        </div>
      )}
    </div>
  );
}
