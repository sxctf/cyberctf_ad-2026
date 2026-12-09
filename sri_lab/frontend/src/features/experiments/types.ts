type Measurement = {
  name: string;
  value: number;
  unit: string;
};

export type Experiment = {
  id: string;
  ownerId: string;
  ownerUsername: string;
  title: string;
  labId: string;
  status: string;
  visibility: string;
  tags: string[];
  sampleCount: number;
  summary: string;
  measurements: Measurement[];
  notes: string;
  createdAt: string;
  updatedAt: string;
  labName: string;
};

export type Experiments = {
  experiments: Experiment[];
};

export type NewExperiment = {
  title: string;
  labId: string;
  visibility: string;
  tags: string[];
  sampleCount: number;
  summary: string;
  notes: string;
};

export type ExperimentPatch = {
  status?: string;
  summary?: string;
  addMeasurements?: Measurement[];
};

export type ExperimentFilter = {
  status?: "PLANNED" | "RUNNING" | "COMPLETED" | "FAILED";
  lab_id?: string;
  tag?: string;
  owner?: string;
  title_prefix?: string;
  min_samples?: number;
  visibility?: "PUBLIC" | "PRIVATE";
};

export type SearchExperimentsPayload = {
  filter: ExperimentFilter;
  limit: number;
  offset: number;
};
