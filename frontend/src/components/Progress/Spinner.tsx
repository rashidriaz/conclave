import type { HTMLAttributes } from "react";
import "./Progress.css";

export type SpinnerSize = "sm" | "md" | "lg";

export interface SpinnerProps extends HTMLAttributes<HTMLSpanElement> {
  size?: SpinnerSize;
  label?: string;
}

export function Spinner({ size = "md", label = "Loading", className, ...rest }: SpinnerProps) {
  const classes = ["spinner", `spinner--${size}`, className].filter(Boolean).join(" ");
  return <span className={classes} role="status" aria-label={label} {...rest} />;
}
