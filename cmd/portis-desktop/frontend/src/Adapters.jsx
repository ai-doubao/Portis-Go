import { Button, Checkbox, Dialog, TextField } from '@radix-ui/themes';
import { Plus } from 'lucide-react';
import React, { useEffect, useId, useRef, useState } from 'react';
import { ConfirmAction, CopyButton, ErrorMessage } from './controls.jsx';
import { callDesktop } from './desktop.js';

function CreatePairing({ hosts, connected, text }) {
  const labels = text.adapters;
  const nameId = useId();
  const resultTitle = useRef(null);
  const [open, setOpen] = useState(false);
  const [name, setName] = useState('');
  const [selected, setSelected] = useState([]);
  const [working, setWorking] = useState(false);
  const [pairingKey, setPairingKey] = useState(null);
  const [error, setError] = useState('');

  function changeOpen(next) {
    if (working) return;
    setOpen(next);
    setName('');
    setSelected([]);
    setPairingKey(null);
    setError('');
  }

  function select(alias, checked) {
    setSelected((previous) => checked ? [...previous, alias] : previous.filter((item) => item !== alias));
  }

  async function create(event) {
    event.preventDefault();
    if (working || !connected) return;
    const aliases = hosts.map(({ alias }) => alias).filter((alias) => selected.includes(alias));
    if (!name.trim()) return setError('nameRequired');
    if (!aliases.length) return setError('hostsRequired');

    setWorking(true);
    setError('');
    try {
      setPairingKey(await callDesktop('CreatePairing', name.trim(), aliases));
    } catch {
      setError('createFailed');
    } finally {
      setWorking(false);
    }
  }

  useEffect(() => {
    if (pairingKey !== null) resultTitle.current?.focus();
  }, [pairingKey]);

  return (
    <Dialog.Root open={open} onOpenChange={changeOpen}>
      <Dialog.Trigger>
        <Button variant="outline" disabled={!connected || !hosts.length}>
          <Plus size={16} aria-hidden="true" />{labels.create}
        </Button>
      </Dialog.Trigger>
      <Dialog.Content
        maxWidth="490px"
        onEscapeKeyDown={(event) => working && event.preventDefault()}
        onInteractOutside={(event) => (working || pairingKey !== null) && event.preventDefault()}
      >
        {pairingKey !== null ? (
          <>
            <Dialog.Title ref={resultTitle} tabIndex={-1}>{labels.created}</Dialog.Title>
            <Dialog.Description size="2" color="gray">{labels.keyDescription}</Dialog.Description>
            <figure className="command-block key-block">
              <figcaption>{labels.key}</figcaption>
              <pre tabIndex={0} aria-label={labels.key} dir="ltr"><code>{pairingKey}</code></pre>
            </figure>
            <div className="dialog-actions">
              <CopyButton text={pairingKey} label={labels.copyKey} copy={text} />
              <Dialog.Close><Button highContrast>{text.close}</Button></Dialog.Close>
            </div>
          </>
        ) : (
          <>
            <Dialog.Title>{labels.create}</Dialog.Title>
            <Dialog.Description size="2" color="gray">{labels.description}</Dialog.Description>
            <form className="dialog-form" noValidate onSubmit={create}>
              <div className="form-field">
                <label htmlFor={nameId}>{labels.name}</label>
                <TextField.Root id={nameId} value={name} onChange={(event) => setName(event.currentTarget.value)} disabled={working} required />
              </div>
              <fieldset className="host-fieldset">
                <legend>{labels.hosts}</legend>
                <div className="host-choices">
                  {hosts.map(({ alias }) => (
                    <label className="host-choice" key={alias}>
                      <Checkbox checked={selected.includes(alias)} onCheckedChange={(checked) => select(alias, checked)} disabled={working} />
                      <bdi>{alias}</bdi>
                    </label>
                  ))}
                  {!hosts.length && <p className="muted">{labels.noHosts}</p>}
                </div>
              </fieldset>
              {error && <ErrorMessage>{labels[error]}</ErrorMessage>}
              <div className="dialog-actions">
                <Dialog.Close><Button type="button" variant="soft" disabled={working}>{text.cancel}</Button></Dialog.Close>
                <Button type="submit" highContrast disabled={working || !connected || !hosts.length}>
                  {working ? labels.creating : labels.create}
                </Button>
              </div>
            </form>
          </>
        )}
      </Dialog.Content>
    </Dialog.Root>
  );
}

function AdapterSetup({ text }) {
  const labels = text.adapters;
  const steps = [
    { description: labels.setup, command: 'portis.exe setup' },
    { description: labels.mcp, command: 'portis.exe mcp' },
  ];

  return (
    <section className="setup" aria-labelledby="setup-title">
      <h3 id="setup-title">{labels.connect}</h3>
      <ol className="setup-steps" role="list">
        {steps.map(({ description, command }) => (
          <li key={command}>
            <p>{description}</p>
            <div className="setup-command">
              <code dir="ltr">{command}</code>
              <CopyButton text={command} label={labels.copyCommand(command)} copy={text} compact />
            </div>
          </li>
        ))}
      </ol>
    </section>
  );
}

export function Adapters({ hosts, pairings, connected, text }) {
  const labels = text.adapters;
  return (
    <section aria-labelledby="adapters-title" className="collection">
      <div className="section-heading">
        <h2 id="adapters-title">{labels.title}</h2>
        <CreatePairing hosts={hosts} connected={connected} text={text} />
      </div>
      {pairings.length ? (
        <ul className="records" role="list">
          {pairings.map(({ id, name, hosts: allowed }) => (
            <li className="record" key={id}>
              <div className="record-details">
                <strong dir="auto">{name}</strong>
                <span>{allowed?.length ? allowed.join(', ') : labels.noHosts}</span>
              </div>
              <ConfirmAction
                action={labels.revoke}
                title={labels.revokeTitle(name)}
                description={labels.revokeDescription}
                progress={labels.revoking}
                failed={labels.revokeFailed}
                cancel={text.cancel}
                disabled={!connected}
                submit={() => callDesktop('RevokePairing', id)}
              />
            </li>
          ))}
        </ul>
      ) : <p className="collection-empty">{hosts.length ? labels.empty : labels.requiresHost}</p>}
      <AdapterSetup text={text} />
    </section>
  );
}
