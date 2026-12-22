import { forwardRef, useId, type TextareaHTMLAttributes } from "react";
import "./Textarea.css";

export interface TextareaProps extends TextareaHTMLAttributes<HTMLTextAreaElement> {
  label?: string;
  helperText?: string;
  error?: string;
}

export const Textarea = forwardRef<HTMLTextAreaElement, TextareaProps>(function Textarea(
  { label, helperText, error, id, className, required, rows = 4, ...rest },
  ref,
) {
  const generatedId = useId();
  const inputId = id ?? generatedId;
  const helperId = `${inputId}-helper`;
  const errorId = `${inputId}-error`;
  const hasError = Boolean(error);

  const classes = ["textarea", hasError ? "textarea--error" : "", className]
    .filter(Boolean)
    .join(" ");

  return (
    <div className="textarea-field">
      {label && (
        <label className="textarea-field__label" htmlFor={inputId}>
          {label}
          {required && <span className="textarea-field__required"> *</span>}
        </label>
      )}
      <textarea
        ref={ref}
        id={inputId}
        className={classes}
        required={required}
        rows={rows}
        aria-invalid={hasError}
        aria-describedby={hasError ? errorId : helperText ? helperId : undefined}
        {...rest}
      />
      {hasError ? (
        <p className="textarea-field__error" id={errorId} role="alert">
          {error}
        </p>
      ) : (
        helperText && (
          <p className="textarea-field__helper" id={helperId}>
            {helperText}
          </p>
        )
      )}
    </div>
  );
});
