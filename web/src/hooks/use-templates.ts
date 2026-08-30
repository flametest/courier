"use client";

import { useMutation, useQuery, useQueryClient } from "@tanstack/react-query";
import { courierApi } from "@/lib/courier-api";
import type {
  EmailTemplatePreviewRequest,
  EmailTemplateStatus,
  ListEmailTemplateRequest,
  SaveEmailTemplateRequest,
} from "@/types/courier";

export function useTemplates(params: {
  appCode?: string;
  status?: EmailTemplateStatus;
  searchKey?: string;
  page?: number;
  pageSize?: number;
}) {
  const pageSize = params.pageSize ?? 20;
  const page = params.page ?? 1;
  const body: ListEmailTemplateRequest = {
    page,
    page_size: pageSize,
    app_code: params.appCode,
    status: params.status,
    search_key: params.searchKey,
  };
  return useQuery({
    queryKey: [
      "templates",
      params.appCode,
      params.status,
      params.searchKey,
      page,
      pageSize,
    ],
    queryFn: () => courierApi.listTemplates(body),
  });
}

export function useCreateTemplate() {
  const qc = useQueryClient();
  return useMutation({
    mutationFn: (body: SaveEmailTemplateRequest) =>
      courierApi.createTemplate(body),
    onSuccess: () => qc.invalidateQueries({ queryKey: ["templates"] }),
  });
}

export function useEditTemplate() {
  const qc = useQueryClient();
  return useMutation({
    mutationFn: (args: { id: string; body: SaveEmailTemplateRequest & { version: number } }) =>
      courierApi.editTemplate(args.id, args.body),
    onSuccess: (_data, args) => {
      qc.invalidateQueries({ queryKey: ["templates"] });
      qc.invalidateQueries({ queryKey: ["template", args.id] });
    },
  });
}

export function useActivateTemplate() {
  const qc = useQueryClient();
  return useMutation({
    mutationFn: (id: string) => courierApi.activateTemplate(id),
    onSuccess: (_data, id) => {
      qc.invalidateQueries({ queryKey: ["templates"] });
      qc.invalidateQueries({ queryKey: ["template", id] });
    },
  });
}

export function useDeactivateTemplate() {
  const qc = useQueryClient();
  return useMutation({
    mutationFn: (id: string) => courierApi.deactivateTemplate(id),
    onSuccess: (_data, id) => {
      qc.invalidateQueries({ queryKey: ["templates"] });
      qc.invalidateQueries({ queryKey: ["template", id] });
    },
  });
}

export function useDeleteTemplate() {
  const qc = useQueryClient();
  return useMutation({
    mutationFn: (id: string) => courierApi.deleteTemplate(id),
    onSuccess: () => qc.invalidateQueries({ queryKey: ["templates"] }),
  });
}

export function usePreviewTemplate() {
  return useMutation({
    mutationFn: (body: EmailTemplatePreviewRequest) =>
      courierApi.previewTemplate(body),
  });
}
