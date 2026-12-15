import type { Capability, Task } from "../types";

export async function fetchCapabilities(): Promise<Capability[]> {
  const response = await fetch("/api/v1/capabilities");
  if (!response.ok) {
    throw new Error(`capabilities: ${response.status}`);
  }
  const payload = (await response.json()) as { items: Capability[] };
  return payload.items;
}

export async function createTask(type: string, title: string): Promise<Task> {
  const response = await fetch("/api/v1/tasks", {
    method: "POST",
    headers: { "Content-Type": "application/json" },
    body: JSON.stringify({ type, title })
  });
  if (!response.ok) {
    throw new Error(`create task: ${response.status}`);
  }
  return (await response.json()) as Task;
}

export function subscribeTask(taskId: string, onEvent: (event: MessageEvent) => void): EventSource {
  const source = new EventSource(`/api/v1/tasks/${encodeURIComponent(taskId)}/events`);
  source.addEventListener("task", onEvent);
  return source;
}
