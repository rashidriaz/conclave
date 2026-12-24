import { useState } from "react";
import { Badge } from "../../components/Badge/Badge";
import { Input } from "../../components/Input/Input";
import { Select } from "../../components/Select/Select";
import "./SettingsScreen.css";

export interface ClaudeAccount {
  label: string;
  auth: string;
  status: string;
}

export type SettingField =
  | { kind: "toggle"; id: string; label: string; hint: string; defaultOn: boolean }
  | { kind: "fixed"; label: string; hint: string }
  | { kind: "input"; label: string; hint: string; defaultValue: string }
  | { kind: "select"; label: string; hint: string; defaultValue: string; options: string[] };

export interface SettingsSection {
  title: string;
  fields: SettingField[];
}

export interface SettingsScreenProps {
  claudeAccounts: ClaudeAccount[];
  sections: SettingsSection[];
  onSave?: () => void;
  onResetToDefaults?: () => void;
}

interface ToggleSwitchProps {
  label: string;
  on: boolean;
  disabled?: boolean;
  onToggle: () => void;
}

function ToggleSwitch({ label, on, disabled, onToggle }: ToggleSwitchProps) {
  return (
    <button
      type="button"
      aria-label={label}
      aria-pressed={on}
      aria-disabled={disabled}
      disabled={disabled}
      className={`settings__toggle${on ? " settings__toggle--on" : ""}`}
      onClick={onToggle}
    >
      <span className="settings__toggle-knob" />
    </button>
  );
}

export function SettingsScreen({
  claudeAccounts,
  sections,
  onSave,
  onResetToDefaults,
}: SettingsScreenProps) {
  const [disconnected, setDisconnected] = useState<Record<string, boolean>>({});
  const [poolOn, setPoolOn] = useState(false);
  const [hitlOn, setHitlOn] = useState(true);
  const [toggles, setToggles] = useState<Record<string, boolean>>({});

  const noConsoleKeys = disconnected["console-key-1 (primary)"] ?? false;
  const effectivePoolOn = noConsoleKeys ? false : poolOn;

  const poolHint = noConsoleKeys
    ? "no Console API key connected — reconnect console-key-1 above to re-enable automatic dispatch"
    : effectivePoolOn
      ? "on — spawns go to whichever connected Console API key is free (OAuth accounts stay solo-only, never auto-dispatched)"
      : "off — every spawn uses the primary API key alone, one at a time; OAuth accounts are never auto-dispatched either way";

  return (
    <div className="settings">
      <div>
        <h1 className="settings__title">Settings</h1>
        <div className="settings__subtitle">
          Local, single-user — these settings live in this machine's config, not a shared server
        </div>
      </div>

      <div className="settings__section">
        <div>
          <div className="settings__section-title">Claude accounts (parallel pool)</div>
          <div className="settings__section-hint">
            Each row is a separate credential set — a distinct{" "}
            <span className="settings__mono">CLAUDE_CONFIG_DIR</span> for an OAuth login, or a
            Console API key. Only API keys are eligible for pooled, automatic dispatch — see below.
          </div>
        </div>

        <div className="settings__warning">
          <span className="settings__warning-icon">!</span>
          <div>
            Anthropic's Pro/Max/Ultra usage limits and OAuth login are documented for{" "}
            <strong>ordinary individual use</strong>; automated multi-account orchestration isn't
            the sanctioned path. For production throughput, add Console <strong>API keys</strong>{" "}
            below instead of pooling personal subscriptions — OAuth accounts here are for
            solo/manual use.
          </div>
        </div>

        {claudeAccounts.map((account) => {
          const isDisconnected = disconnected[account.label] ?? false;
          return (
            <div key={account.label} className="settings__account">
              <div className="settings__account-left">
                <Badge variant="info">C</Badge>
                <div>
                  <div className="settings__account-label">{account.label}</div>
                  <div className="settings__account-auth">{account.auth}</div>
                </div>
              </div>
              <div className="settings__account-right">
                <Badge variant={isDisconnected ? "danger" : "neutral"}>
                  {isDisconnected ? "disconnected" : account.status}
                </Badge>
                {isDisconnected ? (
                  <button
                    type="button"
                    aria-label={`Reconnect ${account.label}`}
                    className="settings__link-button"
                    onClick={() => {
                      setDisconnected((prev) => ({ ...prev, [account.label]: false }));
                    }}
                  >
                    Reconnect
                  </button>
                ) : (
                  <button
                    type="button"
                    aria-label={`Disconnect ${account.label}`}
                    className="settings__link-button settings__link-button--muted"
                    onClick={() => {
                      setDisconnected((prev) => ({ ...prev, [account.label]: true }));
                    }}
                  >
                    Disconnect
                  </button>
                )}
              </div>
            </div>
          );
        })}

        <div className="settings__connect-row">
          <button type="button" className="settings__outline-button">
            + Connect Claude account (OAuth)
          </button>
          <button type="button" className="settings__outline-button">
            + Add Console API key
          </button>
        </div>

        <div className="settings__field-row">
          <div className="settings__field-text">
            <div className="settings__field-label">Distribute runs across the pool</div>
            <div className="settings__field-hint">{poolHint}</div>
          </div>
          <ToggleSwitch
            label="Distribute runs across the pool"
            on={effectivePoolOn}
            disabled={noConsoleKeys}
            onToggle={() => {
              if (noConsoleKeys) return;
              setPoolOn((prev) => !prev);
            }}
          />
        </div>
      </div>

      <div className="settings__section">
        <div>
          <div className="settings__section-title">Autonomy</div>
          <div className="settings__section-hint">
            Default for new runs — each run's mode can still be overridden when it's spawned, in
            Orchestration
          </div>
        </div>

        <div className="settings__field-row">
          <div className="settings__field-text">
            <div className="settings__field-label">Human-in-the-loop by default</div>
            <div className="settings__field-hint">
              pause for your discretionary approval before each step — on by default; mandatory
              gates (playbook approval steps, the merge council) pause either way
            </div>
          </div>
          <ToggleSwitch
            label="Human-in-the-loop by default"
            on={hitlOn}
            onToggle={() => {
              setHitlOn((prev) => !prev);
            }}
          />
        </div>

        {!hitlOn && (
          <div className="settings__warning settings__warning--danger">
            <span className="settings__warning-icon settings__warning-icon--danger">!</span>
            <div>
              Agents can make mistakes. With human-in-the-loop off by default, a run won't pause
              for discretionary approval — it picks the best available option on its own and keeps
              going. It still stops at any mandatory gate: a playbook step marked as requiring
              approval, and the cross-agent review council before merge. Every decision it makes
              outside those gates is written to that run's <strong>Decision Log</strong> (Run
              Detail → Decisions) so you can review it after the fact.
            </div>
          </div>
        )}
      </div>

      {sections.map((section) => (
        <div key={section.title} className="settings__section">
          <div className="settings__section-title">{section.title}</div>
          {section.fields.map((field) => {
            const key = field.label;
            return (
              <div key={key} className="settings__field-row">
                <div className="settings__field-text">
                  <div className="settings__field-label">{field.label}</div>
                  <div className="settings__field-hint">{field.hint}</div>
                </div>
                {field.kind === "fixed" && (
                  <span className="settings__fixed-badge">always on · not configurable</span>
                )}
                {field.kind === "toggle" && (
                  <ToggleSwitch
                    label={field.label}
                    on={toggles[field.id] ?? field.defaultOn}
                    onToggle={() => {
                      setToggles((prev) => ({
                        ...prev,
                        [field.id]: !(prev[field.id] ?? field.defaultOn),
                      }));
                    }}
                  />
                )}
                {field.kind === "input" && (
                  <Input
                    aria-label={field.label}
                    className="settings__input"
                    defaultValue={field.defaultValue}
                  />
                )}
                {field.kind === "select" && (
                  <Select
                    aria-label={field.label}
                    className="settings__select"
                    defaultValue={field.defaultValue}
                    options={field.options.map((o) => ({ value: o, label: o }))}
                  />
                )}
              </div>
            );
          })}
        </div>
      ))}

      <div className="settings__footer">
        <button type="button" className="settings__outline-button" onClick={onResetToDefaults}>
          Reset to defaults
        </button>
        <button type="button" className="settings__save-button" onClick={onSave}>
          Save changes
        </button>
      </div>
    </div>
  );
}
