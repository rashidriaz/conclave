import { useState } from "react";
import { Avatar } from "../../components/Avatar/Avatar";
import { Badge, type BadgeVariant } from "../../components/Badge/Badge";
import { Modal } from "../../components/Modal/Modal";
import { Select } from "../../components/Select/Select";
import {
  Table,
  TableBody,
  TableCell,
  TableHead,
  TableHeaderCell,
  TableRow,
} from "../../components/Table/Table";
import "./OrchestrationScreen.css";

export type RunStatus =
  "running" | "needs review" | "queued" | "failed" | "done" | "cancelled" | "manual";

const STATUS_VARIANT: Record<RunStatus, BadgeVariant> = {
  running: "info",
  "needs review": "neutral",
  queued: "neutral",
  failed: "danger",
  done: "success",
  cancelled: "neutral",
  manual: "neutral",
};

type PrimaryAction = "View" | "Review" | "Cancel" | "Retry" | "Spawn again" | "Mark done" | "Done";

export interface AgentRun {
  id: string;
  ticket: string;
  task: string;
  agentName: string;
  status: RunStatus;
  duration: string;
  primaryAction: PrimaryAction;
  hasDetail: boolean;
}

export type GraphReviewStatus = "in review" | "needs review";

export interface GraphTask {
  label: string;
  agentName: string;
  reviewAgentName: string;
  reviewStatus: GraphReviewStatus;
  hasPr: boolean;
  hasLink: boolean;
}

export interface TicketGraph {
  ticket: string;
  branch: string;
  tasks: GraphTask[];
}

export interface PlaybookOption {
  name: string;
  specialist: string;
}

export interface OrchestrationScreenProps {
  runs: AgentRun[];
  ticketGraphs: TicketGraph[];
  tasksByTicket: Record<string, string[]>;
  playbookOptions: PlaybookOption[];
  onOpenRunDetail?: (id: string) => void;
}

const FILTERS: { key: "all" | RunStatus; label: string }[] = [
  { key: "all", label: "All" },
  { key: "running", label: "Running" },
  { key: "needs review", label: "Needs review" },
  { key: "queued", label: "Queued" },
  { key: "failed", label: "Failed" },
];

export function OrchestrationScreen({
  runs: initialRuns,
  ticketGraphs,
  tasksByTicket,
  playbookOptions,
  onOpenRunDetail,
}: OrchestrationScreenProps) {
  const [view, setView] = useState<"table" | "graph">("table");
  const [filter, setFilter] = useState<"all" | RunStatus>("all");
  const [graphTicket, setGraphTicket] = useState(ticketGraphs[0]?.ticket ?? "");
  const [runs, setRuns] = useState<AgentRun[]>(initialRuns);
  const [nextRunId, setNextRunId] = useState(4472);

  const firstTicket = Object.keys(tasksByTicket)[0] ?? "";
  const [spawnOpen, setSpawnOpen] = useState(false);
  const [spawnTicket, setSpawnTicket] = useState(firstTicket);
  const [spawnTask, setSpawnTask] = useState(tasksByTicket[firstTicket][0]);
  const [spawnMode, setSpawnMode] = useState<"pair" | "playbook" | "manual">("pair");
  const [spawnAgent, setSpawnAgent] = useState<"claude" | "codex">("claude");
  const [spawnPlaybook, setSpawnPlaybook] = useState(playbookOptions[0]?.name ?? "");
  const [spawnHitlOn, setSpawnHitlOn] = useState(true);

  function updateRun(id: string, patch: Partial<AgentRun>) {
    setRuns((prev) => prev.map((r) => (r.id === id ? { ...r, ...patch } : r)));
  }

  function handlePrimary(run: AgentRun) {
    switch (run.primaryAction) {
      case "View":
      case "Review":
        onOpenRunDetail?.(run.id);
        return;
      case "Cancel":
        updateRun(run.id, { status: "cancelled", duration: "—", primaryAction: "Spawn again" });
        return;
      case "Retry":
      case "Spawn again":
        updateRun(run.id, { status: "queued", duration: "—", primaryAction: "Cancel" });
        return;
      case "Mark done":
        updateRun(run.id, { status: "done", primaryAction: "Done" });
    }
  }

  const displayRuns = filter === "all" ? runs : runs.filter((r) => r.status === filter);
  const countByStatus = (status: RunStatus) => runs.filter((r) => r.status === status).length;
  const activeGraph = ticketGraphs.find((g) => g.ticket === graphTicket);

  function openSpawn() {
    setSpawnHitlOn(true);
    setSpawnMode("pair");
    setSpawnOpen(true);
  }

  function confirmSpawn() {
    const isManual = spawnMode === "manual";
    const isPlaybook = spawnMode === "playbook";
    const agentName = isManual
      ? "Unassigned"
      : isPlaybook
        ? "Playbook"
        : spawnAgent === "claude"
          ? "Claude"
          : "Codex";
    const task = isPlaybook ? spawnPlaybook : spawnTask;
    const hitlNote = isManual ? "" : spawnHitlOn ? "" : " · HITL off";
    const newRun: AgentRun = {
      id: `run-${String(nextRunId)}`,
      ticket: spawnTicket,
      task: task + hitlNote,
      agentName,
      status: isManual ? "manual" : "queued",
      duration: "—",
      primaryAction: isManual ? "Mark done" : "Cancel",
      hasDetail: false,
    };
    setRuns((prev) => [newRun, ...prev]);
    setNextRunId((n) => n + 1);
    setSpawnOpen(false);
    setFilter("all");
    setView("table");
  }

  return (
    <div className="orchestration">
      <div className="orchestration__header">
        <div>
          <h1 className="orchestration__title">Orchestration</h1>
          <div className="orchestration__subtitle">
            Every AgentRun across every ticket — Claude and Codex both
          </div>
        </div>
        <button type="button" className="orchestration__spawn-button" onClick={openSpawn}>
          + Spawn run
        </button>
      </div>

      <div className="orchestration__toolbar">
        <div className="orchestration__view-toggle">
          <button
            type="button"
            className={`orchestration__view-button${view === "table" ? " orchestration__view-button--active" : ""}`}
            onClick={() => {
              setView("table");
              setFilter("all");
            }}
          >
            Table
          </button>
          <button
            type="button"
            className={`orchestration__view-button${view === "graph" ? " orchestration__view-button--active" : ""}`}
            onClick={() => {
              setView("graph");
            }}
          >
            Graph
          </button>
        </div>
        {view === "table" && (
          <>
            <div className="orchestration__divider" />
            <div className="orchestration__filters">
              {FILTERS.map((f) => (
                <button
                  key={f.key}
                  type="button"
                  aria-pressed={filter === f.key}
                  className={`orchestration__filter${filter === f.key ? " orchestration__filter--active" : ""}`}
                  onClick={() => {
                    setFilter(f.key);
                  }}
                >
                  {f.label}{" "}
                  <span className="orchestration__filter-count">
                    {f.key === "all" ? runs.length : countByStatus(f.key)}
                  </span>
                </button>
              ))}
            </div>
          </>
        )}
        <div className="orchestration__spacer" />
        <div className="orchestration__refresh">Auto-refreshing · 4s</div>
      </div>

      {view === "table" ? (
        <Table>
          <TableHead>
            <TableRow>
              <TableHeaderCell>Run</TableHeaderCell>
              <TableHeaderCell>Ticket</TableHeaderCell>
              <TableHeaderCell>Sub-task</TableHeaderCell>
              <TableHeaderCell>Agent</TableHeaderCell>
              <TableHeaderCell>Status</TableHeaderCell>
              <TableHeaderCell>Duration</TableHeaderCell>
              <TableHeaderCell>Actions</TableHeaderCell>
            </TableRow>
          </TableHead>
          <TableBody>
            {displayRuns.map((run) => (
              <TableRow key={run.id}>
                <TableCell className="orchestration__mono">{run.id}</TableCell>
                <TableCell className="orchestration__mono">{run.ticket}</TableCell>
                <TableCell>{run.task}</TableCell>
                <TableCell>
                  <Avatar name={run.agentName} size="sm" />
                </TableCell>
                <TableCell>
                  <Badge variant={STATUS_VARIANT[run.status]}>{run.status}</Badge>
                </TableCell>
                <TableCell className="orchestration__mono">{run.duration}</TableCell>
                <TableCell>
                  <div className="orchestration__actions">
                    <button
                      type="button"
                      className="orchestration__action-link"
                      onClick={() => {
                        handlePrimary(run);
                      }}
                      disabled={run.primaryAction === "Done"}
                    >
                      {run.primaryAction}
                    </button>
                    {run.hasDetail && (
                      <button
                        type="button"
                        className="orchestration__action-link orchestration__action-link--muted"
                        onClick={() => {
                          onOpenRunDetail?.(run.id);
                        }}
                      >
                        Logs
                      </button>
                    )}
                  </div>
                </TableCell>
              </TableRow>
            ))}
          </TableBody>
        </Table>
      ) : (
        <div className="orchestration__graph">
          <div className="orchestration__graph-tickets">
            {ticketGraphs.map((g) => (
              <button
                key={g.ticket}
                type="button"
                className={`orchestration__graph-ticket${g.ticket === graphTicket ? " orchestration__graph-ticket--active" : ""}`}
                onClick={() => {
                  setGraphTicket(g.ticket);
                }}
              >
                {g.ticket}
              </button>
            ))}
          </div>
          {activeGraph ? (
            <div className="orchestration__graph-chain">
              <div className="orchestration__graph-node orchestration__graph-node--branch">
                <div className="orchestration__graph-node-label">branch</div>
                <div className="orchestration__graph-node-value">{activeGraph.branch}</div>
              </div>
              <span className="orchestration__graph-arrow">→</span>
              <div className="orchestration__graph-tasks">
                {activeGraph.tasks.map((t) => (
                  <div key={t.label} className="orchestration__graph-row">
                    <div
                      className="orchestration__graph-task"
                      style={{ opacity: t.hasLink ? 1 : 0.7 }}
                    >
                      <Avatar name={t.agentName} size="sm" />
                      <div>
                        <div className="orchestration__graph-task-label">{t.label}</div>
                        <div className="orchestration__graph-task-role">implementer</div>
                      </div>
                    </div>
                    <span className="orchestration__graph-arrow">→</span>
                    <div className="orchestration__graph-task orchestration__graph-task--review">
                      <Avatar name={t.reviewAgentName} size="sm" />
                      <div>
                        <Badge variant={t.reviewStatus === "in review" ? "info" : "neutral"}>
                          {t.reviewStatus}
                        </Badge>
                        <div className="orchestration__graph-task-role">cross-reviewer</div>
                      </div>
                    </div>
                    {t.hasPr && (
                      <>
                        <span className="orchestration__graph-arrow">→</span>
                        <div className="orchestration__graph-node orchestration__graph-node--pr">
                          <div className="orchestration__graph-node-label">PR #142</div>
                          <Badge variant="info">reviewing</Badge>
                        </div>
                      </>
                    )}
                  </div>
                ))}
              </div>
              <span className="orchestration__graph-arrow">→</span>
              <div className="orchestration__graph-node">
                <div className="orchestration__graph-node-label">ticket e2e</div>
                <Badge variant="neutral">queued</Badge>
              </div>
              <span className="orchestration__graph-arrow">→</span>
              <div className="orchestration__graph-node orchestration__graph-node--dashed">
                <div className="orchestration__graph-node-label">ticket → develop PR</div>
                <div className="orchestration__graph-node-value">not opened yet</div>
              </div>
            </div>
          ) : (
            <div className="orchestration__graph-empty">
              This ticket's run hasn't forked into sub-tasks yet — check Table view for its current
              status.
            </div>
          )}
        </div>
      )}

      <Modal
        open={spawnOpen}
        onClose={() => {
          setSpawnOpen(false);
        }}
        title={spawnMode === "manual" ? "Track a manual task" : "Spawn an agent run"}
        footer={
          <>
            <button
              type="button"
              className="orchestration__dialog-cancel"
              onClick={() => {
                setSpawnOpen(false);
              }}
            >
              Cancel
            </button>
            <button type="button" className="orchestration__dialog-confirm" onClick={confirmSpawn}>
              {spawnMode === "manual" ? "Track task" : "Spawn run"}
            </button>
          </>
        }
      >
        <div className="orchestration__dialog-body">
          <Select
            label="Ticket"
            value={spawnTicket}
            onChange={(e) => {
              const ticket = e.target.value;
              setSpawnTicket(ticket);
              setSpawnTask(tasksByTicket[ticket][0]);
            }}
            options={Object.keys(tasksByTicket).map((t) => ({ value: t, label: t }))}
          />
          {spawnMode !== "playbook" && (
            <Select
              label="Task"
              value={spawnTask}
              onChange={(e) => {
                setSpawnTask(e.target.value);
              }}
              options={(tasksByTicket[spawnTicket] ?? []).map((t) => ({ value: t, label: t }))}
            />
          )}

          <div className="orchestration__field">
            <div className="orchestration__field-label">Mode</div>
            <div className="orchestration__mode-row">
              {(["pair", "playbook", "manual"] as const).map((mode) => (
                <button
                  key={mode}
                  type="button"
                  aria-pressed={spawnMode === mode}
                  className={`orchestration__mode-button${spawnMode === mode ? " orchestration__mode-button--active" : ""}`}
                  onClick={() => {
                    setSpawnMode(mode);
                  }}
                >
                  {mode === "pair" ? "Agent pair" : mode === "playbook" ? "Playbook" : "Manual"}
                </button>
              ))}
            </div>
          </div>

          {spawnMode === "pair" && (
            <div className="orchestration__field">
              <div className="orchestration__field-label">
                Agent — becomes this task's implementer
              </div>
              <div className="orchestration__mode-row">
                <button
                  type="button"
                  aria-pressed={spawnAgent === "claude"}
                  className={`orchestration__mode-button${spawnAgent === "claude" ? " orchestration__mode-button--active" : ""}`}
                  onClick={() => {
                    setSpawnAgent("claude");
                  }}
                >
                  Claude Code
                </button>
                <button
                  type="button"
                  aria-pressed={spawnAgent === "codex"}
                  className={`orchestration__mode-button${spawnAgent === "codex" ? " orchestration__mode-button--active" : ""}`}
                  onClick={() => {
                    setSpawnAgent("codex");
                  }}
                >
                  Codex CLI
                </button>
              </div>
              <div className="orchestration__field-hint">
                The other CLI is consulted automatically as cross-reviewer on its PR — never picked
                here.
              </div>
            </div>
          )}

          {spawnMode === "playbook" && (
            <Select
              label="Playbook"
              value={spawnPlaybook}
              onChange={(e) => {
                setSpawnPlaybook(e.target.value);
              }}
              options={playbookOptions.map((p) => ({
                value: p.name,
                label: `${p.name} — ${p.specialist}`,
              }))}
            />
          )}

          {spawnMode === "manual" && (
            <div className="orchestration__manual-hint">
              No agent is spawned — this just tracks the task against the ticket so it shows up
              alongside agent runs. You do the work by hand.
            </div>
          )}

          {spawnMode !== "manual" && (
            <div className="orchestration__field">
              <div className="orchestration__hitl-row">
                <div>
                  <div className="orchestration__field-label">Human-in-the-loop</div>
                  <div className="orchestration__field-hint">
                    {spawnHitlOn
                      ? "pauses for your discretionary approval before each step"
                      : "won't pause for discretionary approval — logs every decision to the run's Decision Log"}
                  </div>
                </div>
                <button
                  type="button"
                  role="switch"
                  aria-checked={spawnHitlOn}
                  aria-label="Human-in-the-loop for this run"
                  className={`orchestration__hitl-toggle${spawnHitlOn ? " orchestration__hitl-toggle--on" : ""}`}
                  onClick={() => {
                    setSpawnHitlOn((v) => !v);
                  }}
                >
                  <span className="orchestration__hitl-knob" />
                </button>
              </div>
            </div>
          )}
        </div>
      </Modal>
    </div>
  );
}
