import { Avatar } from "../Avatar/Avatar";
import "./AgentChip.css";

export type AgentStatus = "idle" | "working" | "blocked" | "done";

export interface AgentChipProps {
  name: string;
  status?: AgentStatus;
  avatarSrc?: string;
}

const STATUS_LABEL: Record<AgentStatus, string> = {
  idle: "Idle",
  working: "Working",
  blocked: "Blocked",
  done: "Done",
};

export function AgentChip({ name, status = "idle", avatarSrc }: AgentChipProps) {
  return (
    <span className="agent-chip">
      <Avatar name={name} src={avatarSrc} size="sm" />
      <span className="agent-chip__name">{name}</span>
      <span
        className={`agent-chip__status agent-chip__status--${status}`}
        aria-label={`Status: ${STATUS_LABEL[status]}`}
      >
        {STATUS_LABEL[status]}
      </span>
    </span>
  );
}
