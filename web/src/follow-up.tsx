import { useCallback, useState, type FormEvent } from "react";
import { Button } from "@ui-sdk/react/button";
import { Textarea } from "@ui-sdk/react/textarea";
import { SegmentedControl, SegmentedControlIndicator, SegmentedControlItem } from "@ui-sdk/react/segmented-control";
import { daysUntil, formatDay, getTasks, isLate, relativeDue, request, send, statusLabels, type PortalData, type Task, type TaskDetail } from "./api";
import { Feedback, KindIcon, PawIcon, PetMark, useAction, useLoad, type Loaded } from "./ui";

type View = "action" | "waiting" | "approved" | "all";
const views: { value: View; label: string }[] = [
  { value: "action", label: "Precisa de ação" },
  { value: "waiting", label: "Aguardando envio" },
  { value: "approved", label: "Aprovadas" },
  { value: "all", label: "Todas" },
];
const byDue = (a: Task, b: Task) => a.dueOn.localeCompare(b.dueOn);

export function FollowUpPage({ agenda, tasks }: { agenda: boolean; tasks: Loaded<Task[]> }) {
  const action = useAction();
  const [detail, setDetail] = useState<TaskDetail>();
  const [month, setMonth] = useState("");
  const [view, setView] = useState<View>("action");
  const adoptionID = new URLSearchParams(location.search).get("adocao");
  const all = (tasks.data ?? []).filter(task => !adoptionID || task.adoptionId === adoptionID).sort(byDue);

  if (detail) return <TaskReview key={detail.id} task={detail} close={() => setDetail(undefined)} reviewed={async () => {
    setDetail(await request<TaskDetail>(`/api/tasks/${detail.id}`));
    tasks.setData(await getTasks());
  }} />;

  const open = (task: Task) => action.run(async () => { setDetail(await request<TaskDetail>(`/api/tasks/${task.id}`)); });
  const late = all.filter(isLate);
  const review = all.filter(task => task.status === "review");
  const soon = all.filter(task => task.status === "pending" && !isLate(task) && daysUntil(task.dueOn) <= 7);
  const waiting = all.filter(task => task.status === "pending");
  const groups: { title: string; tone: string; rows: Task[] }[] = agenda
    ? [{ title: month ? "Vencimentos do mês" : "Todos os vencimentos", tone: "soon", rows: all.filter(task => !month || task.dueOn.startsWith(month)) }]
    : view === "action" ? [
      { title: "Para revisar", tone: "review", rows: review },
      { title: "Atrasadas", tone: "late", rows: late },
      { title: "Vencem nos próximos 7 dias", tone: "soon", rows: soon },
    ] : view === "waiting" ? [{ title: "Aguardando envio", tone: "soon", rows: waiting }]
      : view === "approved" ? [{ title: "Aprovadas", tone: "approved", rows: all.filter(task => task.status === "approved").reverse() }]
        : [{ title: "Todas as pendências", tone: "all", rows: all }];
  const attention = review.length + late.length;

  return <section>
    <header className="section-header">
      <div>
        <h1>{agenda ? "Agenda de prazos" : "Pendências"}</h1>
        {!agenda && tasks.data && <p>{attention === 0
          ? "Nada pede sua atenção agora."
          : `${attention} ${attention === 1 ? "envio precisa" : "envios precisam"} da sua atenção.`}</p>}
      </div>
      <div className="actions">
        {agenda ? <a className="button" href="/">Voltar para pendências</a> : <a className="button" href="/agenda">Abrir agenda</a>}
        <a className="button primary" href="/adocoes">Nova adoção</a>
      </div>
    </header>
    {adoptionID && <p><a href="/">Ver pendências de todas as adoções</a></p>}
    {!agenda && <div className="stats">
      <div className="stat late"><small>Atrasadas</small><b>{late.length}</b></div>
      <div className="stat review"><small>Para revisar</small><b>{review.length}</b></div>
      <div className="stat"><small>Vencem em 7 dias</small><b>{soon.length}</b></div>
      <div className="stat"><small>Aguardando envio</small><b>{waiting.length}</b></div>
    </div>}
    <div className="toolbar">
      {agenda ? <div className="actions filter">
        <label>Mês de vencimento<input type="month" value={month} onChange={event => setMonth(event.target.value)} /></label>
        {month && <Button onClick={() => setMonth("")}>Ver todas as datas</Button>}
      </div> : <SegmentedControl aria-label="Situação" value={view} onValueChange={value => value && setView(value)}>
        <SegmentedControlIndicator />
        {views.map(item => <SegmentedControlItem key={item.value} value={item.value}>{item.label}</SegmentedControlItem>)}
      </SegmentedControl>}
    </div>
    <Feedback error={tasks.error || action.error} />
    {tasks.data && groups.every(group => group.rows.length === 0) && <p className="empty">
      {view === "action" && !agenda ? "Tudo em dia. Nenhum envio atrasado ou para revisar." : "Nenhuma pendência neste filtro."}
    </p>}
    {groups.filter(group => group.rows.length > 0).map(group => <section className="group" key={group.title} aria-label={group.title}>
      <h2 className={`group-title ${group.tone}`}>{group.title} · {group.rows.length}</h2>
      <ul className="records">{group.rows.map(task => <TaskRow key={task.id} task={task} busy={action.busy} open={() => open(task)} />)}</ul>
    </section>)}
  </section>;
}

function TaskRow({ task, busy, open }: { task: Task; busy: boolean; open: () => void }) {
  const late = isLate(task);
  const dog = task.dog ?? "";
  return <li className="task-row">
    <PetMark name={dog} />
    <div className="who">
      <strong>{dog}</strong>
      <span className="kind"><KindIcon kind={task.kind} />{task.label}</span>
    </div>
    <div className="side">
      <span className={late ? "due late" : "due"}>{relativeDue(task)}</span>
      <span className={`status ${late ? "late" : task.status}`}>{late ? "Atrasada" : statusLabels[task.status]}</span>
      <Button className={task.status === "review" ? "primary" : undefined} disabled={busy} onClick={open}
        aria-label={`${task.status === "review" ? "Revisar" : "Abrir"} ${task.label} de ${dog}`}>
        {task.status === "review" ? "Revisar" : "Abrir"}
      </Button>
    </div>
  </li>;
}

function TaskReview({ task, close, reviewed }: { task: TaskDetail; close: () => void; reviewed: () => Promise<void> }) {
  const action = useAction();
  const [reason, setReason] = useState("");
  const details = task.evidence ?? [];
  const evidence = details.find(item => item.status === "submitted");
  function review(decision: "approve" | "resend") {
    if (!evidence) return;
    return action.run(async () => {
      await send(`/api/tasks/${task.id}/review`, { evidenceId: evidence.id, decision, reason });
      await reviewed();
      setReason("");
    });
  }
  return <section>
    <Button onClick={close}>Voltar para a lista</Button>
    <h1>{task.dog}</h1>
    <p>{task.label} · {formatDay(task.dueOn)}</p>
    <span className={`status ${task.status}`}>{statusLabels[task.status]}</span>
    {task.reason && <p className="notice">Motivo do reenvio: {task.reason}</p>}
    <h2>Evidências enviadas</h2>
    {details.length ? <ul className="records">{details.map(item => <li key={item.id}>
      <div><a href={`/api/evidence/${item.id}`}>{item.name}</a>{item.reason && <p>{item.reason}</p>}</div>
      <span className="status">{item.status === "submitted" ? "Recebida" : item.status === "approved" ? "Aprovada" : "Reenvio solicitado"}</span>
    </li>)}</ul> : <p>Nenhum arquivo enviado.</p>}
    {evidence && <div className="card form">
      <label>Motivo para pedir reenvio<Textarea value={reason} onValueChange={setReason} maxLength={1000} rows={3} /></label>
      <div className="actions">
        <Button className="primary" disabled={action.busy} onClick={() => review("approve")}>Aprovar</Button>
        <Button disabled={action.busy || !reason.trim()} onClick={() => review("resend")}>Pedir reenvio</Button>
      </div>
    </div>}
    <Feedback error={action.error} />
  </section>;
}

export function AdopterPortal() {
  const token = location.hash.slice(1);
  const load = useCallback(() => request<PortalData>("/api/portal", {
    headers: { Authorization: `Bearer ${token}` },
  }), [token]);
  const portal = useLoad(load);
  return <main className="main portal">
    <div className="brand"><PawIcon />catioros</div>
    <Feedback error={portal.error} />
    {!portal.data && !portal.error && <p>Carregando acompanhamento…</p>}
    {portal.data && <>
      <h1>Acompanhamento de {portal.data.dog}</h1>
      <p>Envie as fotos e os comprovantes solicitados pelo grupo.</p>
      {portal.data.tasks.map(task => <PortalTask key={task.id} task={task} token={token} onUpload={async () => portal.setData(await load())} />)}
    </>}
  </main>;
}

function PortalTask({ task, token, onUpload }: { task: Task; token: string; onUpload: () => Promise<void> }) {
  const action = useAction();
  function submit(event: FormEvent<HTMLFormElement>) {
    event.preventDefault();
    const form = event.currentTarget;
    const body = new FormData(form);
    void action.run(async () => {
      await request(`/api/portal/tasks/${task.id}/evidence`, {
        method: "POST", body, headers: { Authorization: `Bearer ${token}` },
      });
      form.reset();
      await onUpload();
    });
  }
  return <article className="card portal-task">
    <div className="section-header">
      <div><h2>{task.label}</h2><p>Prazo · {formatDay(task.dueOn)}</p></div>
      <span className={`status ${task.status}`}>{task.status === "review" ? "Envio recebido" : statusLabels[task.status]}</span>
    </div>
    {task.reason && <p className="notice">O grupo pediu um novo envio. {task.reason}</p>}
    {task.status === "pending" && <form className="form" onSubmit={submit}>
      <label>Arquivo para {task.label}<input
        type="file" name="file" required
        accept={task.kind === "photo" ? "image/jpeg,image/png,image/webp" : "image/jpeg,image/png,image/webp,application/pdf"}
      /></label>
      <div><Button className="primary" type="submit" disabled={action.busy}>Enviar ao grupo</Button></div>
    </form>}
    <Feedback error={action.error} />
  </article>;
}
