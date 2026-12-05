export type Role = "admin" | "collaborator";
export type TaskStatus = "pending" | "review" | "approved";

export interface Identity {
  signedIn: boolean;
  email?: string;
  role?: Role | "";
  localLogin: boolean;
}
export interface Adopter {
  id: string;
  name: string;
  phone: string;
}
export interface Adoption {
  id: string;
  dog: string;
  adopter: Adopter;
  adoptedOn: string;
  contractId: string;
  inviteStatus: "active" | "revoked" | "expired" | "none";
}
export interface Contract {
  id: string;
  name: string;
  photoWeeks: number;
  photoCount: number;
}
export interface Task {
  id: string;
  adoptionId?: string;
  dog?: string;
  kind: "photo" | "vaccine";
  label: string;
  dueOn: string;
  status: TaskStatus;
  reason?: string;
}
export interface Evidence {
  id: string;
  name: string;
  status: "submitted" | "approved" | "rejected";
  reason?: string;
}
export interface TaskDetail extends Task {
  evidence: Evidence[];
}
export interface Invitation {
  id: string;
  email: string;
  role: Role;
  expiresAt: string;
  status: "pending" | "accepted" | "revoked" | "expired";
}
export interface TeamData {
  members: { email: string; role: Role }[];
  invitations: Invitation[];
}
export interface PortalData {
  dog: string;
  tasks: Task[];
}

export async function request<T>(path: string, options: RequestInit = {}): Promise<T> {
  const response = await fetch(path, options);
  if (!response.ok) {
    const details = await response.json().catch(() => null);
    throw new Error(details?.error ?? "Não foi possível concluir a solicitação.");
  }
  if (response.status === 204) return undefined as T;
  return response.json() as Promise<T>;
}

export function send<T>(path: string, body?: object): Promise<T> {
  return request<T>(path, {
    method: "POST",
    ...(body && { headers: { "Content-Type": "application/json" }, body: JSON.stringify(body) }),
  });
}

export const getIdentity = () => request<Identity>("/api/me");
export const getTasks = () => request<Task[]>("/api/tasks");
export const getTeam = () => request<TeamData>("/api/team");

export const statusLabels: Record<TaskStatus, string> = {
  pending: "Aguardando envio",
  review: "Para revisar",
  approved: "Aprovada",
};

export function formatDay(day: string) {
  return new Intl.DateTimeFormat("pt-BR", { dateStyle: "medium", timeZone: "UTC" })
    .format(new Date(day + "T00:00:00Z"));
}

export function today() {
  const now = new Date();
  return new Date(now.getTime() - now.getTimezoneOffset() * 60000).toISOString().slice(0, 10);
}

export function daysUntil(day: string) {
  return Math.round((Date.parse(day + "T00:00:00Z") - Date.parse(today() + "T00:00:00Z")) / 86400000);
}

export const isLate = (task: Task) => task.status === "pending" && daysUntil(task.dueOn) < 0;

export function relativeDue(task: Task) {
  const days = daysUntil(task.dueOn);
  if (task.status !== "pending" || days > 14) return formatDay(task.dueOn);
  if (days < -1) return `venceu há ${-days} dias`;
  if (days === -1) return "venceu ontem";
  if (days === 0) return "vence hoje";
  if (days === 1) return "vence amanhã";
  return `vence em ${days} dias`;
}
