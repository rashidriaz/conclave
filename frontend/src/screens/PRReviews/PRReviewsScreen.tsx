import { useState } from "react";
import { Avatar } from "../../components/Avatar/Avatar";
import { Badge, type BadgeVariant } from "../../components/Badge/Badge";
import "./PRReviewsScreen.css";

export type PrState = "reviewing" | "changes requested" | "approved" | "conflict";

const STATE_VARIANT: Record<PrState, BadgeVariant> = {
  reviewing: "info",
  "changes requested": "warning",
  approved: "success",
  conflict: "danger",
};

const REVIEWER_LABEL: Record<PrState, string> = {
  reviewing: "reviewing",
  "changes requested": "requested changes",
  approved: "approved",
  conflict: "flagged a conflict",
};

export interface PullRequest {
  repo: string;
  number: number;
  title: string;
  author: string;
  opened: string;
  state: PrState;
  reviewerName: string;
  claimed: string;
  hasDetail: boolean;
  githubUrl: string;
  ticket: string;
}

export interface PRReviewsScreenProps {
  prs: PullRequest[];
  onOpenDetail?: (pr: PullRequest) => void;
}

const FILTERS: { key: "all" | PrState; label: string }[] = [
  { key: "all", label: "All" },
  { key: "reviewing", label: "Reviewing" },
  { key: "changes requested", label: "Changes requested" },
  { key: "conflict", label: "Conflicts" },
];

export function PRReviewsScreen({ prs, onOpenDetail }: PRReviewsScreenProps) {
  const [filter, setFilter] = useState<"all" | PrState>("all");

  const countByState = (state: PrState) => prs.filter((pr) => pr.state === state).length;
  const displayPrs = filter === "all" ? prs : prs.filter((pr) => pr.state === filter);

  return (
    <div className="pr-reviews">
      <div>
        <h1 className="pr-reviews__title">PR Reviews</h1>
        <div className="pr-reviews__subtitle">
          Incoming pull requests under the cross-agent review council — Claude reviews Codex's work,
          Codex reviews Claude's
        </div>
      </div>

      <div className="pr-reviews__filters">
        {FILTERS.map((f) => (
          <button
            key={f.key}
            type="button"
            aria-pressed={filter === f.key}
            className={`pr-reviews__filter${filter === f.key ? " pr-reviews__filter--active" : ""}`}
            onClick={() => {
              setFilter(f.key);
            }}
          >
            {f.label}{" "}
            <span className="pr-reviews__filter-count">
              {f.key === "all" ? prs.length : countByState(f.key)}
            </span>
          </button>
        ))}
      </div>

      <div className="pr-reviews__list">
        {displayPrs.length === 0 ? (
          <div className="pr-reviews__empty">No PRs match this filter.</div>
        ) : (
          displayPrs.map((pr) => (
            <div key={`${pr.repo}-${String(pr.number)}`} className="pr-reviews__card">
              <div className="pr-reviews__card-left">
                <div className="pr-reviews__card-top">
                  <span className="pr-reviews__mono">
                    {pr.repo} #{pr.number}
                  </span>
                  <Badge variant={STATE_VARIANT[pr.state]}>{pr.state}</Badge>
                </div>
                {pr.hasDetail ? (
                  <button
                    type="button"
                    className="pr-reviews__title-link"
                    onClick={() => {
                      onOpenDetail?.(pr);
                    }}
                  >
                    {pr.title}
                  </button>
                ) : (
                  <span className="pr-reviews__title-text">{pr.title}</span>
                )}
                <div className="pr-reviews__meta">
                  opened by {pr.author} · {pr.opened}
                </div>
              </div>
              <div className="pr-reviews__card-right">
                <div className="pr-reviews__reviewer">
                  <div className="pr-reviews__reviewer-top">
                    <Avatar name={pr.reviewerName} size="sm" />
                    <span className="pr-reviews__reviewer-label">
                      {pr.reviewerName} {REVIEWER_LABEL[pr.state]}
                    </span>
                  </div>
                  <div className="pr-reviews__claimed">claimed {pr.claimed}</div>
                </div>
                <a className="pr-reviews__open-link" href={pr.githubUrl}>
                  Open ↗
                </a>
              </div>
            </div>
          ))
        )}
      </div>
    </div>
  );
}
