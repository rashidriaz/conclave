import { useId, type ChangeEvent } from "react";
import "./RadioGroup.css";

export interface RadioOption {
  value: string;
  label: string;
}

export interface RadioGroupProps {
  name?: string;
  label: string;
  options: RadioOption[];
  value?: string;
  defaultValue?: string;
  onChange?: (value: string) => void;
  helperText?: string;
  error?: string;
  disabled?: boolean;
}

export function RadioGroup({
  name,
  label,
  options,
  value,
  defaultValue,
  onChange,
  helperText,
  error,
  disabled,
}: RadioGroupProps) {
  const generatedName = useId();
  const groupName = name ?? generatedName;
  const hasError = Boolean(error);

  const handleChange = (e: ChangeEvent<HTMLInputElement>) => {
    onChange?.(e.target.value);
  };

  return (
    <fieldset className="radio-group" disabled={disabled}>
      <legend className="radio-group__legend">{label}</legend>
      <div className="radio-group__options">
        {options.map((option) => (
          <label key={option.value} className="radio-group__row">
            <input
              type="radio"
              className="radio-group__input"
              name={groupName}
              value={option.value}
              checked={value !== undefined ? value === option.value : undefined}
              defaultChecked={value === undefined ? defaultValue === option.value : undefined}
              onChange={handleChange}
              aria-invalid={hasError}
            />
            <span className="radio-group__option-label">{option.label}</span>
          </label>
        ))}
      </div>
      {hasError ? (
        <p className="radio-group__error" role="alert">
          {error}
        </p>
      ) : (
        helperText && <p className="radio-group__helper">{helperText}</p>
      )}
    </fieldset>
  );
}
