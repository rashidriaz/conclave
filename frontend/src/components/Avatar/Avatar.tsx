import type { HTMLAttributes } from "react";
import "./Avatar.css";

export type AvatarSize = "sm" | "md" | "lg";
export type AvatarStatus = "online" | "offline" | "busy";

export interface AvatarProps extends HTMLAttributes<HTMLSpanElement> {
  name: string;
  src?: string;
  size?: AvatarSize;
  status?: AvatarStatus;
}

function initialsFor(name: string): string {
  const parts = name.trim().split(/\s+/).filter(Boolean);
  if (parts.length === 0) return "";
  if (parts.length === 1) return parts[0].slice(0, 2).toUpperCase();
  return (parts[0][0] + parts[parts.length - 1][0]).toUpperCase();
}

export function Avatar({ name, src, size = "md", status, className, ...rest }: AvatarProps) {
  const classes = ["avatar", `avatar--${size}`, className].filter(Boolean).join(" ");

  return (
    <span className={classes} {...rest}>
      {src ? (
        <img className="avatar__image" src={src} alt={name} />
      ) : (
        <span className="avatar__initials" aria-label={name} role="img">
          {initialsFor(name)}
        </span>
      )}
      {status && <span className={`avatar__status avatar__status--${status}`} aria-label={status} />}
    </span>
  );
}
