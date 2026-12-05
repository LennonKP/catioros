import { useRef, useState, type FormEvent } from "react";
import { Button } from "@ui-sdk/react/button";
import { Input } from "@ui-sdk/react/input";
import { type Adopter, type Adoption, type Contract, formatDay, request, send } from "./api";
import { Feedback, ShareLink, useAction, useLoad } from "./ui";

interface AdoptionInvite {
  adoption: Adoption;
  token: string;
}

const loadAdoptions = () => Promise.all([
  request<Adoption[]>("/api/adoptions"),
  request<Adopter[]>("/api/adopters"),
  request<Contract[]>("/api/contracts"),
]);

const inviteLabels = {
  active: "Link ativo", revoked: "Link revogado", expired: "Link expirado", none: "Sem link",
};

export function AdoptionsPage() {
  const resource = useLoad(loadAdoptions);
  const [creating, setCreating] = useState(false);
  const [invite, setInvite] = useState<AdoptionInvite>();
  const change = useAction();

  async function refresh() {
    resource.setData(await loadAdoptions());
  }

  return <section>
    <header className="section-header">
      <h1>Adoções</h1>
      {!creating && <Button className="primary" onClick={() => { setInvite(undefined); setCreating(true); }}>Nova adoção</Button>}
    </header>
    <Feedback error={resource.error || change.error} />
    {creating && resource.data && <AdoptionForm
      adopters={resource.data[1]}
      contracts={resource.data[2]}
      cancel={() => setCreating(false)}
      onCreate={async item => { setInvite(item); setCreating(false); await refresh(); }}
    />}
    {invite && <AdopterShare key={invite.token} invite={invite} />}
    {resource.data && <ul className="records">
      {resource.data[0].map(item => <li key={item.id}>
        <div>
          <strong>{item.dog}</strong>
          <p>{item.adopter.name} · {formatDay(item.adoptedOn)}</p>
          <span className="status">{inviteLabels[item.inviteStatus]}</span>
        </div>
        <div className="actions">
          <a href={`/?adocao=${item.id}`}>Pendências</a>
          <Button disabled={change.busy} onClick={() => change.run(async () => {
            const next = await send<AdoptionInvite>(`/api/adoptions/${item.id}/invite`);
            setInvite(next);
            await refresh();
          })}>{item.inviteStatus === "active" ? "Substituir link" : "Gerar link"}</Button>
          {item.inviteStatus === "active" && <Button disabled={change.busy} onClick={() => change.run(async () => {
            await request(`/api/adoptions/${item.id}/invite`, { method: "DELETE" });
            if (invite?.adoption.id === item.id) setInvite(undefined);
            await refresh();
          })}>Revogar link</Button>}
        </div>
      </li>)}
    </ul>}
    {resource.data?.[0].length === 0 && <p>Nenhuma adoção cadastrada.</p>}
  </section>;
}

function AdopterShare({ invite }: { invite: AdoptionInvite }) {
  const { adoption, token } = invite;
  const url = `${location.origin}/adotante#${token}`;
  const message = `Oi, ${adoption.adopter.name}! Por este link você pode enviar fotos e comprovantes do acompanhamento de ${adoption.dog}: ${url}`;
  return <ShareLink url={url} destination={`https://wa.me/${adoption.adopter.phone}?text=${encodeURIComponent(message)}`}>
    <h2>Convite para {adoption.adopter.name}</h2>
    <p>Compartilhe o link com o adotante de {adoption.dog}. Confira o número: +{adoption.adopter.phone}.</p>
  </ShareLink>;
}

function AdoptionForm({ adopters, contracts, cancel, onCreate }: {
  adopters: Adopter[];
  contracts: Contract[];
  cancel: () => void;
  onCreate: (item: AdoptionInvite) => Promise<void>;
}) {
  const [adopterID, setAdopterID] = useState("");
  const [contractID, setContractID] = useState(contracts[0]?.id ?? "");
  const [doses, setDoses] = useState<number[]>([]);
  const nextDose = useRef(1);
  const action = useAction();
  const contract = contracts.find(item => item.id === contractID);
  function submit(event: FormEvent<HTMLFormElement>) {
    event.preventDefault();
    const data = new FormData(event.currentTarget);
    const input = {
      dog: data.get("dog"), adoptedOn: data.get("adoptedOn"), contractId: contractID, adopterId: adopterID,
      adopterName: String(data.get("adopterName") ?? ""), phone: String(data.get("phone") ?? ""),
      vaccines: doses.map(id => ({ label: data.get(`dose-${id}`), dueOn: data.get(`due-${id}`) })),
    };
    void action.run(async () => { await onCreate(await send<AdoptionInvite>("/api/adoptions", input)); });
  }

  return <form className="card form" onSubmit={submit}>
    <h2>Nova adoção</h2>
    <div className="fields">
      <label>Nome do cão<Input name="dog" maxLength={120} required /></label>
      <label>Data da adoção<input type="date" name="adoptedOn" required /></label>
      <label>Adotante<select value={adopterID} onChange={event => setAdopterID(event.target.value)}>
        <option value="">Cadastrar novo adotante</option>
        {adopters.map(item => <option key={item.id} value={item.id}>{item.name} · +{item.phone}</option>)}
      </select></label>
      {!adopterID && <>
        <label>Nome do adotante<Input name="adopterName" maxLength={120} autoComplete="name" required /></label>
        <label>WhatsApp com país e DDD<Input name="phone" type="tel" placeholder="+55 11 99999-9999" required /></label>
      </>}
      <label>Versão do termo<select required value={contractID} onChange={event => setContractID(event.target.value)}>
        {contracts.map(item => <option key={item.id} value={item.id}>{item.name}</option>)}
      </select></label>
    </div>
    {contract && <p className="muted">{contract.photoCount} pedidos de foto, a cada {contract.photoWeeks} semanas a partir da adoção.</p>}
    <section aria-label="Vacinação">
      <h3>Doses previstas</h3>
      {doses.map((id,index) => <div className="actions dose" key={id}>
        <label>Dose {index + 1}<Input name={`dose-${id}`} placeholder="Ex.: reforço antirrábica" maxLength={120} required /></label>
        <label>Data prevista da dose {index + 1}<input type="date" name={`due-${id}`} required /></label>
        <Button aria-label={`Remover dose ${index + 1}`} onClick={() => setDoses(doses.filter(value => value !== id))}>Remover</Button>
      </div>)}
      <Button disabled={doses.length === 20} onClick={() => { const id = nextDose.current++; setDoses([...doses, id]); }}>Adicionar dose</Button>
    </section>
    <Feedback error={action.error} />
    <div className="actions">
      <Button className="primary" type="submit" disabled={action.busy || !contract}>Salvar e gerar convite</Button>
      <Button disabled={action.busy} onClick={cancel}>Cancelar</Button>
    </div>
  </form>;
}
