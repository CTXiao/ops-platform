import type { Capability, Execution, ExecutionEvent } from "../types";

export interface ExecutionSubscription {
  close: () => void;
}

export async function fetchCapabilities(): Promise<Capability[]> {
  const response = await fetch("/api/v1/capabilities");
  if (!response.ok) {
    throw new Error(`capabilities: ${response.status}`);
  }
  const payload = (await response.json()) as { items: Capability[] };
  return payload.items;
}

export async function createExecution(type: string, title: string): Promise<Execution> {
  const response = await fetch("/api/v1/executions", {
    method: "POST",
    headers: { "Content-Type": "application/json" },
    body: JSON.stringify({ type, title })
  });
  if (!response.ok) {
    throw new Error(`create execution: ${response.status}`);
  }
  return (await response.json()) as Execution;
}

export async function fetchExecution(id: string): Promise<Execution> {
  const response = await fetch(`/api/v1/executions/${encodeURIComponent(id)}`);
  if (!response.ok) {
    throw new Error(`execution: ${response.status}`);
  }
  return (await response.json()) as Execution;
}

export function subscribeExecution(
  id: string,
  onEvent: (event: ExecutionEvent) => void,
  onSnapshot: (execution: Execution) => void
): ExecutionSubscription {
  const source = new EventSource(`/api/v1/executions/${encodeURIComponent(id)}/events`);
  let pollTimer: number | undefined;
  let closed = false;

  const poll = async () => {
    if (closed) {
      return;
    }
    try {
      onSnapshot(await fetchExecution(id));
    } catch {
      // Keep polling; the next tick may succeed after a transient outage.
    }
  };

  const stopPolling = () => {
    if (pollTimer !== undefined) {
      window.clearInterval(pollTimer);
      pollTimer = undefined;
    }
  };

  const startPolling = () => {
    if (closed || pollTimer !== undefined) {
      return;
    }
    void poll();
    pollTimer = window.setInterval(poll, 2000);
  };

  const handle = (event: Event) => {
    const message = event as MessageEvent;
    try {
      onEvent(JSON.parse(message.data) as ExecutionEvent);
    } catch {
      // Ignore malformed progress frames; the next refresh reconciles state.
    }
  };

  source.addEventListener("execution", handle);
  source.addEventListener("progress", handle);
  source.addEventListener("message", handle);
  source.onopen = () => stopPolling();
  source.onerror = () => startPolling();

  return {
    close: () => {
      closed = true;
      stopPolling();
      source.close();
    }
  };
}
