import { useState } from "react";
import { Avatar } from "../../components/Avatar/Avatar";
import { Badge, type BadgeVariant } from "../../components/Badge/Badge";
import { Button } from "../../components/Button/Button";
import { Tabs } from "../../components/Tabs/Tabs";
import {
  Table,
  TableBody,
  TableCell,
  TableHead,
  TableHeaderCell,
  TableRow,
} from "../../components/Table/Table";
import "./DocumentGraphScreen.css";

export type ReviewStatus = "in review" | "needs review" | "queued";

const REVIEW_VARIANT: Record<ReviewStatus, BadgeVariant> = {
  "in review": "info",
  "needs review": "warning",
  queued: "neutral",
};

export interface SubTaskTest {
  text: string;
  passed: boolean;
}

export interface SubTaskLog {
  time: string;
  text: string;
}

export interface SubTask {
  name: string;
  worktree: string;
  agentName: string;
  branch: string;
  reviewStatus: ReviewStatus;
  tests: SubTaskTest[];
  logs: SubTaskLog[];
}

export interface ChatMessage {
  kind: "message";
  subtask: string;
  from: "agent" | "user";
  text: string;
}

export interface ChatConsult {
  kind: "consult";
  subtask: string;
  question: string;
  decision: string;
}

export type ChatItem = ChatMessage | ChatConsult;

export interface ActivityEvent {
  text: string;
  time: string;
}

export interface DocumentGraphScreenProps {
  ticketKey: string;
  title: string;
  statusLabel: string;
  mainAgentName: string;
  jiraUrl: string;
  tasks: SubTask[];
  ticketTests: SubTaskTest[];
  requirements: string[];
  decisions: string[];
  documentTests: SubTaskTest[];
  taskLinks: string[];
  activity: ActivityEvent[];
  onBack?: () => void;
  onOpenSubTask?: (task: SubTask) => void;
}

export function DocumentGraphScreen({
  ticketKey,
  title,
  statusLabel,
  mainAgentName,
  jiraUrl,
  tasks,
  ticketTests,
  requirements,
  decisions,
  documentTests,
  taskLinks,
  activity,
  onBack,
  onOpenSubTask,
}: DocumentGraphScreenProps) {
  const [done, setDone] = useState<Record<string, boolean>>({});
  const [chatFilter, setChatFilter] = useState("all");
  const [extraSent, setExtraSent] = useState(false);
  const [activeAgentNode, setActiveAgentNode] = useState<string | null>(null);

  const doneCount = tasks.filter((t) => done[t.name]).length;
  const runningTasks = tasks.filter((t) => !done[t.name] && t.reviewStatus !== "queued");
  const activeNode = runningTasks.find((t) => t.name === activeAgentNode);

  const chatItems: ChatItem[] = [
    {
      kind: "message",
      subtask: tasks[0]?.name ?? "",
      from: "agent",
      text: "Forking the worktree before the context payload is wired.",
    },
    {
      kind: "message",
      subtask: tasks[0]?.name ?? "",
      from: "user",
      text: "Makes sense. Log the fork path so the sweeper can find orphaned worktrees too.",
    },
    {
      kind: "consult",
      subtask: tasks[1]?.name ?? "",
      question:
        "Does passing context by reference still hold once it crosses the worktree boundary?",
      decision: "Same filesystem in our setup — a path reference is sufficient.",
    },
    {
      kind: "message",
      subtask: tasks[1]?.name ?? "",
      from: "agent",
      text: "Confirmed with Codex — reference-passing holds across the worktree boundary.",
    },
  ];
  const extraExchange: ChatItem[] = [
    {
      kind: "message",
      subtask: tasks[2]?.name ?? "",
      from: "user",
      text: "What happens if the fencing token check itself fails mid-merge?",
    },
    {
      kind: "message",
      subtask: tasks[2]?.name ?? "",
      from: "agent",
      text: "The merge aborts and the ticket branch stays untouched.",
    },
  ];
  const allChat = extraSent ? [...chatItems, ...extraExchange] : chatItems;
  const filteredChat =
    chatFilter === "all" ? allChat : allChat.filter((m) => m.subtask === chatFilter);

  const tabs = [
    {
      id: "plan",
      label: "Plan",
      content: (
        <div className="doc-graph__plan">
          <div className="doc-graph__section-header">
            <div className="doc-graph__section-title">
              Sub-tasks — created locally against this Jira ticket. Not written back to Jira.
            </div>
            <div className="doc-graph__count">
              {doneCount} of {tasks.length} done
            </div>
          </div>
          <Table>
            <TableHead>
              <TableRow>
                <TableHeaderCell>Done</TableHeaderCell>
                <TableHeaderCell>Sub-task</TableHeaderCell>
                <TableHeaderCell>Worktree</TableHeaderCell>
                <TableHeaderCell>Agent</TableHeaderCell>
                <TableHeaderCell>Branch</TableHeaderCell>
                <TableHeaderCell>Cross-review</TableHeaderCell>
              </TableRow>
            </TableHead>
            <TableBody>
              {tasks.map((task) => {
                const isDone = done[task.name] ?? false;
                return (
                  <TableRow key={task.name}>
                    <TableCell>
                      <button
                        type="button"
                        role="checkbox"
                        aria-checked={isDone}
                        aria-label={`Mark "${task.name}" as ${isDone ? "not done" : "done"}`}
                        className={`doc-graph__checkbox${isDone ? " doc-graph__checkbox--done" : ""}`}
                        onClick={() => {
                          setDone((prev) => ({ ...prev, [task.name]: !isDone }));
                        }}
                      >
                        {isDone ? "✓" : ""}
                      </button>
                    </TableCell>
                    <TableCell className={isDone ? "doc-graph__task-done" : ""}>
                      {onOpenSubTask ? (
                        <button
                          type="button"
                          className="doc-graph__task-link"
                          onClick={() => {
                            onOpenSubTask(task);
                          }}
                        >
                          {task.name}
                        </button>
                      ) : (
                        task.name
                      )}
                    </TableCell>
                    <TableCell className="doc-graph__mono">{task.worktree}</TableCell>
                    <TableCell>
                      <Avatar name={task.agentName} size="sm" />
                    </TableCell>
                    <TableCell className="doc-graph__mono">{task.branch}</TableCell>
                    <TableCell>
                      <Badge variant={REVIEW_VARIANT[task.reviewStatus]}>{task.reviewStatus}</Badge>
                    </TableCell>
                  </TableRow>
                );
              })}
            </TableBody>
          </Table>

          <div className="doc-graph__divider" />

          <div className="doc-graph__ticket-tests">
            <div>
              <div className="doc-graph__section-title">Ticket-level tests</div>
              <div className="doc-graph__section-subtitle">
                Run against the ticket branch as a whole, after every sub-task merges in
              </div>
            </div>
            {ticketTests.map((t) => (
              <div key={t.text} className="doc-graph__test-row">
                <span
                  className={
                    t.passed ? "doc-graph__test-mark--pass" : "doc-graph__test-mark--pending"
                  }
                >
                  {t.passed ? "✓" : "○"}
                </span>
                {t.text}
              </div>
            ))}
          </div>
        </div>
      ),
    },
    {
      id: "agents",
      label: "Agents",
      content: (
        <div className="doc-graph__agents">
          <div className="doc-graph__section-title">
            Agents currently working this ticket — click a node to see its logs
          </div>
          {runningTasks.length === 0 ? (
            <div className="doc-graph__empty">
              No agents running right now — every sub-task is done or not yet started.
            </div>
          ) : (
            <div className="doc-graph__agent-nodes">
              {runningTasks.map((task) => (
                <button
                  key={task.name}
                  type="button"
                  aria-expanded={task.name === activeAgentNode}
                  aria-label={`${task.name} — show logs`}
                  className={`doc-graph__agent-node${task.name === activeAgentNode ? " doc-graph__agent-node--active" : ""}`}
                  onClick={() => {
                    setActiveAgentNode((prev) => (prev === task.name ? null : task.name));
                  }}
                >
                  <Avatar name={task.agentName} size="sm" />
                  <span className="doc-graph__agent-node-name">{task.name}</span>
                  <span className="doc-graph__agent-node-status">{task.reviewStatus}</span>
                </button>
              ))}
            </div>
          )}
          {activeNode && (
            <div className="doc-graph__logs">
              <div className="doc-graph__logs-title">{activeNode.name} — live logs</div>
              {activeNode.logs.map((log, i) => (
                <div key={i} className="doc-graph__log-line">
                  <span className="doc-graph__log-time">{log.time}</span> {log.text}
                </div>
              ))}
            </div>
          )}
        </div>
      ),
    },
    {
      id: "chat",
      label: "Chat",
      content: (
        <div className="doc-graph__chat">
          <div className="doc-graph__chat-hint">
            You talk to the main agent only. When it needs another agent's input it consults it
            directly — shown below as a scoped call, not a chat message.
          </div>
          <div className="doc-graph__chat-filters">
            <button
              type="button"
              className={`doc-graph__chat-filter${chatFilter === "all" ? " doc-graph__chat-filter--active" : ""}`}
              onClick={() => {
                setChatFilter("all");
              }}
            >
              All
            </button>
            {tasks.map((task) => (
              <button
                key={task.name}
                type="button"
                className={`doc-graph__chat-filter${chatFilter === task.name ? " doc-graph__chat-filter--active" : ""}`}
                onClick={() => {
                  setChatFilter(task.name);
                }}
              >
                {task.name.split(" ").slice(0, 3).join(" ")}…
              </button>
            ))}
          </div>
          <div className="doc-graph__chat-panel">
            <div className="doc-graph__chat-messages">
              {filteredChat.length === 0 ? (
                <div className="doc-graph__empty">No messages for this sub-task filter yet.</div>
              ) : (
                filteredChat.map((item, i) =>
                  item.kind === "consult" ? (
                    <div key={i} className="doc-graph__consult">
                      <div className="doc-graph__consult-header">⇄ Consulted — {item.subtask}</div>
                      <div>
                        <span className="doc-graph__muted">Asked:</span> {item.question}
                      </div>
                      <div>
                        <span className="doc-graph__muted">Decision:</span> {item.decision}
                      </div>
                      <div className="doc-graph__consult-footer">
                        scoped call · not a running session
                      </div>
                    </div>
                  ) : (
                    <div key={i} className={`doc-graph__message doc-graph__message--${item.from}`}>
                      <div className="doc-graph__message-who">
                        {item.from === "agent" ? mainAgentName : "you"} · {item.subtask}
                      </div>
                      <div className="doc-graph__bubble">{item.text}</div>
                    </div>
                  ),
                )
              )}
            </div>
            <div className="doc-graph__composer">
              <div className="doc-graph__composer-caption">
                {extraSent
                  ? "Demo exchange sent — this composer is now inert."
                  : "Demo — Send advances one scripted exchange, not a live reply to what you type"}
              </div>
              <div className="doc-graph__composer-row">
                <input
                  className="doc-graph__composer-input"
                  placeholder={extraSent ? "Scripted exchange already sent" : "Type anything…"}
                  disabled={extraSent}
                  aria-label="Message"
                />
                <Button
                  type="button"
                  variant="primary"
                  className="doc-graph__composer-send"
                  disabled={extraSent}
                  onClick={() => {
                    setExtraSent(true);
                    setChatFilter("all");
                  }}
                >
                  {extraSent ? "Sent" : "Send"}
                </Button>
              </div>
            </div>
          </div>
        </div>
      ),
    },
    {
      id: "documents",
      label: "Documents",
      content: (
        <div className="doc-graph__documents">
          <div className="doc-graph__section-title">
            Linked documents — requirements → decisions → tests → sub-tasks
          </div>
          <div className="doc-graph__document-grid">
            <div className="doc-graph__document-column">
              <div className="doc-graph__document-column-title">Requirements</div>
              {requirements.map((r) => (
                <div key={r} className="doc-graph__document-card">
                  {r}
                </div>
              ))}
            </div>
            <div className="doc-graph__document-column">
              <div className="doc-graph__document-column-title">Decisions</div>
              {decisions.map((d) => (
                <div key={d} className="doc-graph__document-card">
                  {d}
                </div>
              ))}
            </div>
            <div className="doc-graph__document-column">
              <div className="doc-graph__document-column-title">Tests</div>
              {documentTests.map((t) => (
                <div
                  key={t.text}
                  className="doc-graph__document-card doc-graph__document-card--test"
                >
                  <span
                    className={
                      t.passed ? "doc-graph__test-mark--pass" : "doc-graph__test-mark--pending"
                    }
                  >
                    {t.passed ? "✓" : "○"}
                  </span>
                  {t.text}
                </div>
              ))}
            </div>
            <div className="doc-graph__document-column">
              <div className="doc-graph__document-column-title">Sub-tasks</div>
              {taskLinks.map((tl) => (
                <div key={tl} className="doc-graph__document-card">
                  {tl}
                </div>
              ))}
            </div>
          </div>
        </div>
      ),
    },
    {
      id: "activity",
      label: "Activity",
      content: (
        <div className="doc-graph__activity">
          {activity.map((ev, i) => (
            <div key={i} className="doc-graph__activity-row">
              <span className="doc-graph__activity-dot" />
              <div>
                <div className="doc-graph__activity-text">{ev.text}</div>
                <div className="doc-graph__activity-time">{ev.time}</div>
              </div>
            </div>
          ))}
        </div>
      ),
    },
  ];

  return (
    <div className="doc-graph">
      <div className="doc-graph__breadcrumb">
        {onBack && (
          <button type="button" className="doc-graph__back" onClick={onBack}>
            ← All tickets
          </button>
        )}
        <div className="doc-graph__heading">
          <div className="doc-graph__heading-left">
            <span className="doc-graph__key">{ticketKey} · Jira ticket</span>
            <h1 className="doc-graph__title">{title}</h1>
            <Badge variant="neutral">{statusLabel}</Badge>
            <div className="doc-graph__main-agent">
              <Avatar name={mainAgentName} size="sm" />
              <span>main agent — {mainAgentName}</span>
            </div>
          </div>
          <a className="doc-graph__jira-link" href={jiraUrl}>
            Open in Jira ↗
          </a>
        </div>
      </div>

      <Tabs tabs={tabs} />
    </div>
  );
}
