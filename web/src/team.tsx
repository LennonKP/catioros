import { useState, type FormEvent } from "react";
import { Button } from "@ui-sdk/react/button";
import { Input } from "@ui-sdk/react/input";
import { getTeam, type Invitation, request, send } from "./api";
import { Feedback, ShareLink, useAction, useLoad } from "./ui";

interface TeamInvite {
  invitation: Invitation;
  token: string;
}

const roleLabels = { admin: "Administrador", collaborator: "Colaborador" };
const invitationLabels = { pending: "Aguardando aceite", accepted: "Aceito", revoked: "Revogado", expired: "Expirado" };

export const teamInviteKey = "catioros_team_invite";

export function TeamPage() {
  const resource = useLoad(getTeam);
  const action = useAction();
  const [invite, setInvite] = useState<TeamInvite>();

  function submit(event: FormEvent<HTMLFormElement>) {
    event.preventDefault();
    const form = event.currentTarget;
    const data = new FormData(form);
    void action.run(async () => {
      setInvite(await send<TeamInvite>("/api/team/invitations", { email: data.get("email"), role: data.get("role") }));
      form.reset();
      resource.setData(await getTeam());
    });
  }

  return <section>
    <h1>Equipe</h1>
    <form className="card form" onSubmit={submit}>
      <h2>Convidar colaborador</h2>
      <div className="fields">
        <label>E-mail da conta Google<Input type="email" name="email" maxLength={254} required /></label>
        <label>Papel<select name="role" defaultValue="collaborator">
          <option value="collaborator">Colaborador</option>
          <option value="admin">Administrador</option>
        </select></label>
      </div>
      <Button className="primary" type="submit" disabled={action.busy}>Gerar convite</Button>
    </form>
    <Feedback error={resource.error || action.error} />
    {invite && <ShareLink key={invite.token} url={`${location.origin}/equipe/aceitar#${invite.token}`}>
      <h2>Convite para {invite.invitation.email}</h2>
      <p>Compartilhe o link. Ele vence em sete dias e exige o e-mail convidado.</p>
    </ShareLink>}
    {resource.data && <>
      <h2>Membros</h2>
      <ul className="records">{resource.data.members.map(member => <li key={member.email}>
        <strong>{member.email}</strong><span className="status">{roleLabels[member.role]}</span>
      </li>)}</ul>
      <h2>Convites</h2>
      {resource.data.invitations.length === 0 && <p>Nenhum convite criado.</p>}
      <ul className="records">{resource.data.invitations.map(item => <li key={item.id}>
        <div><strong>{item.email}</strong><p>{roleLabels[item.role]} · {invitationLabels[item.status]}</p></div>
        {item.status === "pending" && <Button disabled={action.busy} onClick={() => action.run(async () => {
          await request(`/api/team/invitations/${item.id}`, { method: "DELETE" });
          if (item.id === invite?.invitation.id) setInvite(undefined);
          resource.setData(await getTeam());
        })}>Revogar</Button>}
      </li>)}</ul>
    </>}
  </section>;
}
