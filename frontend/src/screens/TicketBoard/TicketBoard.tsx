import { useState } from "react";
import { Avatar } from "../../components/Avatar/Avatar";
import { Badge, type BadgeVariant } from "../../components/Badge/Badge";
import { Card } from "../../components/Card/Card";
import "./TicketBoard.css";

export interface Ticket {
  key: string;
  title: string;
  status: string;
  statusVariant: BadgeVariant;
  tasksDone: number;
  tasksTotal: number;
  agents?: string[];
}

export interface TicketColumn {
  title: string;
  tickets: Ticket[];
}

export interface TicketBoardProps {
  columns: TicketColumn[];
  openCount: number;
  inReviewCount: number;
  onFetchTicket?: (key: string) => void;
  onOpenTicket?: (ticket: Ticket) => void;
}

export function TicketBoard({
  columns,
  openCount,
  inReviewCount,
  onFetchTicket,
  onOpenTicket,
}: TicketBoardProps) {
  const [jiraKey, setJiraKey] = useState("");

  return (
    <div className="ticket-board">
      <div className="ticket-board__header">
        <div>
          <h1 className="ticket-board__title">Tickets</h1>
          <div className="ticket-board__subtitle">
            {openCount} open · {inReviewCount} in review
          </div>
        </div>
        <div className="ticket-board__fetch">
          <input
            className="ticket-board__fetch-input"
            placeholder="Jira key, e.g. CNV-118"
            aria-label="Jira key"
            value={jiraKey}
            onChange={(e) => {
              setJiraKey(e.target.value);
            }}
          />
          <button
            type="button"
            className="ticket-board__fetch-button"
            onClick={() => onFetchTicket?.(jiraKey)}
          >
            Fetch ticket
          </button>
        </div>
      </div>

      <div className="ticket-board__columns">
        {columns.map((column) => (
          <div key={column.title} className="ticket-board__column">
            <div className="ticket-board__column-header">
              {column.title}
              <span className="ticket-board__column-count">{column.tickets.length}</span>
            </div>
            {column.tickets.map((ticket) => (
              <Card
                key={ticket.key}
                className="ticket-board__card"
                onClick={
                  onOpenTicket
                    ? () => {
                        onOpenTicket(ticket);
                      }
                    : undefined
                }
              >
                <div className="ticket-board__card-top">
                  <span className="ticket-board__key">{ticket.key}</span>
                  <Badge variant={ticket.statusVariant}>{ticket.status}</Badge>
                </div>
                <div className="ticket-board__card-title">{ticket.title}</div>
                <div className="ticket-board__card-bottom">
                  <span className="ticket-board__tasks">
                    {ticket.tasksDone}/{ticket.tasksTotal} tasks
                  </span>
                  {ticket.agents && ticket.agents.length > 0 && (
                    <div className="ticket-board__agents">
                      {ticket.agents.map((agent) => (
                        <Avatar key={agent} name={agent} size="sm" />
                      ))}
                    </div>
                  )}
                </div>
              </Card>
            ))}
          </div>
        ))}
      </div>
    </div>
  );
}
