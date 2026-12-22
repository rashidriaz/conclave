import { cloneElement, useId, useState, type ReactElement, type ReactNode } from "react";
import "./Tooltip.css";

export type TooltipPlacement = "top" | "bottom" | "left" | "right";

export interface TooltipProps {
  content: ReactNode;
  placement?: TooltipPlacement;
  children: ReactElement<{ "aria-describedby"?: string }>;
}

export function Tooltip({ content, placement = "top", children }: TooltipProps) {
  const [visible, setVisible] = useState(false);
  const tooltipId = useId();

  const show = () => { setVisible(true); };
  const hide = () => { setVisible(false); };

  return (
    <span
      className="tooltip-wrapper"
      onMouseEnter={show}
      onMouseLeave={hide}
      onFocus={show}
      onBlur={hide}
    >
      {cloneElement(children, { "aria-describedby": tooltipId })}
      {visible && (
        <span role="tooltip" id={tooltipId} className={`tooltip tooltip--${placement}`}>
          {content}
        </span>
      )}
    </span>
  );
}
