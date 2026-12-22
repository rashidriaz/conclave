import { useState } from "react";
import { Badge } from "../../components/Badge/Badge";
import { Input } from "../../components/Input/Input";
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
import "./SecretsScreen.css";

export type SecretScope = "global" | "per-ticket";

export interface Secret {
  name: string;
  scope: SecretScope;
  suffix: string;
  rotated: string;
}

export interface TicketOption {
  value: string;
  label: string;
}

export interface SecretsScreenProps {
  secrets: Secret[];
  ticketOptions: TicketOption[];
}

export function SecretsScreen({ secrets: initialSecrets, ticketOptions }: SecretsScreenProps) {
  const [secrets, setSecrets] = useState<Secret[]>(initialSecrets);
  const [revoked, setRevoked] = useState<Record<string, boolean>>({});
  const [rotated, setRotated] = useState<Record<string, boolean>>({});
  const [revokeTarget, setRevokeTarget] = useState<string | null>(null);

  const [addOpen, setAddOpen] = useState(false);
  const [addScope, setAddScope] = useState<SecretScope>("global");
  const [addTicket, setAddTicket] = useState(ticketOptions[0]?.value ?? "");
  const [addName, setAddName] = useState("");
  const [addValue, setAddValue] = useState("");

  function openAdd() {
    setAddOpen(true);
    setAddScope("global");
    setAddTicket(ticketOptions[0]?.value ?? "");
    setAddName("");
    setAddValue("");
  }

  function saveSecret() {
    if (addName.trim() === "") return;
    setSecrets((prev) => [
      ...prev,
      { name: addName, scope: addScope, suffix: addValue.slice(-4) || "0000", rotated: "just now" },
    ]);
    setAddOpen(false);
  }

  return (
    <div className="secrets">
      <div className="secrets__header">
        <div>
          <h1 className="secrets__title">Secrets</h1>
          <div className="secrets__subtitle">
            Stored in the OS keychain — Conclave never writes a raw value to disk or logs
          </div>
        </div>
        <button type="button" className="secrets__add-button" onClick={openAdd}>
          + Add secret
        </button>
      </div>

      <Table>
        <TableHead>
          <TableRow>
            <TableHeaderCell>Name</TableHeaderCell>
            <TableHeaderCell>Scope</TableHeaderCell>
            <TableHeaderCell>Value</TableHeaderCell>
            <TableHeaderCell>Rotated</TableHeaderCell>
            <TableHeaderCell>Actions</TableHeaderCell>
          </TableRow>
        </TableHead>
        <TableBody>
          {secrets.map((secret) => {
            const isRevoked = revoked[secret.name] ?? false;
            const isRotated = rotated[secret.name] ?? false;
            return (
              <TableRow key={secret.name}>
                <TableCell style={{ opacity: isRevoked ? 0.55 : 1 }}>{secret.name}</TableCell>
                <TableCell style={{ opacity: isRevoked ? 0.55 : 1 }}>
                  <Badge variant="neutral">{secret.scope}</Badge>
                </TableCell>
                <TableCell className="secrets__mono" style={{ opacity: isRevoked ? 0.55 : 1 }}>
                  ••••••••{secret.suffix}
                </TableCell>
                <TableCell className="secrets__muted" style={{ opacity: isRevoked ? 0.55 : 1 }}>
                  {isRotated ? "just now" : secret.rotated}
                </TableCell>
                <TableCell>
                  {isRevoked ? (
                    <Badge variant="danger">revoked</Badge>
                  ) : (
                    <div className="secrets__actions">
                      {isRotated ? (
                        <span className="secrets__rotated-label">Rotated</span>
                      ) : (
                        <button
                          type="button"
                          className="secrets__action-link"
                          onClick={() => {
                            setRotated((prev) => ({ ...prev, [secret.name]: true }));
                          }}
                        >
                          Rotate
                        </button>
                      )}
                      <button
                        type="button"
                        className="secrets__action-link secrets__action-link--danger"
                        onClick={() => {
                          setRevokeTarget(secret.name);
                        }}
                      >
                        Revoke
                      </button>
                    </div>
                  )}
                </TableCell>
              </TableRow>
            );
          })}
        </TableBody>
      </Table>

      <Modal
        open={addOpen}
        onClose={() => {
          setAddOpen(false);
        }}
        title="Add a secret"
        footer={
          <>
            <button
              type="button"
              className="secrets__dialog-cancel"
              onClick={() => {
                setAddOpen(false);
              }}
            >
              Cancel
            </button>
            <button type="button" className="secrets__dialog-confirm" onClick={saveSecret}>
              Save to keychain
            </button>
          </>
        }
      >
        <div className="secrets__dialog-body">
          <Input
            label="Name"
            placeholder="e.g. ANTHROPIC_API_KEY"
            value={addName}
            onChange={(e) => {
              setAddName(e.target.value);
            }}
          />
          <Select
            label="Scope"
            value={addScope}
            onChange={(e) => {
              setAddScope(e.target.value as SecretScope);
            }}
            options={[
              { value: "global", label: "Global" },
              { value: "per-ticket", label: "Per-ticket" },
            ]}
          />
          {addScope === "per-ticket" && (
            <Select
              label="Ticket"
              value={addTicket}
              onChange={(e) => {
                setAddTicket(e.target.value);
              }}
              options={ticketOptions}
            />
          )}
          <Input
            label="Value"
            type="password"
            placeholder="Paste from keychain — never typed in the clear"
            helperText="Stored directly in the OS keychain on save — never written to disk here"
            value={addValue}
            onChange={(e) => {
              setAddValue(e.target.value);
            }}
          />
        </div>
      </Modal>

      <Modal
        open={revokeTarget !== null}
        onClose={() => {
          setRevokeTarget(null);
        }}
        title={`Revoke ${revokeTarget ?? ""}?`}
        footer={
          <>
            <button
              type="button"
              className="secrets__dialog-cancel"
              onClick={() => {
                setRevokeTarget(null);
              }}
            >
              Cancel
            </button>
            <button
              type="button"
              className="secrets__dialog-revoke"
              onClick={() => {
                if (revokeTarget) {
                  setRevoked((prev) => ({ ...prev, [revokeTarget]: true }));
                }
                setRevokeTarget(null);
              }}
            >
              Revoke
            </button>
          </>
        }
      >
        <div className="secrets__revoke-body">
          This removes it from the keychain everywhere it's used. Agent runs that depend on it will
          fail until it's replaced.
        </div>
      </Modal>
    </div>
  );
}
