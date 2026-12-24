import { forwardRef, useId, type InputHTMLAttributes } from "react";
import "./Checkbox.css";

export interface CheckboxProps extends Omit<InputHTMLAttributes<HTMLInputElement>, "type"> {
  label: string;
  helperText?: string;
  error?: string;
}

export const Checkbox = forwardRef<HTMLInputElement, CheckboxProps>(function Checkbox(
  { label, helperText, error, id, className, ...rest },
  ref,
) {
  const generatedId = useId();
  const inputId = id ?? generatedId;
  const hasError = Boolean(error);

  return (
    <div className="checkbox-field">
      <label className="checkbox-field__row" htmlFor={inputId}>
        <input
          ref={ref}
          type="checkbox"
          id={inputId}
          className={["checkbox", className].filter(Boolean).join(" ")}
          aria-invalid={hasError}
          {...rest}
        />
        <span className="checkbox-field__label">{label}</span>
      </label>
      {hasError ? (
        <p className="checkbox-field__error" role="alert">
          {error}
        </p>
      ) : (
        helperText && <p className="checkbox-field__helper">{helperText}</p>
      )}
    </div>
  );
});
