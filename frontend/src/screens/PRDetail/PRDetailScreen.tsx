import { useState } from "react";
import { Avatar } from "../../components/Avatar/Avatar";
import { Badge, type BadgeVariant } from "../../components/Badge/Badge";
import { Tabs } from "../../components/Tabs/Tabs";
import "./PRDetailScreen.css";

export type PrVerdict = "pending" | "approved" | "changes";

const HEADER: Record<PrVerdict, { label: string; variant: BadgeVariant }> = {
  pending: { label: "reviewing", variant: "info" },
  approved: { label: "approved", variant: "success" },
  changes: { label: "changes requested", variant: "warning" },
};

export interface DiffLine {
  text: string;
  isAdd: boolean;
}

export interface DiffFile {
  path: string;
  add: number;
  del: number;
  lines: DiffLine[];
}

export interface ReviewComment {
  who: string;
  file: string;
  text: string;
}

export interface CheckItem {
  text: string;
  passed: boolean;
  time: string;
}

export interface PRDetailScreenProps {
  repo: string;
  number: number;
  title: string;
  author: string;
  opened: string;
  ticket: string;
  branchFlow: string;
  githubUrl: string;
  files: DiffFile[];
  comments: ReviewComment[];
  changesRequestedComment: ReviewComment;
  checks: CheckItem[];
  onBack?: () => void;
  onApprove?: () => void;
  onRequestChanges?: () => void;
}

export function PRDetailScreen({
  repo,
  number,
  title,
  author,
  opened,
  ticket,
  branchFlow,
  githubUrl,
  files,
  comments,
  changesRequestedComment,
  checks,
  onBack,
  onApprove,
  onRequestChanges,
}: PRDetailScreenProps) {
  const [verdict, setVerdict] = useState<PrVerdict>("pending");
  const [expandedFile, setExpandedFile] = useState<string | null>(null);

  const header = HEADER[verdict];
  const displayedComments = verdict === "changes" ? [...comments, changesRequestedComment] : comments;

  const verdictText =
    verdict === "pending"
      ? "Codex is reviewing this PR — opposite-provider rule: Claude opened it, Codex reviews it. No verdict yet."
      : verdict === "approved"
        ? "Codex approved — ready to merge."
        : "Codex requested changes — see the review thread for details.";

  const tabs = [
    {
      id: "diff",
      label: "Diff",
      content: (
        <div className="pr-detail__diff">
          <div className="pr-detail__diff-summary">
            {files.length} files changed ·{" "}
            <span className="pr-detail__add-count">
              +{files.reduce((sum, f) => sum + f.add, 0)}
            </span>{" "}
            <span className="pr-detail__del-count">
              −{files.reduce((sum, f) => sum + f.del, 0)}
            </span>
          </div>
          {files.map((file) => {
            const isExpanded = expandedFile === file.path;
            return (
              <div key={file.path} className="pr-detail__file">
                <button
                  type="button"
                  className="pr-detail__file-header"
                  onClick={() => {
                    setExpandedFile((prev) => (prev === file.path ? null : file.path));
                  }}
                >
                  <span className="pr-detail__file-path">{file.path}</span>
                  <div className="pr-detail__file-stats">
                    <span className="pr-detail__add-count">+{file.add}</span>
                    <span className="pr-detail__del-count">−{file.del}</span>
                    <span className="pr-detail__chevron">{isExpanded ? "▴" : "▾"}</span>
                  </div>
                </button>
                {isExpanded && (
                  <div className="pr-detail__file-lines">
                    {file.lines.map((line, i) => (
                      <div
                        key={i}
                        className={line.isAdd ? "pr-detail__add-count" : "pr-detail__del-count"}
                      >
                        {line.text}
                      </div>
                    ))}
                  </div>
                )}
              </div>
            );
          })}
        </div>
      ),
    },
    {
      id: "thread",
      label: "Review thread",
      content: (
        <div className="pr-detail__thread">
          {displayedComments.map((c, i) => (
            <div key={i} className="pr-detail__comment">
              <Avatar name={c.who} size="sm" />
              <div>
                <div className="pr-detail__comment-meta">
                  {c.who} · {c.file}
                </div>
                <div className="pr-detail__comment-bubble">{c.text}</div>
              </div>
            </div>
          ))}
        </div>
      ),
    },
    {
      id: "checks",
      label: "Checks",
      content: (
        <div className="pr-detail__checks">
          {checks.map((check) => (
            <div key={check.text} className="pr-detail__check">
              <span className={check.passed ? "pr-detail__add-count" : "pr-detail__del-count"}>
                {check.passed ? "✓" : "✕"}
              </span>
              <div className="pr-detail__check-text">{check.text}</div>
              <div className="pr-detail__check-time">{check.time}</div>
            </div>
          ))}
        </div>
      ),
    },
  ];

  return (
    <div className="pr-detail">
      <div className="pr-detail__breadcrumb">
        {onBack && (
          <button type="button" className="pr-detail__back" onClick={onBack}>
            ← PR Reviews
          </button>
        )}
        <div className="pr-detail__heading">
          <div className="pr-detail__heading-left">
            <span className="pr-detail__key">
              {repo} #{number}
            </span>
            <h1 className="pr-detail__title">{title}</h1>
            <Badge variant={header.variant}>{header.label}</Badge>
          </div>
          <a className="pr-detail__github-link" href={githubUrl}>
            Open in GitHub ↗
          </a>
        </div>
        <div className="pr-detail__subheading">
          opened by {author} · {opened} · {ticket} ·{" "}
          <span className="pr-detail__mono">{branchFlow}</span>
        </div>
      </div>

      <div className="pr-detail__verdict-banner">
        <Avatar name="Codex" size="sm" />
        <div>{verdictText}</div>
      </div>

      <Tabs tabs={tabs} />

      {verdict === "pending" && (
        <div className="pr-detail__verdict-actions">
          <button
            type="button"
            className="pr-detail__request-changes"
            onClick={() => {
              setVerdict("changes");
              onRequestChanges?.();
            }}
          >
            Request changes
          </button>
          <button
            type="button"
            className="pr-detail__approve"
            onClick={() => {
              setVerdict("approved");
              onApprove?.();
            }}
          >
            Approve
          </button>
        </div>
      )}
    </div>
  );
}
