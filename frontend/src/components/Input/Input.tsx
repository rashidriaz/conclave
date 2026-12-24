import { forwardRef, useId, type InputHTMLAttributes } from "react";
import "./Input.css";

export interface InputProps extends InputHTMLAttributes<HTMLInputElement> {
  label?: string;
  helperText?: string;
  error?: string;
}

export const Input = forwardRef<HTMLInputElement, InputProps>(function Input(
  { label, helperText, error, id, className, required, ...rest },
  ref,
) {
  const generatedId = useId();
  const inputId = id ?? generatedId;
  const helperId = `${inputId}-helper`;
  const errorId = `${inputId}-error`;
  const hasError = Boolean(error);

  const classes = ["input", hasError ? "input--error" : "", className].filter(Boolean).join(" ");

  return (
    <div className="input-field">
      {label && (
        <label className="input-field__label" htmlFor={inputId}>
          {label}
          {required && <span className="input-field__required"> *</span>}
        </label>
      )}
      <input
        ref={ref}
        id={inputId}
        className={classes}
        required={required}
        aria-invalid={hasError || undefined}
        aria-describedby={hasError ? errorId : helperText ? helperId : undefined}
        {...rest}
      />
      {hasError ? (
        <p className="input-field__error" id={errorId} role="alert">
          {error}
        </p>
      ) : (
        helperText && (
          <p className="input-field__helper" id={helperId}>
            {helperText}
          </p>
        )
      )}
    </div>
  );
});
