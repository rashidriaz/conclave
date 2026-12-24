import { useState } from "react";
import { AppShell } from "./layout/AppShell/AppShell";
import { SidebarNav, SidebarNavItem } from "./components/SidebarNav/SidebarNav";
import { TicketBoard, type Ticket, type TicketColumn } from "./screens/TicketBoard/TicketBoard";
import { PlanningScreen } from "./screens/Planning/PlanningScreen";
import { DocumentGraphScreen, type SubTask } from "./screens/DocumentGraph/DocumentGraphScreen";
import { SubTaskDetailScreen } from "./screens/SubTaskDetail/SubTaskDetailScreen";
import { OrchestrationScreen } from "./screens/Orchestration/OrchestrationScreen";
import { RunDetailScreen, type RunDetailScreenProps } from "./screens/RunDetail/RunDetailScreen";
import { PRReviewsScreen, type PullRequest } from "./screens/PRReviews/PRReviewsScreen";
import { PRDetailScreen } from "./screens/PRDetail/PRDetailScreen";
import { RolesScreen } from "./screens/Roles/RolesScreen";
import { SecretsScreen } from "./screens/Secrets/SecretsScreen";
import { SettingsScreen } from "./screens/Settings/SettingsScreen";

const COLUMNS: TicketColumn[] = [
  {
    title: "Draft",
    tickets: [
      {
        key: "CNV-118",
        title: "Document graph screen: cross-link requirements to tasks",
        status: "draft",
        statusVariant: "neutral",
        tasksDone: 0,
        tasksTotal: 3,
      },
      {
        key: "CNV-122",
        title: "Secrets screen: OS keychain paste-to-store",
        status: "draft",
        statusVariant: "neutral",
        tasksDone: 0,
        tasksTotal: 2,
      },
    ],
  },
  {
    title: "In progress",
    tickets: [
      {
        key: "CNV-104",
        title: "CLI spawner: worktree create + billion-context wiring",
        status: "running",
        statusVariant: "info",
        tasksDone: 2,
        tasksTotal: 4,
        agents: ["Claude", "Codex"],
      },
      {
        key: "CNV-108",
        title: "Local RAG retrieval for incoming PR review",
        status: "in progress",
        statusVariant: "neutral",
        tasksDone: 1,
        tasksTotal: 3,
        agents: ["Codex"],
      },
    ],
  },
  {
    title: "Review",
    tickets: [
      {
        key: "CNV-096",
        title: "MCP context server: get/log/update tool contracts",
        status: "needs review",
        statusVariant: "warning",
        tasksDone: 4,
        tasksTotal: 4,
      },
    ],
  },
  {
    title: "Merged",
    tickets: [
      {
        key: "CNV-081",
        title: "Repo scaffold: monorepo layout + docker-compose pgvector",
        status: "merged",
        statusVariant: "success",
        tasksDone: 3,
        tasksTotal: 3,
      },
    ],
  },
];

const DOC_GRAPH_TASKS: SubTask[] = [
  {
    name: "Worktree spawner for per-task forks",
    worktree: "cnv-104-spawner",
    agentName: "Claude",
    branch: "task/cnv-104-spawner",
    reviewStatus: "in review",
    tests: [{ text: "fork creates isolated worktree", passed: true }],
    logs: [
      { time: "21:08:17", text: "reading ticket CNV-104 requirements and ADR-07/ADR-12..." },
      { time: "21:08:20", text: "worktree fork complete, logging path before context wiring" },
    ],
  },
  {
    name: "Billion-context wiring into spawn payload",
    worktree: "cnv-104-context",
    agentName: "Codex",
    branch: "task/cnv-104-context",
    reviewStatus: "needs review",
    tests: [{ text: "reference passed, no copy", passed: true }],
    logs: [
      { time: "21:41:02", text: "consulting Codex on reference-passing across worktree boundary" },
    ],
  },
  {
    name: "Serialized merge back to ticket branch",
    worktree: "cnv-104-merge",
    agentName: "Claude",
    branch: "task/cnv-104-merge",
    reviewStatus: "in review",
    tests: [{ text: "second concurrent merge is rejected", passed: false }],
    logs: [{ time: "22:02:10", text: "opening cross-review on task/cnv-104-merge" }],
  },
  {
    name: "Ticket e2e smoke run",
    worktree: "cnv-104-e2e",
    agentName: "Codex",
    branch: "task/cnv-104-e2e",
    reviewStatus: "queued",
    tests: [{ text: "this sub-task IS the e2e run", passed: false }],
    logs: [{ time: "—", text: "queued — waiting on 3 sibling sub-tasks to merge" }],
  },
];

const PRS: PullRequest[] = [
  {
    repo: "conclave",
    number: 142,
    title: "feat: worktree spawner for per-task forks (CNV-104)",
    author: "claude-agent",
    opened: "12m ago",
    state: "reviewing",
    reviewerName: "Codex",
    claimed: "9m ago",
    hasDetail: true,
    githubUrl: "https://github.com/example/conclave/pull/142",
    ticket: "CNV-104",
  },
  {
    repo: "conclave",
    number: 141,
    title: "feat: local RAG retrieval for incoming PR review (CNV-108)",
    author: "claude-agent",
    opened: "41m ago",
    state: "changes requested",
    reviewerName: "Codex",
    claimed: "28m ago",
    hasDetail: false,
    githubUrl: "https://github.com/example/conclave/pull/141",
    ticket: "CNV-108",
  },
  {
    repo: "conclave-platform",
    number: 58,
    title: "chore: MCP context server tool contracts (CNV-096)",
    author: "claude-agent",
    opened: "3h ago",
    state: "conflict",
    reviewerName: "Codex",
    claimed: "2h ago",
    hasDetail: false,
    githubUrl: "https://github.com/example/conclave-platform/pull/58",
    ticket: "CNV-096",
  },
];

type RunDetailData = Omit<RunDetailScreenProps, "onBack" | "onOpenPr"> & {
  pr?: PullRequest;
};

const RUN_DETAILS: Record<string, RunDetailData> = {
  "run-4471": {
    runId: "run-4471",
    title: "Worktree spawner for per-task forks",
    status: "done",
    ticket: "CNV-104",
    branch: "task/cnv-104-spawner",
    prNumber: "#142",
    hitlWasOn: false,
    meta: [
      { label: "Agent", value: "Claude Code" },
      { label: "Worktree", value: "cnv-104-spawner" },
    ],
    timeline: [{ text: "Status → done · PR #142 opened against cnv-104", time: "just now" }],
    logs: [{ time: "21:08:17", text: "reading ticket CNV-104 requirements..." }],
    contextItems: [
      {
        kind: "Requirement",
        text: "FR9 — spawn must fork a worktree per task from the ticket branch",
      },
    ],
    decisions: [
      {
        title: "Worktree fork point",
        time: "21:08:19",
        chose: "forked from the ticket branch cnv-104, not develop",
        over: "forking from develop directly",
        why: "ADR-07 requires every task worktree to fork from its ticket branch.",
      },
    ],
    pr: PRS[0],
  },
  "run-4470": {
    runId: "run-4470",
    title: "Billion-context wiring into spawn payload",
    status: "needs review",
    ticket: "CNV-104",
    branch: "task/cnv-104-context",
    hitlWasOn: false,
    meta: [
      { label: "Agent", value: "Codex" },
      { label: "Worktree", value: "cnv-104-context" },
    ],
    timeline: [{ text: "Status → needs review · awaiting Claude cross-review", time: "6m ago" }],
    logs: [
      { time: "21:41:02", text: "consulting Codex on reference-passing across worktree boundary" },
    ],
    contextItems: [
      {
        kind: "Requirement",
        text: "FR9 — spawn must fork a worktree per task from the ticket branch",
      },
    ],
    decisions: [
      {
        title: "Context hand-off shape",
        time: "21:41:05",
        chose: "pass the context by reference across the worktree boundary",
        over: "copying the full context payload into each worktree",
        why: "a copy would double memory per concurrent task and drift from the source once updated.",
      },
    ],
  },
};

type View =
  | { screen: "tickets" }
  | { screen: "planning"; ticket: Ticket }
  | { screen: "docgraph" }
  | { screen: "subtaskdetail"; task: SubTask }
  | { screen: "orchestration" }
  | { screen: "rundetail"; runId: string }
  | { screen: "prreviews" }
  | { screen: "prdetail"; pr: PullRequest }
  | { screen: "roles" }
  | { screen: "secrets" }
  | { screen: "settings" };

type TopLevel =
  "tickets" | "docgraph" | "orchestration" | "prreviews" | "roles" | "secrets" | "settings";

const TOP_LEVEL_FOR_SCREEN: Record<View["screen"], TopLevel> = {
  tickets: "tickets",
  planning: "tickets",
  docgraph: "docgraph",
  subtaskdetail: "docgraph",
  orchestration: "orchestration",
  rundetail: "orchestration",
  prreviews: "prreviews",
  prdetail: "prreviews",
  roles: "roles",
  secrets: "secrets",
  settings: "settings",
};

function App() {
  const [view, setView] = useState<View>({ screen: "tickets" });
  const activeTopLevel = TOP_LEVEL_FOR_SCREEN[view.screen];

  let content;
  switch (view.screen) {
    case "tickets":
      content = (
        <TicketBoard
          columns={COLUMNS}
          openCount={12}
          inReviewCount={3}
          onOpenTicket={(ticket) => {
            setView({ screen: "planning", ticket });
          }}
        />
      );
      break;
    case "planning":
      content = (
        <PlanningScreen
          ticketKey={view.ticket.key}
          title={view.ticket.title}
          statusLabel={`${view.ticket.status} — not yet broken into sub-tasks`}
          jiraSummary="As an operator, I want this ticket's intent captured here before any agent starts work."
          acceptanceCriteria={["Plan approved before any sub-task is spawned"]}
          jiraUrl={`https://jira.example.com/${view.ticket.key}`}
          subTasks={["First sub-task", "Second sub-task"]}
          onBack={() => {
            setView({ screen: "tickets" });
          }}
        />
      );
      break;
    case "docgraph":
      content = (
        <DocumentGraphScreen
          ticketKey="CNV-104"
          title="CLI spawner: worktree create + billion-context wiring"
          statusLabel="in progress"
          mainAgentName="Claude Code"
          jiraUrl="https://jira.example.com/CNV-104"
          tasks={DOC_GRAPH_TASKS}
          ticketTests={[{ text: "full round trip against the ticket branch", passed: false }]}
          requirements={["FR9 — spawn must fork a worktree per task from the ticket branch"]}
          decisions={["ADR-07 — worktrees are forked, never shared, across tasks"]}
          documentTests={[{ text: "fork creates isolated worktree", passed: true }]}
          taskLinks={["Worktree spawner for per-task forks → satisfies FR9"]}
          activity={[{ text: "Claude opened PR #142 for task/cnv-104-spawner", time: "1h ago" }]}
          onOpenSubTask={(task) => {
            setView({ screen: "subtaskdetail", task });
          }}
        />
      );
      break;
    case "subtaskdetail":
      content = (
        <SubTaskDetailScreen
          subTaskKey="CNV-104-1"
          ticketKey="CNV-104"
          initialTitle={view.task.name}
          initialDescription={`Tracked against ${view.task.worktree}, branch ${view.task.branch}.`}
          satisfies="FR9 — spawn must fork a worktree per task from the ticket branch"
          initialStatus="in-review"
          meta={[
            { label: "Worktree", value: view.task.worktree },
            { label: "Branch", value: view.task.branch },
          ]}
          activity={[{ text: "Status changed to In review", time: "12m ago" }]}
          onBack={() => {
            setView({ screen: "docgraph" });
          }}
          onViewRun={() => {
            // SubTask carries no run reference yet (DOCGRAPH_TASKS/SubTask has no
            // run id field) - defaulting to the spawner run until that mapping exists.
            setView({ screen: "rundetail", runId: "run-4471" });
          }}
        />
      );
      break;
    case "orchestration":
      content = (
        <OrchestrationScreen
          runs={[
            {
              id: "run-4471",
              ticket: "CNV-104",
              task: "Worktree spawner for per-task forks",
              agentName: "Claude",
              status: "done",
              duration: "04:51",
              primaryAction: "View",
              hasDetail: true,
            },
            {
              id: "run-4470",
              ticket: "CNV-104",
              task: "Billion-context wiring",
              agentName: "Codex",
              status: "needs review",
              duration: "11:03",
              primaryAction: "Review",
              hasDetail: false,
            },
          ]}
          ticketGraphs={[
            {
              ticket: "CNV-104",
              branch: "cnv-104",
              tasks: [
                {
                  label: "Worktree spawner",
                  agentName: "Claude",
                  reviewAgentName: "Codex",
                  reviewStatus: "in review",
                  hasPr: true,
                  hasLink: true,
                },
              ],
            },
          ]}
          tasksByTicket={{ "CNV-104": ["Ticket e2e smoke run"] }}
          playbookOptions={[
            { name: "dependency-bump-changelog", specialist: "dependency-updater" },
          ]}
          onOpenRunDetail={(id) => {
            setView({ screen: "rundetail", runId: id });
          }}
        />
      );
      break;
    case "rundetail": {
      const run = RUN_DETAILS[view.runId] ?? RUN_DETAILS["run-4471"];
      const runPr = run.pr;
      content = (
        <RunDetailScreen
          key={run.runId}
          runId={run.runId}
          title={run.title}
          status={run.status}
          ticket={run.ticket}
          branch={run.branch}
          prNumber={run.prNumber}
          hitlWasOn={run.hitlWasOn}
          meta={run.meta}
          timeline={run.timeline}
          logs={run.logs}
          contextItems={run.contextItems}
          decisions={run.decisions}
          onBack={() => {
            setView({ screen: "orchestration" });
          }}
          onOpenPr={
            runPr
              ? () => {
                  setView({ screen: "prdetail", pr: runPr });
                }
              : undefined
          }
        />
      );
      break;
    }
    case "prreviews":
      content = (
        <PRReviewsScreen
          prs={PRS}
          onOpenDetail={(pr) => {
            setView({ screen: "prdetail", pr });
          }}
        />
      );
      break;
    case "prdetail":
      content = (
        <PRDetailScreen
          key={view.pr.githubUrl}
          repo={view.pr.repo}
          number={view.pr.number}
          title={view.pr.title}
          author={view.pr.author}
          opened={view.pr.opened}
          ticket={view.pr.ticket}
          branchFlow="task/cnv-104-spawner → cnv-104"
          githubUrl={view.pr.githubUrl}
          files={[
            {
              path: "application/orchestration/worktree_spawner.go",
              add: 142,
              del: 4,
              lines: [
                { text: '+ log.Info("fork path", path)', isAdd: true },
                { text: "- worktree, err := fork(taskName)", isAdd: false },
              ],
            },
          ]}
          comments={[
            {
              who: "Codex",
              file: "worktree_spawner.go:48",
              text: "Fork happens before the context payload is wired, matches the plan from chat.",
            },
          ]}
          changesRequestedComment={{
            who: "Codex",
            file: "sweeper.go:12",
            text: "Add a sweeper-side test before this merges.",
          }}
          checks={[
            {
              text: "worktree_spawner_test.go — fork creates isolated worktree",
              passed: true,
              time: "6m ago",
            },
          ]}
          onBack={() => {
            setView({ screen: "prreviews" });
          }}
        />
      );
      break;
    case "roles":
      content = (
        <RolesScreen
          roles={[
            {
              name: "Implementer + Reviewer",
              scope: "primary ticket work",
              permissions: [
                { label: "Spawn an AgentRun", mark: "allowed" },
                { label: "Review own PRs", mark: "denied" },
                { label: "Write-back to Jira", mark: "gated" },
              ],
            },
          ]}
        />
      );
      break;
    case "secrets":
      content = (
        <SecretsScreen
          secrets={[
            { name: "ANTHROPIC_API_KEY", scope: "global", suffix: "a91f", rotated: "14d ago" },
            { name: "CNV-104_DEPLOY_KEY", scope: "per-ticket", suffix: "f04a", rotated: "2d ago" },
          ]}
          ticketOptions={[
            { value: "CNV-104", label: "CNV-104 — CLI spawner" },
            { value: "CNV-108", label: "CNV-108 — Local RAG retrieval" },
          ]}
        />
      );
      break;
    case "settings":
      content = (
        <SettingsScreen
          claudeAccounts={[
            {
              label: "console-key-1 (primary)",
              auth: "Console API key · sk-ant-…a91f",
              status: "idle",
            },
            {
              label: "claude-1",
              auth: "OAuth · CLAUDE_CONFIG_DIR=~/.claude-profiles/claude-1",
              status: "idle — manual session only",
            },
          ]}
          sections={[
            {
              title: "Agents",
              fields: [
                {
                  kind: "input",
                  label: "Claude Code CLI path",
                  hint: "binary used to spawn Claude agent runs",
                  defaultValue: "/usr/local/bin/claude",
                },
                {
                  kind: "fixed",
                  label: "Opposite-provider review",
                  hint: "Claude reviews Codex, Codex reviews Claude",
                },
              ],
            },
          ]}
        />
      );
      break;
  }

  return (
    <AppShell
      brand="Conclave"
      nav={
        <SidebarNav aria-label="Primary">
          <SidebarNavItem
            label="Tickets"
            active={activeTopLevel === "tickets"}
            onClick={() => {
              setView({ screen: "tickets" });
            }}
          />
          <SidebarNavItem
            label="Document Graph"
            active={activeTopLevel === "docgraph"}
            onClick={() => {
              setView({ screen: "docgraph" });
            }}
          />
          <SidebarNavItem
            label="Orchestration"
            active={activeTopLevel === "orchestration"}
            onClick={() => {
              setView({ screen: "orchestration" });
            }}
          />
          <SidebarNavItem
            label="PR Reviews"
            active={activeTopLevel === "prreviews"}
            onClick={() => {
              setView({ screen: "prreviews" });
            }}
          />
          <SidebarNavItem
            label="Roles"
            active={activeTopLevel === "roles"}
            onClick={() => {
              setView({ screen: "roles" });
            }}
          />
          <SidebarNavItem
            label="Secrets"
            active={activeTopLevel === "secrets"}
            onClick={() => {
              setView({ screen: "secrets" });
            }}
          />
          <SidebarNavItem
            label="Settings"
            active={activeTopLevel === "settings"}
            onClick={() => {
              setView({ screen: "settings" });
            }}
          />
        </SidebarNav>
      }
    >
      {content}
    </AppShell>
  );
}

export default App;
