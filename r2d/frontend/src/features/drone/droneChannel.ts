import type { ChannelStatus, DroneFrame, WireFrame } from "./types";

interface Handlers {
  onFrame: (drones: DroneFrame[], t: number) => void;
  onStatus: (s: ChannelStatus) => void;
}

function resolveWsUrl(): string {
  const fromEnv = import.meta.env.VITE_WS_URL;
  if (typeof fromEnv === "string" && fromEnv.trim().length > 0) {
    return fromEnv.trim();
  }
  const protocol = window.location.protocol === "https:" ? "wss:" : "ws:";
  return `${protocol}//${window.location.host}/ws`;
}

const WS_URL = resolveWsUrl();

export class DroneChannel {
  private handlers: Handlers;
  private ws: WebSocket | null = null;
  private attempt = 0;
  private timer: number | null = null;
  private disposed = false;

  constructor(handlers: Handlers) {
    this.handlers = handlers;
  }

  connect() {
    if (this.disposed) return;
    this.handlers.onStatus("connecting");
    try {
      this.ws = new WebSocket(WS_URL);
    } catch {
      this.scheduleReconnect();
      return;
    }
    this.ws.onopen = () => {
      this.attempt = 0;
      this.handlers.onStatus("open");
    };
    this.ws.onmessage = (e) => this.parse(e.data);
    this.ws.onclose = () => {
      this.handlers.onStatus("closed");
      this.scheduleReconnect();
    };
    this.ws.onerror = () => this.ws?.close();
  }

  dispose() {
    this.disposed = true;
    if (this.timer !== null) window.clearTimeout(this.timer);
    this.ws?.close();
  }

  private scheduleReconnect() {
    if (this.disposed) return;
    const delay = Math.min(10_000, 800 * 2 ** this.attempt++);
    this.timer = window.setTimeout(() => this.connect(), delay);
  }

  private parse(raw: unknown) {
    try {
      const frame = JSON.parse(String(raw)) as WireFrame;
      const now = Date.now();
      const drones: DroneFrame[] = [];
      for (const d of frame.drones ?? []) {
        const tlm = d.telemetry;
        if (!tlm) continue;
        drones.push({
          id: d.id,
          t: frame.t,
          q: tlm.q,
          r: tlm.r,
          x: tlm.x,
          y: tlm.y,
          vx: tlm.vx,
          vy: tlm.vy,
          receivedAt: now
        });
      }
      if (drones.length) this.handlers.onFrame(drones, frame.t);
    } catch {}
  }
}
