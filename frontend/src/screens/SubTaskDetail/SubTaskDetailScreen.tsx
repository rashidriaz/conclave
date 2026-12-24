import { useState } from "react";
import { Input } from "../../components/Input/Input";
import { Textarea } from "../../components/Textarea/Textarea";
import "./SubTaskDetailScreen.css";

export type SubTaskStatus = "todo" | "in-progress" | "in-review" | "done";

const STATUS_LABEL: Record<SubTaskStatus, string> = {
  todo: "To do",
  "in-progress": "In progress",
  "in-review": "In review",
  done: "Done",
};

const STATUSES: SubTaskStatus[] = ["todo", "in-progress", "in-review", "done"];

export interface MetaItem {
  label: string;
  value: string;
}

export interface ActivityEvent {
  text: string;
  time: string;
}

export interface SubTaskDetailScreenProps {
  subTaskKey: string;
  ticketKey: string;
  initialTitle: string;
  initialDescription: string;
  satisfies: string;
  initialStatus: SubTaskStatus;
  meta: MetaItem[];
  activity: ActivityEvent[];
  onBack?: () => void;
  onViewRun?: () => void;
}

export function SubTaskDetailScreen({
  subTaskKey,
  ticketKey,
  initialTitle,
  initialDescription,
  satisfies,
  initialStatus,
  meta,
  activity,
  onBack,
  onViewRun,
}: SubTaskDetailScreenProps) {
  const [title, setTitle] = useState(initialTitle);
  const [description, setDescription] = useState(initialDescription);
  const [status, setStatus] = useState<SubTaskStatus>(initialStatus);
  const [mainAgent, setMainAgent] = useState<"claude" | "codex">("claude");
  const [commentSent, setCommentSent] = useState(false);

  return (
    <div className="subtask-detail">
      <div className="subtask-detail__breadcrumb">
        {onBack && (
          <button type="button" className="subtask-detail__back" onClick={onBack}>
            ← {ticketKey} sub-tasks
          </button>
        )}
        <div className="subtask-detail__heading">
          <span className="subtask-detail__key">{subTaskKey}</span>
          <Input
            aria-label="Sub-task title"
            className="subtask-detail__title-input"
            value={title}
            onChange={(e) => {
              setTitle(e.target.value);
            }}
          />
        </div>
        <div className="subtask-detail__subheading">
          Local sub-task, not written back to Jira · created from Planning after plan approval
        </div>
      </div>

      <div className="subtask-detail__body">
        <div className="subtask-detail__main">
          <div className="subtask-detail__field">
            <div className="subtask-detail__label">Description</div>
            <Textarea
              aria-label="Sub-task description"
              rows={5}
              value={description}
              onChange={(e) => {
                setDescription(e.target.value);
              }}
            />
            <div className="subtask-detail__field-hint">Satisfies {satisfies}</div>
          </div>

          <div className="subtask-detail__divider" />

          <div className="subtask-detail__activity">
            <div className="subtask-detail__section-title">Activity</div>
            {activity.map((ev, i) => (
              <div key={i} className="subtask-detail__activity-row">
                <span className="subtask-detail__activity-dot" />
                <div>
                  <div className="subtask-detail__activity-text">{ev.text}</div>
                  <div className="subtask-detail__activity-time">{ev.time}</div>
                </div>
              </div>
            ))}

            <div className="subtask-detail__divider" />

            <div className="subtask-detail__composer">
              <div className="subtask-detail__composer-caption">
                {commentSent
                  ? "Demo comment sent — this composer is now inert."
                  : "Demo — not a live comment thread"}
              </div>
              <div className="subtask-detail__composer-row">
                <input
                  className="subtask-detail__composer-input"
                  placeholder={commentSent ? "Scripted comment already sent" : "Leave a comment…"}
                  disabled={commentSent}
                  aria-label="Comment"
                />
                <button
                  type="button"
                  className="subtask-detail__composer-send"
                  disabled={commentSent}
                  onClick={() => {
                    setCommentSent(true);
                  }}
                >
                  {commentSent ? "Sent" : "Comment"}
                </button>
              </div>
            </div>
          </div>
        </div>

        <div className="subtask-detail__sidebar">
          <div className="subtask-detail__field">
            <div className="subtask-detail__label">Status</div>
            <div className="subtask-detail__status-list">
              {STATUSES.map((s) => (
                <button
                  key={s}
                  type="button"
                  aria-pressed={status === s}
                  className={`subtask-detail__status-button${status === s ? " subtask-detail__status-button--active" : ""}`}
                  onClick={() => {
                    setStatus(s);
                  }}
                >
                  {STATUS_LABEL[s]}
                </button>
              ))}
            </div>
          </div>

          <div className="subtask-detail__field">
            <div className="subtask-detail__label">Assignee (main agent)</div>
            <div className="subtask-detail__agent-picker">
              <button
                type="button"
                aria-pressed={mainAgent === "claude"}
                className={`subtask-detail__agent-pick${mainAgent === "claude" ? " subtask-detail__agent-pick--active" : ""}`}
                onClick={() => {
                  setMainAgent("claude");
                }}
              >
                Claude
              </button>
              <button
                type="button"
                aria-pressed={mainAgent === "codex"}
                className={`subtask-detail__agent-pick${mainAgent === "codex" ? " subtask-detail__agent-pick--active" : ""}`}
                onClick={() => {
                  setMainAgent("codex");
                }}
              >
                Codex
              </button>
            </div>
          </div>

          <div className="subtask-detail__field">
            <div className="subtask-detail__label">Details</div>
            {meta.map((m) => (
              <div key={m.label} className="subtask-detail__meta-item">
                <div className="subtask-detail__meta-label">{m.label}</div>
                <div className="subtask-detail__meta-value">{m.value}</div>
              </div>
            ))}
          </div>

          <button type="button" className="subtask-detail__run-link" onClick={onViewRun}>
            View linked run →
          </button>
        </div>
      </div>
    </div>
  );
}
