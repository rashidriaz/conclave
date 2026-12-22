import { AppShell } from './layout/AppShell/AppShell';
import { SidebarNav, SidebarNavItem } from './components/SidebarNav/SidebarNav';
import { TicketBoard, type TicketColumn } from './screens/TicketBoard/TicketBoard';

const COLUMNS: TicketColumn[] = [
    {
        title: 'Draft',
        tickets: [
            {
                key: 'CNV-118',
                title: 'Document graph screen: cross-link requirements to tasks',
                status: 'draft',
                statusVariant: 'neutral',
                tasksDone: 0,
                tasksTotal: 3,
            },
            {
                key: 'CNV-122',
                title: 'Secrets screen: OS keychain paste-to-store',
                status: 'draft',
                statusVariant: 'neutral',
                tasksDone: 0,
                tasksTotal: 2,
            },
        ],
    },
    {
        title: 'In progress',
        tickets: [
            {
                key: 'CNV-104',
                title: 'CLI spawner: worktree create + billion-context wiring',
                status: 'running',
                statusVariant: 'info',
                tasksDone: 2,
                tasksTotal: 4,
                agents: ['Claude', 'Codex'],
            },
            {
                key: 'CNV-108',
                title: 'Local RAG retrieval for incoming PR review',
                status: 'in progress',
                statusVariant: 'neutral',
                tasksDone: 1,
                tasksTotal: 3,
                agents: ['Codex'],
            },
        ],
    },
    {
        title: 'Review',
        tickets: [
            {
                key: 'CNV-096',
                title: 'MCP context server: get/log/update tool contracts',
                status: 'needs review',
                statusVariant: 'warning',
                tasksDone: 4,
                tasksTotal: 4,
            },
        ],
    },
    {
        title: 'Merged',
        tickets: [
            {
                key: 'CNV-081',
                title: 'Repo scaffold: monorepo layout + docker-compose pgvector',
                status: 'merged',
                statusVariant: 'success',
                tasksDone: 3,
                tasksTotal: 3,
            },
        ],
    },
];

function App() {
    return (
        <AppShell
            brand="Conclave"
            nav={
                <SidebarNav aria-label="Primary">
                    <SidebarNavItem label="Tickets" active />
                    <SidebarNavItem label="Document Graph" />
                    <SidebarNavItem label="Orchestration" />
                    <SidebarNavItem label="PR Reviews" />
                    <SidebarNavItem label="Roles" />
                    <SidebarNavItem label="Secrets" />
                    <SidebarNavItem label="Settings" />
                </SidebarNav>
            }
        >
            <TicketBoard columns={COLUMNS} openCount={12} inReviewCount={3} />
        </AppShell>
    );
}

export default App;
