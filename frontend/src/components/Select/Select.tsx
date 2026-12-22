import { forwardRef, useId, type SelectHTMLAttributes } from "react";
import "./Select.css";

export interface SelectOption {
  value: string;
  label: string;
}

export interface SelectProps extends SelectHTMLAttributes<HTMLSelectElement> {
  label?: string;
  helperText?: string;
  error?: string;
  options: SelectOption[];
  placeholder?: string;
}

export const Select = forwardRef<HTMLSelectElement, SelectProps>(function Select(
  { label, helperText, error, id, className, required, options, placeholder, ...rest },
  ref,
) {
  const generatedId = useId();
  const selectId = id ?? generatedId;
  const helperId = `${selectId}-helper`;
  const errorId = `${selectId}-error`;
  const hasError = Boolean(error);

  const classes = ["select", hasError ? "select--error" : "", className].filter(Boolean).join(" ");

  return (
    <div className="select-field">
      {label && (
        <label className="select-field__label" htmlFor={selectId}>
          {label}
          {required && <span className="select-field__required"> *</span>}
        </label>
      )}
      <select
        ref={ref}
        id={selectId}
        className={classes}
        required={required}
        aria-invalid={hasError}
        aria-describedby={hasError ? errorId : helperText ? helperId : undefined}
        defaultValue={rest.value === undefined && rest.defaultValue === undefined ? "" : undefined}
        {...rest}
      >
        {placeholder && (
          <option value="" disabled>
            {placeholder}
          </option>
        )}
        {options.map((option) => (
          <option key={option.value} value={option.value}>
            {option.label}
          </option>
        ))}
      </select>
      {hasError ? (
        <p className="select-field__error" id={errorId} role="alert">
          {error}
        </p>
      ) : (
        helperText && (
          <p className="select-field__helper" id={helperId}>
            {helperText}
          </p>
        )
      )}
    </div>
  );
});
