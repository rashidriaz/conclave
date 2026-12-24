import "./FilterPills.css";

export interface FilterPillOption {
  value: string;
  label: string;
}

export interface FilterPillsProps {
  options: FilterPillOption[];
  selected: string[];
  onChange: (selected: string[]) => void;
  "aria-label"?: string;
}

export function FilterPills({
  options,
  selected,
  onChange,
  "aria-label": ariaLabel = "Filters",
}: FilterPillsProps) {
  const toggle = (value: string) => {
    if (selected.includes(value)) {
      onChange(selected.filter((v) => v !== value));
    } else {
      onChange([...selected, value]);
    }
  };

  return (
    <div className="filter-pills" role="group" aria-label={ariaLabel}>
      {options.map((option) => {
        const isSelected = selected.includes(option.value);
        return (
          <button
            key={option.value}
            type="button"
            className={["filter-pill", isSelected ? "filter-pill--selected" : ""]
              .filter(Boolean)
              .join(" ")}
            aria-pressed={isSelected}
            onClick={() => { toggle(option.value); }}
          >
            {option.label}
          </button>
        );
      })}
    </div>
  );
}
