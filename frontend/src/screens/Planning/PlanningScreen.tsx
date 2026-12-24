import { useState } from "react";
import { Badge } from "../../components/Badge/Badge";
import { Avatar } from "../../components/Avatar/Avatar";
import { Button } from "../../components/Button/Button";
import "./PlanningScreen.css";

export type PlanningAgent = "claude" | "codex";

interface ChatMessage {
  from: "agent" | "user";
  text: string;
}

const AGENT_NAME: Record<PlanningAgent, string> = { claude: "Claude Code", codex: "Codex CLI" };

const SCRIPTED_MESSAGES: Record<PlanningAgent, ChatMessage[]> = {
  claude: [
    {
      from: "agent",
      text: "I've read the ticket. Before I propose sub-tasks — should Rotate reuse the same entry, or create a new one and repoint consumers?",
    },
    { from: "user", text: "Reuse the same entry. Repointing consumers on every rotation isn't realistic for a single-user tool." },
    { from: "agent", text: "Got it. Proposing sub-tasks now." },
  ],
  codex: [
    {
      from: "agent",
      text: "Reading the ticket now. One thing before sub-tasks: should the revoke confirm block synchronously, or queue the delete and fail dependent runs asynchronously?",
    },
    { from: "user", text: "Block synchronously — it's a single-user tool, no need for async here." },
    { from: "agent", text: "Understood. Proposing sub-tasks now." },
  ],
};

export interface PlanningScreenProps {
  ticketKey: string;
  title: string;
  statusLabel: string;
  jiraSummary: string;
  acceptanceCriteria: string[];
  jiraUrl: string;
  subTasks: string[];
  onBack?: () => void;
}

export function PlanningScreen({
  ticketKey,
  title,
  statusLabel,
  jiraSummary,
  acceptanceCriteria,
  jiraUrl,
  subTasks,
  onBack,
}: PlanningScreenProps) {
  const [agent, setAgent] = useState<PlanningAgent>("claude");
  const [proposed, setProposed] = useState(false);
  const [sent, setSent] = useState(false);

  const messages = SCRIPTED_MESSAGES[agent];

  function pickAgent(next: PlanningAgent) {
    if (next === agent) return;
    setAgent(next);
    setProposed(false);
    setSent(false);
  }

  return (
    <div className="planning-screen">
      <div className="planning-screen__breadcrumb">
        {onBack && (
          <button type="button" className="planning-screen__back" onClick={onBack}>
            ← All tickets
          </button>
        )}
        <div className="planning-screen__heading">
          <span className="planning-screen__key">{ticketKey}</span>
          <h1 className="planning-screen__title">{title}</h1>
          <Badge variant="neutral">{statusLabel}</Badge>
        </div>
      </div>

      <div className="planning-screen__body">
        <div className="planning-screen__left">
          <div className="planning-screen__jira-card">
            <div className="planning-screen__label">From Jira</div>
            <p className="planning-screen__summary">{jiraSummary}</p>
            <div className="planning-screen__label">Acceptance criteria</div>
            <ul className="planning-screen__criteria">
              {acceptanceCriteria.map((item) => (
                <li key={item}>{item}</li>
              ))}
            </ul>
            <a className="planning-screen__jira-link" href={jiraUrl}>
              Open in Jira ↗
            </a>
          </div>

          <div className="planning-screen__subtasks">
            <div className="planning-screen__subtasks-title">
              Sub-tasks (local only — not written back to Jira)
            </div>
            {proposed ? (
              <div className="planning-screen__subtasks-list">
                {subTasks.map((task) => (
                  <div key={task} className="planning-screen__subtask">
                    <span className="planning-screen__checkbox" />
                    {task}
                  </div>
                ))}
                <Button type="button" variant="primary" className="planning-screen__approve" onClick={onBack}>
                  Approve &amp; create {subTasks.length} sub-tasks → back to Tickets
                </Button>
              </div>
            ) : (
              <button
                type="button"
                className="planning-screen__propose"
                onClick={() => {
                  setProposed(true);
                }}
              >
                Ask the agent to propose sub-tasks
              </button>
            )}
          </div>
        </div>

        <div className="planning-screen__chat">
          <div className="planning-screen__chat-header">
            <div className="planning-screen__chat-agent">
              <Avatar name={AGENT_NAME[agent]} size="sm" />
              <span>{AGENT_NAME[agent]} — planning this ticket</span>
            </div>
            <div className="planning-screen__agent-picker">
              <button
                type="button"
                className={`planning-screen__agent-pick${agent === "claude" ? " planning-screen__agent-pick--active" : ""}`}
                onClick={() => {
                  pickAgent("claude");
                }}
              >
                Claude
              </button>
              <button
                type="button"
                className={`planning-screen__agent-pick${agent === "codex" ? " planning-screen__agent-pick--active" : ""}`}
                onClick={() => {
                  pickAgent("codex");
                }}
              >
                Codex
              </button>
            </div>
          </div>

          <div className="planning-screen__messages">
            {messages.map((m, i) => (
              <div
                key={i}
                className={`planning-screen__message planning-screen__message--${m.from}`}
              >
                <div className="planning-screen__bubble">{m.text}</div>
              </div>
            ))}
          </div>

          <div className="planning-screen__composer">
            <div className="planning-screen__composer-caption">
              {sent
                ? "Demo exchange sent — this composer is now inert."
                : "Demo — Send advances one scripted exchange, not a live reply to what you type"}
            </div>
            <div className="planning-screen__composer-row">
              <input
                className="planning-screen__composer-input"
                placeholder={sent ? "Scripted exchange already sent" : "Type anything…"}
                disabled={sent}
                aria-label="Message"
              />
              <Button
                type="button"
                variant="primary"
                className="planning-screen__composer-send"
                disabled={sent}
                onClick={() => {
                  setSent(true);
                }}
              >
                {sent ? "Sent" : "Send"}
              </Button>
            </div>
          </div>
        </div>
      </div>
    </div>
  );
}
