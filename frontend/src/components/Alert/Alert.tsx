import type { HTMLAttributes, ReactNode } from "react";
import "./Alert.css";

export type AlertVariant = "info" | "success" | "warning" | "danger";

export interface AlertProps extends HTMLAttributes<HTMLDivElement> {
  variant?: AlertVariant;
  title?: string;
  onDismiss?: () => void;
  children?: ReactNode;
}

const ASSERTIVE_VARIANTS: AlertVariant[] = ["warning", "danger"];

export function Alert({
  variant = "info",
  title,
  onDismiss,
  className,
  children,
  ...rest
}: AlertProps) {
  const classes = ["alert", `alert--${variant}`, className].filter(Boolean).join(" ");
  const role = ASSERTIVE_VARIANTS.includes(variant) ? "alert" : "status";

  return (
    <div className={classes} role={role} {...rest}>
      <div className="alert__body">
        {title && <p className="alert__title">{title}</p>}
        {children && <div className="alert__message">{children}</div>}
      </div>
      {onDismiss && (
        <button
          type="button"
          className="alert__dismiss"
          aria-label="Dismiss"
          onClick={onDismiss}
        >
          &times;
        </button>
      )}
    </div>
  );
}
