import { Badge } from "../../components/Badge/Badge";
import { Tabs } from "../../components/Tabs/Tabs";
import "./RunDetailScreen.css";

export interface MetaItem {
  label: string;
  value: string;
}

export interface TimelineEvent {
  text: string;
  time: string;
}

export interface LogLine {
  time: string;
  text: string;
}

export interface ContextItem {
  kind: string;
  text: string;
}

export interface Decision {
  title: string;
  time: string;
  chose: string;
  over: string;
  why: string;
}

export interface RunDetailScreenProps {
  runId: string;
  title: string;
  status: string;
  ticket: string;
  branch: string;
  prNumber?: string;
  hitlWasOn: boolean;
  meta: MetaItem[];
  timeline: TimelineEvent[];
  logs: LogLine[];
  contextItems: ContextItem[];
  decisions: Decision[];
  onBack?: () => void;
  onOpenPr?: () => void;
}

export function RunDetailScreen({
  runId,
  title,
  status,
  ticket,
  branch,
  prNumber,
  hitlWasOn,
  meta,
  timeline,
  logs,
  contextItems,
  decisions,
  onBack,
  onOpenPr,
}: RunDetailScreenProps) {
  const tabs = [
    {
      id: "overview",
      label: "Overview",
      content: (
        <div className="run-detail__panel">
          <div className="run-detail__meta-grid">
            {meta.map((m) => (
              <div key={m.label} className="run-detail__meta-item">
                <div className="run-detail__meta-label">{m.label}</div>
                <div className="run-detail__meta-value">{m.value}</div>
              </div>
            ))}
          </div>
          <div className="run-detail__divider" />
          <div className="run-detail__timeline">
            <div className="run-detail__section-title">Timeline</div>
            {timeline.map((ev, i) => (
              <div key={i} className="run-detail__timeline-row">
                <span className="run-detail__timeline-dot" />
                <div>
                  <div className="run-detail__timeline-text">{ev.text}</div>
                  <div className="run-detail__timeline-time">{ev.time}</div>
                </div>
              </div>
            ))}
          </div>
        </div>
      ),
    },
    {
      id: "logs",
      label: "Logs",
      content: (
        <div className="run-detail__logs">
          {logs.map((log, i) => (
            <div key={i} className="run-detail__log-line">
              <span className="run-detail__log-time">{log.time}</span> {log.text}
            </div>
          ))}
        </div>
      ),
    },
    {
      id: "context",
      label: "Context",
      content: (
        <div className="run-detail__context">
          <div className="run-detail__section-title">Passed to this run</div>
          {contextItems.map((ci) => (
            <div key={ci.text} className="run-detail__context-card">
              <div className="run-detail__context-kind">{ci.kind}</div>
              <div className="run-detail__context-text">{ci.text}</div>
            </div>
          ))}
        </div>
      ),
    },
    {
      id: "decisions",
      label: "Decisions",
      content: (
        <div className="run-detail__decisions">
          <div className="run-detail__decisions-header">
            <div className="run-detail__section-title">
              Decision log — every choice this run made without asking
            </div>
            <Badge variant={hitlWasOn ? "success" : "warning"}>
              {hitlWasOn ? "human-in-the-loop" : "ran autonomously"}
            </Badge>
          </div>
          {decisions.length === 0 ? (
            <div className="run-detail__empty">
              Human-in-the-loop was on for this run — it stopped for your discretionary approval
              before each step instead of logging unattended decisions.
            </div>
          ) : (
            decisions.map((d) => (
              <div key={d.title} className="run-detail__decision-card">
                <div className="run-detail__decision-top">
                  <div className="run-detail__decision-title">{d.title}</div>
                  <span className="run-detail__decision-time">{d.time}</span>
                </div>
                <div>
                  <span className="run-detail__muted">Chose:</span> {d.chose}
                </div>
                <div className="run-detail__decision-secondary">
                  <span className="run-detail__muted-strong">Over:</span> {d.over}
                </div>
                <div className="run-detail__decision-secondary">
                  <span className="run-detail__muted-strong">Why:</span> {d.why}
                </div>
              </div>
            ))
          )}
        </div>
      ),
    },
  ];

  return (
    <div className="run-detail">
      <div className="run-detail__breadcrumb">
        {onBack && (
          <button type="button" className="run-detail__back" onClick={onBack}>
            ← Orchestration
          </button>
        )}
        <div className="run-detail__heading">
          <div className="run-detail__heading-left">
            <span className="run-detail__key">{runId}</span>
            <h1 className="run-detail__title">{title}</h1>
            <Badge variant="success">{status}</Badge>
          </div>
          {prNumber && (
            <button type="button" className="run-detail__pr-link" onClick={onOpenPr}>
              View PR {prNumber}
            </button>
          )}
        </div>
        <div className="run-detail__subheading">
          {ticket} · <span className="run-detail__mono">{branch}</span> · finished just now
        </div>
      </div>

      {!hitlWasOn && (
        <div className="run-detail__hitl-banner">
          <span className="run-detail__hitl-banner-icon">!</span>
          <div>
            This run went without discretionary human-in-the-loop — it didn't pause to ask you
            anything except at any mandatory gate. Check the <strong>Decisions</strong> tab for
            what it decided and why.
          </div>
        </div>
      )}

      <Tabs tabs={tabs} />
    </div>
  );
}
