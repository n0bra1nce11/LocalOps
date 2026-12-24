import { useEffect, useState } from 'react';

export type SettingsValues = { listen: string; collection_interval: string; history_retention: string };
export type SettingsView = { active: SettingsValues; saved: SettingsValues; restart_required: boolean; active_process_termination_allowlist?: string[]; active_docker_lifecycle_allowlist?: string[]; active_service_lifecycle_allowlist?: string[] };

export default function SettingsPanel({ view, onSave }: { view: SettingsView; onSave: (values: SettingsValues) => Promise<SettingsView> }) {
  const [draft, setDraft] = useState(view.saved);
  const [current, setCurrent] = useState(view);
  const [saving, setSaving] = useState(false);
  const [error, setError] = useState('');
  const [message, setMessage] = useState('');
  useEffect(() => { setDraft(view.saved); setCurrent(view); }, [view]);
  const save = async (event: React.FormEvent) => {
    event.preventDefault(); setSaving(true); setError(''); setMessage('');
    try { const updated = await onSave(draft); setCurrent(updated); setDraft(updated.saved); setMessage(updated.restart_required ? 'Settings saved. Restart LocalOps to apply changes.' : 'Settings saved.'); }
    catch { setError('Settings could not be saved. Check the values and try again.'); }
    finally { setSaving(false); }
  };
  return <section className="panel"><div className="panel-heading"><div><h2>Application settings</h2><p>Changes are stored in a protected local TOML file.</p></div></div>
    {current.restart_required && <p role="status" className="badge warn">Restart LocalOps to apply saved settings.</p>}
    <p>Active: {current.active.listen} · refresh {current.active.collection_interval} · history {current.active.history_retention}</p>
    <form onSubmit={(event) => void save(event)} className="settings-form">
      <label htmlFor="settings-listen">Listening address</label><input id="settings-listen" value={draft.listen} onChange={(event) => setDraft({ ...draft, listen: event.target.value })} required /><small>Numeric loopback address and port, such as 127.0.0.1:9876.</small>
      <label htmlFor="settings-interval">Collection interval</label><input id="settings-interval" value={draft.collection_interval} onChange={(event) => setDraft({ ...draft, collection_interval: event.target.value })} required /><small>1s to 1m.</small>
      <label htmlFor="settings-retention">History retention</label><input id="settings-retention" value={draft.history_retention} onChange={(event) => setDraft({ ...draft, history_retention: event.target.value })} required /><small>1h to 720h.</small>
      <button className="button primary" type="submit" disabled={saving}>{saving ? 'Saving…' : 'Save settings'}</button>
    </form>
    {error && <p role="alert" className="error">{error}</p>}{message && <p role="status">{message}</p>}
    <p className="subtle">Startup command-line flags override corresponding saved values. A changed listening address takes effect after restart.</p>
    <p className="subtle">Process termination allowlist: {view.active_process_termination_allowlist?.length ? view.active_process_termination_allowlist.join(', ') : 'empty (actions disabled)'}. Edit the protected TOML file to change it, then restart.</p>
    <p className="subtle">Docker lifecycle allowlist: {view.active_docker_lifecycle_allowlist?.length ? `${view.active_docker_lifecycle_allowlist.length} container IDs` : 'empty (actions disabled)'}. Edit the protected TOML file to change it, then restart.</p>
    <p className="subtle">Service lifecycle allowlist: {view.active_service_lifecycle_allowlist?.length ? `${view.active_service_lifecycle_allowlist.length} service targets` : 'empty (actions disabled)'}. Edit the protected TOML file to change it, then restart.</p>
  </section>;
}
