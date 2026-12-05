import "@ui-sdk/core/web.css";
import "./style.css";
import { useEffect, useState } from "react";
import { createRoot } from "react-dom/client";
import { Button } from "@ui-sdk/react/button";
import { AdoptionsPage } from "./adoptions";
import { getIdentity, getTasks, isLate, send, type Identity } from "./api";
import { AdopterPortal, FollowUpPage } from "./follow-up";
import { TeamPage, teamInviteKey } from "./team";
import { Feedback, PawIcon, useAction, useLoad } from "./ui";

const path = location.pathname;
const incomingInvite = path === "/equipe/aceitar" ? location.hash.slice(1) : "";

function App() {
  if (path === "/adotante") return <AdopterPortal />;
  return <StaffApp />;
}

function StaffApp() {
  const identity = useLoad(getIdentity);
  const action = useAction();
  const [invite, setInvite] = useState(() => incomingInvite || sessionStorage.getItem(teamInviteKey) || "");
  const tasks = useLoad(getTasks, Boolean(identity.data?.role) && !invite);
  useEffect(() => {
    if (incomingInvite) {
      sessionStorage.setItem(teamInviteKey, incomingInvite);
      history.replaceState(null, "", path);
    }
  }, []);

  const user = identity.data;
  function clearInvite() {
    sessionStorage.removeItem(teamInviteKey);
    setInvite("");
  }
  function logout() {
    return action.run(async () => {
      await send("/auth/logout");
      identity.setData(await getIdentity());
    });
  }

  if (!user || !user.role || invite) {
    return <main className="main portal">
      <div className="brand"><PawIcon />catioros</div>
      <h1>{invite ? "Convite para a equipe" : "Painel do grupo"}</h1>
      <Feedback error={identity.error || action.error} />
      {user && !user.signedIn && <Login user={user} onLocal={() => action.run(async () => {
        await send("/auth/local");
        identity.setData(await getIdentity());
      })} />}
      {user?.signedIn && invite && <>
        <p>Você entrou como {user.email}. Use o e-mail que recebeu o convite.</p>
        <Button className="primary" disabled={action.busy} onClick={() => action.run(async () => {
          await send("/api/team/accept", { token: invite });
          clearInvite();
          location.assign("/");
        })}>Aceitar convite</Button>
      </>}
      {user?.signedIn && !user.role && !invite && <p>Peça a um administrador do grupo um convite para o seu e-mail.</p>}
      <div className="actions">
        {invite && <Button onClick={() => { clearInvite(); location.assign("/"); }}>Dispensar convite</Button>}
        {user?.signedIn && <Button disabled={action.busy} onClick={logout}>Sair</Button>}
      </div>
    </main>;
  }

  const attention = (tasks.data ?? []).filter(task => task.status === "review" || isLate(task)).length;
  const pages = [
    { href: "/", label: "Pendências", count: attention },
    { href: "/agenda", label: "Agenda" },
    { href: "/adocoes", label: "Adoções" },
    ...(user.role === "admin" ? [{ href: "/equipe", label: "Equipe" }] : []),
  ];
  return <>
    <header className="site-header"><div className="header-inner">
      <a className="brand" href="/"><PawIcon />catioros</a>
      <nav aria-label="Painel do grupo">
        {pages.map(page => <a key={page.href} href={page.href} aria-current={path === page.href ? "page" : undefined}>
          {page.label}
          {!!page.count && <span className="count">{page.count}<span className="sr-only"> pedem atenção</span></span>}
        </a>)}
      </nav>
      <div className="user">
        <span className="avatar" title={user.email}>{user.email?.slice(0, 2)}</span>
        <Button className="quiet" onClick={logout} disabled={action.busy}>Sair</Button>
      </div>
    </div></header>
    <main className="main">
      <Feedback error={action.error} />
      {path === "/equipe/aceitar" && <p>Abra o link de convite que o administrador compartilhou.</p>}
      {path === "/equipe" && (user.role === "admin" ? <TeamPage /> : <p>Somente administradores podem gerenciar convites.</p>)}
      {path === "/adocoes" && <AdoptionsPage />}
      {(path === "/" || path === "/agenda") && <FollowUpPage agenda={path === "/agenda"} tasks={tasks} />}
    </main>
  </>;
}

function Login({ user, onLocal }: { user: Identity; onLocal: () => Promise<void> }) {
  return user.localLogin
    ? <Button className="primary" onClick={onLocal}>Entrar no ambiente local</Button>
    : <a className="button primary" href="/auth/login">Entrar com Google</a>;
}

createRoot(document.getElementById("root")!).render(<App />);
