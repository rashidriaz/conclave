import { forwardRef, type ChangeEvent, type InputHTMLAttributes } from "react";
import "./Search.css";

export interface SearchProps extends Omit<InputHTMLAttributes<HTMLInputElement>, "type" | "onChange"> {
  label?: string;
  value: string;
  onChange: (value: string) => void;
  onClear?: () => void;
}

export const Search = forwardRef<HTMLInputElement, SearchProps>(function Search(
  { label = "Search", value, onChange, onClear, placeholder = "Search...", className, ...rest },
  ref,
) {
  const handleChange = (e: ChangeEvent<HTMLInputElement>) => {
    onChange(e.target.value);
  };

  const handleClear = () => {
    onChange("");
    onClear?.();
  };

  return (
    <div className={["search", className].filter(Boolean).join(" ")}>
      <svg
        className="search__icon"
        viewBox="0 0 20 20"
        aria-hidden="true"
        xmlns="http://www.w3.org/2000/svg"
      >
        <circle cx="9" cy="9" r="6.5" fill="none" stroke="currentColor" strokeWidth="1.6" />
        <line
          x1="13.6"
          y1="13.6"
          x2="18"
          y2="18"
          stroke="currentColor"
          strokeWidth="1.6"
          strokeLinecap="round"
        />
      </svg>
      <input
        ref={ref}
        type="search"
        className="search__input"
        aria-label={label}
        value={value}
        onChange={handleChange}
        placeholder={placeholder}
        {...rest}
      />
      {value && (
        <button
          type="button"
          className="search__clear"
          aria-label="Clear search"
          onClick={handleClear}
        >
          &times;
        </button>
      )}
    </div>
  );
});
