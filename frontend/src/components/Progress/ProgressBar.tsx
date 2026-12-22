import type { HTMLAttributes } from "react";
import "./Progress.css";

export type ProgressVariant = "primary" | "success" | "danger";

export interface ProgressBarProps extends HTMLAttributes<HTMLDivElement> {
  value: number;
  max?: number;
  variant?: ProgressVariant;
  label?: string;
}

export function ProgressBar({
  value,
  max = 100,
  variant = "primary",
  label,
  className,
  ...rest
}: ProgressBarProps) {
  const clamped = Math.min(Math.max(value, 0), max);
  const percent = max > 0 ? (clamped / max) * 100 : 0;
  const classes = ["progress-bar", className].filter(Boolean).join(" ");

  return (
    <div className="progress-field">
      {label && <p className="progress-field__label">{label}</p>}
      <div
        className={classes}
        role="progressbar"
        aria-valuenow={clamped}
        aria-valuemin={0}
        aria-valuemax={max}
        {...rest}
      >
        <div
          className={`progress-bar__fill progress-bar__fill--${variant}`}
          style={{ width: `${String(percent)}%` }}
        />
      </div>
    </div>
  );
}
