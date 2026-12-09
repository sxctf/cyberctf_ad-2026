export interface Axial {
  q: number;
  r: number;
}
export interface WireFrame {
  t: number;
  drones: {
    id: number;
    active?: boolean;
    telemetry?: {
      q: number;
      r: number;
      x: number;
      y: number;
      alt?: number;
      yaw?: number;
      vx: number;
      vy: number;
      mode?: string;
      armed?: boolean;
      reached?: boolean;
      gps_fix?: number;
    };
  }[];
}

export interface DroneFrame {
  id: number;
  t: number;
  q: number;
  r: number;
  x: number;
  y: number;
  vx: number;
  vy: number;
  receivedAt: number;
}

export type ChannelStatus = "connecting" | "open" | "closed";

export interface ScanInfo {
  droneId: number;
  startedAt: number;
}

export type HexVariant = "base" | "olive" | "moss" | "slate" | "rust";

export interface HexEntity {
  id: number;
  q: number;
  r: number;
}
