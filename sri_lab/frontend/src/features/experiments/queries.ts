import { useQuery } from "@tanstack/react-query";
import { experimentsApi } from "./api";
import type { SearchExperimentsPayload } from "./types";

export const experimentsKeys = {
  all: ["experiments"] as const,
  list: () => [...experimentsKeys.all, "list"] as const,

  search: (payload: SearchExperimentsPayload) =>
    [...experimentsKeys.all, "search", payload] as const,

  details: () => [...experimentsKeys.all, "detail"] as const,
  detail: (experimentId: string) =>
    [...experimentsKeys.details(), experimentId] as const,
};

export const useExperiments = () => {
  const query = useQuery({
    queryKey: experimentsKeys.list(),
    queryFn: experimentsApi.getExperiments,
  });

  return {
    experiments: query.data?.experiments ?? [],
    isLoading: query.isLoading,
    isError: query.isError,
    error: query.error,
  };
};

export const useExperiment = (experimentId: string) => {
  const query = useQuery({
    queryKey: experimentsKeys.detail(experimentId),
    queryFn: () => experimentsApi.getExperiment(experimentId),
  });

  return {
    experiment: query.data ?? null,
    isLoading: query.isLoading,
    isError: query.isError,
    error: query.error,
  };
};

export const useSearchExperiments = (
  payload: SearchExperimentsPayload | null,
) => {
  const query = useQuery({
    queryKey: payload
      ? experimentsKeys.search(payload)
      : ["experiments", "search", "empty"],
    queryFn: () => experimentsApi.searchExperiments(payload!),
    enabled: !!payload,
  });

  return {
    experiments: query.data?.experiments ?? [],
    isLoading: query.isLoading,
    isError: query.isError,
    error: query.error,
  };
};
