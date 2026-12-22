import { useState } from "react";
import { Input } from "../../components/Input/Input";
import { Modal } from "../../components/Modal/Modal";
import { Textarea } from "../../components/Textarea/Textarea";
import "./RolesScreen.css";

export type PermissionMark = "allowed" | "denied" | "gated";

export interface Permission {
  label: string;
  mark: PermissionMark;
}

export interface Role {
  name: string;
  scope: string;
  permissions: Permission[];
}

const MARK_SYMBOL: Record<PermissionMark, string> = {
  allowed: "✓",
  denied: "✕",
  gated: "✓ gated",
};

export interface RolesScreenProps {
  roles: Role[];
}

export function RolesScreen({ roles: initialRoles }: RolesScreenProps) {
  const [roles, setRoles] = useState<Role[]>(initialRoles);
  const [createOpen, setCreateOpen] = useState(false);
  const [method, setMethod] = useState<"paste" | "import">("paste");
  const [draftName, setDraftName] = useState("");
  const [draftBody, setDraftBody] = useState("");
  const [draftFileName, setDraftFileName] = useState("");

  const hasFile = draftFileName !== "";
  const createDisabled = draftName.trim() === "" || (method === "paste" ? draftBody.trim() === "" : !hasFile);

  function openCreate() {
    setCreateOpen(true);
    setMethod("paste");
    setDraftName("");
    setDraftBody("");
    setDraftFileName("");
  }

  function confirmCreate() {
    if (createDisabled) return;
    const newRole: Role = {
      name: draftName,
      scope: "custom",
      permissions: [
        {
          label: method === "paste" ? "Pasted instructions" : `Imported from ${draftFileName}`,
          mark: "allowed",
        },
      ],
    };
    setRoles((prev) => [...prev, newRole]);
    setCreateOpen(false);
  }

  return (
    <div className="roles">
      <div className="roles__header">
        <div>
          <h1 className="roles__title">Roles</h1>
          <div className="roles__subtitle">
            Provider-agnostic permission sets — enforced by the orchestrator, not just convention.
            Either Claude Code or Codex CLI can be assigned to a role.
          </div>
        </div>
        <button type="button" className="roles__new-button" onClick={openCreate}>
          + New role
        </button>
      </div>

      <div className="roles__list">
        {roles.map((role) => (
          <div key={role.name} className="roles__card">
            <div className="roles__card-header">
              <div className="roles__card-name">{role.name}</div>
              <span className="roles__card-scope">{role.scope}</span>
            </div>
            <div className="roles__permission-grid">
              {role.permissions.map((p) => (
                <div key={p.label} className="roles__permission">
                  <span className={`roles__permission-mark roles__permission-mark--${p.mark}`}>
                    {MARK_SYMBOL[p.mark]}
                  </span>
                  {p.label}
                </div>
              ))}
            </div>
          </div>
        ))}
      </div>

      <div className="roles__footnote">
        A role's instructions apply regardless of which CLI runs it — defining it once here means
        Claude Code and Codex CLI both get identical permissions, with no per-provider duplication.
      </div>

      <Modal
        open={createOpen}
        onClose={() => {
          setCreateOpen(false);
        }}
        title="New role"
        footer={
          <>
            <button
              type="button"
              className="roles__dialog-cancel"
              onClick={() => {
                setCreateOpen(false);
              }}
            >
              Cancel
            </button>
            <button
              type="button"
              className="roles__dialog-confirm"
              disabled={createDisabled}
              onClick={confirmCreate}
            >
              Create role
            </button>
          </>
        }
      >
        <div className="roles__dialog-body">
          <div className="roles__method-toggle">
            <button
              type="button"
              aria-pressed={method === "paste"}
              className={`roles__method-button${method === "paste" ? " roles__method-button--active" : ""}`}
              onClick={() => {
                setMethod("paste");
              }}
            >
              Paste instructions
            </button>
            <button
              type="button"
              aria-pressed={method === "import"}
              className={`roles__method-button${method === "import" ? " roles__method-button--active" : ""}`}
              onClick={() => {
                setMethod("import");
              }}
            >
              Import a file
            </button>
          </div>

          <Input
            label="Role name"
            placeholder="e.g. Release Manager"
            value={draftName}
            onChange={(e) => {
              setDraftName(e.target.value);
            }}
          />

          {method === "paste" ? (
            <Textarea
              label="Instructions"
              rows={5}
              placeholder="Paste the role's permission set / instructions here…"
              value={draftBody}
              onChange={(e) => {
                setDraftBody(e.target.value);
              }}
            />
          ) : (
            <div className="roles__field">
              <div className="roles__field-label">File</div>
              <div className="roles__file-drop">
                {hasFile ? (
                  <div className="roles__file-name">{draftFileName}</div>
                ) : (
                  <div className="roles__file-hint">.md / .txt role definition</div>
                )}
                <button
                  type="button"
                  className="roles__choose-file"
                  onClick={() => {
                    setDraftFileName("release-manager-role.md");
                  }}
                >
                  {hasFile ? "Choose a different file" : "Choose file…"}
                </button>
              </div>
            </div>
          )}
        </div>
      </Modal>
    </div>
  );
}
