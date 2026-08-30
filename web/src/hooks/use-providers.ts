"use client";

import { useMutation, useQuery, useQueryClient } from "@tanstack/react-query";
import { courierApi } from "@/lib/courier-api";
import type {
  EmailProviderStatus,
  ListEmailProviderRequest,
  SaveEmailProviderRequest,
  TestEmailProviderRequest,
} from "@/types/courier";

export function useProviders(params: {
  status?: EmailProviderStatus;
  searchKey?: string;
  page?: number;
  pageSize?: number;
}) {
  const pageSize = params.pageSize ?? 20;
  const page = params.page ?? 1;
  const body: ListEmailProviderRequest = {
    page,
    page_size: pageSize,
    status: params.status,
    search_key: params.searchKey,
  };
  return useQuery({
    queryKey: ["providers", params.status, params.searchKey, page, pageSize],
    queryFn: () => courierApi.listProviders(body),
  });
}

export function useCreateProvider() {
  const qc = useQueryClient();
  return useMutation({
    mutationFn: (body: SaveEmailProviderRequest) =>
      courierApi.createProvider(body),
    onSuccess: () => qc.invalidateQueries({ queryKey: ["providers"] }),
  });
}

export function useEditProvider() {
  const qc = useQueryClient();
  return useMutation({
    mutationFn: (args: { id: string; body: SaveEmailProviderRequest & { version: number } }) =>
      courierApi.editProvider(args.id, args.body),
    onSuccess: (_data, args) => {
      qc.invalidateQueries({ queryKey: ["providers"] });
      qc.invalidateQueries({ queryKey: ["provider", args.id] });
    },
  });
}

export function useTestProvider() {
  return useMutation({
    mutationFn: (args: { id: string; body: TestEmailProviderRequest }) =>
      courierApi.testProvider(args.id, args.body),
  });
}

export function useDeleteProvider() {
  const qc = useQueryClient();
  return useMutation({
    mutationFn: (id: string) => courierApi.deleteProvider(id),
    onSuccess: () => qc.invalidateQueries({ queryKey: ["providers"] }),
  });
}
