import { useEffect, useState } from "react";
import { Button } from "@ui-sdk/react/button";

export function Feedback({ error }: { error: string }) {
  return error && <p className="error" role="alert">{error}</p>;
}

export function useAction() {
  const [busy, setBusy] = useState(false);
  const [error, setError] = useState("");
  async function run(action: () => Promise<void>) {
    setBusy(true);
    setError("");
    try {
      await action();
    } catch (cause) {
      setError(cause instanceof Error ? cause.message : "Falha ao concluir a operação.");
    } finally {
      setBusy(false);
    }
  }
  return { busy, error, run };
}

export type Loaded<T> = ReturnType<typeof useLoad<T>>;

export function useLoad<T>(load: () => Promise<T>, enabled = true) {
  const [data, setData] = useState<T>();
  const [error, setError] = useState("");
  useEffect(() => {
    if (!enabled) { setData(undefined); setError(""); return; }
    let current = true;
    load().then(
      value => { if (current) { setData(value); setError(""); } },
      cause => { if (current) { setError(cause instanceof Error ? cause.message : "Falha ao carregar."); } },
    );
    return () => { current = false; };
  }, [load, enabled]);
  return { data, error, setData };
}

export function ShareLink({ url, destination, children }: {
  url: string;
  destination?: string;
  children?: React.ReactNode;
}) {
  const [copied, setCopied] = useState(false);
  const [error, setError] = useState("");
  return <section className="share">
    {children}
    <label>Link do convite<input value={url} readOnly onFocus={event => event.currentTarget.select()} /></label>
    <div className="actions">
      <Button onClick={async () => {
        try {
          await navigator.clipboard.writeText(url);
          setCopied(true);
          setError("");
        } catch {
          setError("Selecione e copie o link no campo acima.");
        }
      }}>{copied ? "Copiado" : "Copiar link"}</Button>
      {destination && <a className="button primary" href={destination} target="_blank" rel="noreferrer">Abrir WhatsApp</a>}
    </div>
    <Feedback error={error} />
  </section>;
}

export function PawIcon() {
  return <svg viewBox="0 0 24 24" aria-hidden="true"><g fill="currentColor">
    <ellipse cx="6" cy="10" rx="2.2" ry="2.8" /><ellipse cx="10" cy="6" rx="2.2" ry="2.8" />
    <ellipse cx="14.5" cy="6" rx="2.2" ry="2.8" /><ellipse cx="18.5" cy="10" rx="2.2" ry="2.8" />
    <path d="M12.2 11.5c-3 0-6.2 4.3-6.2 6.4 0 1.7 1.4 2.4 3 2.1 1.3-.2 2.1-.7 3.2-.7s1.9.5 3.2.7c1.6.3 3-.4 3-2.1 0-2.1-3.2-6.4-6.2-6.4z" />
  </g></svg>;
}

export function KindIcon({ kind }: { kind: "photo" | "vaccine" }) {
  return <svg viewBox="0 0 24 24" aria-hidden="true" fill="none" stroke="currentColor" strokeWidth="2" strokeLinecap="round" strokeLinejoin="round">
    {kind === "photo"
      ? <><path d="M4 8h3l2-3h6l2 3h3v11H4z" /><circle cx="12" cy="13" r="3.5" /></>
      : <path d="M17 3l4 4M19 5l-9 9M14 6l4 4M6 14l4 4M8 16l-5 5M12 8l-6 6" />}
  </svg>;
}

const petColors = ["#b7834f", "#5e7f6a", "#8b6fa8", "#6b7c8f", "#a7664b", "#4f7d86", "#8a7a3f"];

export function PetMark({ name }: { name: string }) {
  const hash = [...name].reduce((sum, char) => sum + char.charCodeAt(0), 0);
  return <span className="pet" aria-hidden="true" style={{ "--pet": petColors[hash % petColors.length] } as React.CSSProperties}>
    {name.trim().charAt(0).toUpperCase()}
  </span>;
}
