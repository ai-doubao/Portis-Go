import { Button, Dialog, TextField } from '@radix-ui/themes';
import { FolderOpen, KeyRound, Plus } from 'lucide-react';
import React, { useId, useState } from 'react';
import { ConfirmAction, ErrorMessage } from './controls.jsx';
import { callDesktop } from './desktop.js';

const emptyHost = { alias: '', address: '', user: '', port: '22', identityFile: '' };

function AddHost({ hosts, connected, text }) {
  const labels = text.hosts;
  const id = useId();
  const [open, setOpen] = useState(false);
  const [form, setForm] = useState(emptyHost);
  const [working, setWorking] = useState('');
  const [error, setError] = useState('');
  const busy = Boolean(working);

  function changeOpen(next) {
    if (busy) return;
    setError('');
    setForm(emptyHost);
    setOpen(next);
  }

  function update(event) {
    const { name, value } = event.currentTarget;
    setForm((previous) => ({ ...previous, [name]: value }));
  }

  async function pickIdentity() {
    if (busy || !connected) return;
    setWorking('picking');
    setError('');
    try {
      const path = await callDesktop('PickIdentity');
      if (path) setForm((previous) => ({ ...previous, identityFile: path }));
    } catch {
      setError('pickFailed');
    } finally {
      setWorking('');
    }
  }

  async function save(event) {
    event.preventDefault();
    if (busy || !connected) return;
    const alias = form.alias.trim();
    const address = form.address.trim();
    const user = form.user.trim();
    const port = Number(form.port);

    if (!alias || !address || !user) return setError('required');
    if (!Number.isInteger(port) || port < 1 || port > 65535) return setError('invalidPort');
    if (hosts.some((host) => host.alias === alias)) return setError('duplicate');

    setWorking('saving');
    setError('');
    try {
      await callDesktop('AddHost', alias, address, user, port, form.identityFile);
      setForm(emptyHost);
      setOpen(false);
    } catch {
      setError('saveFailed');
    } finally {
      setWorking('');
    }
  }

  return (
    <Dialog.Root open={open} onOpenChange={changeOpen}>
      <Dialog.Trigger>
        <Button variant="outline" disabled={!connected}><Plus size={16} aria-hidden="true" />{labels.add}</Button>
      </Dialog.Trigger>
      <Dialog.Content maxWidth="490px" onEscapeKeyDown={(event) => busy && event.preventDefault()} onInteractOutside={(event) => busy && event.preventDefault()}>
        <Dialog.Title>{labels.add}</Dialog.Title>
        <Dialog.Description size="2" color="gray">{labels.description}</Dialog.Description>
        <form className="dialog-form" noValidate onSubmit={save}>
          {['alias', 'address', 'user', 'port'].map((field) => (
            <div className="form-field" key={field}>
              <label htmlFor={`${id}-${field}`}>{labels[field]}</label>
              <TextField.Root
                id={`${id}-${field}`}
                name={field}
                type={field === 'port' ? 'number' : 'text'}
                value={form[field]}
                onChange={update}
                autoComplete="off"
                spellCheck={false}
                disabled={busy}
                required
              />
            </div>
          ))}
          <div className="form-field">
            <label htmlFor={`${id}-identityFile`}>{labels.identity} <span className="muted">({text.optional})</span></label>
            <div className="file-field">
              <TextField.Root
                id={`${id}-identityFile`}
                name="identityFile"
                value={form.identityFile}
                onChange={update}
                autoComplete="off"
                spellCheck={false}
                disabled={busy}
              />
              <Button type="button" variant="soft" disabled={busy || !connected} onClick={pickIdentity}>
                <FolderOpen size={16} aria-hidden="true" />{labels.pick}
              </Button>
            </div>
          </div>
          {error && <ErrorMessage>{labels[error]}</ErrorMessage>}
          <div className="dialog-actions">
            <Dialog.Close><Button type="button" variant="soft" disabled={busy}>{text.cancel}</Button></Dialog.Close>
            <Button type="submit" highContrast disabled={busy || !connected}>
              {working === 'saving' ? labels.saving : labels.save}
            </Button>
          </div>
        </form>
      </Dialog.Content>
    </Dialog.Root>
  );
}

function destination({ address, user, port }) {
  const hostname = address.includes(':') && !address.startsWith('[') ? `[${address}]` : address;
  return `${user}@${hostname}:${port}`;
}

export function Hosts({ hosts, connected, text }) {
  const labels = text.hosts;
  return (
    <section aria-labelledby="hosts-title" className="collection">
      <div className="section-heading">
        <h2 id="hosts-title">{labels.title}</h2>
        <AddHost hosts={hosts} connected={connected} text={text} />
      </div>
      {hosts.length ? (
        <ul className="records" role="list">
          {hosts.map(({ alias, target }) => (
            <li className="record" key={alias}>
              <div className="record-details">
                <strong dir="auto">{alias}</strong>
                <code dir="ltr">{destination(target)}</code>
                {target.identityFile && (
                  <span className="record-identity" aria-label={labels.identity}>
                    <KeyRound size={13} aria-hidden="true" />
                    <bdi>{target.identityFile.split(/[\\/]/).at(-1)}</bdi>
                  </span>
                )}
              </div>
              <ConfirmAction
                action={labels.remove}
                title={labels.removeTitle(alias)}
                description={labels.removeDescription}
                progress={labels.removing}
                failed={labels.removeFailed}
                cancel={text.cancel}
                disabled={!connected}
                submit={() => callDesktop('RemoveHost', alias)}
              />
            </li>
          ))}
        </ul>
      ) : <p className="collection-empty">{labels.empty}</p>}
    </section>
  );
}
