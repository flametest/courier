"use client";

import { useQuery } from "@tanstack/react-query";
import { courierApi } from "@/lib/courier-api";
import type { ListEmailLogRequest, NotificationStatus } from "@/types/courier";

export function useLogs(params: {
  status?: NotificationStatus;
  templateId?: string;
  createdFrom?: string;
  createdTo?: string;
  searchKey?: string;
  page?: number;
  pageSize?: number;
}) {
  const pageSize = params.pageSize ?? 20;
  const page = params.page ?? 1;
  const body: ListEmailLogRequest = {
    page,
    page_size: pageSize,
    status: params.status,
    template_id: params.templateId,
    created_from: params.createdFrom,
    created_to: params.createdTo,
    search_key: params.searchKey,
  };
  return useQuery({
    queryKey: [
      "logs",
      params.status,
      params.templateId,
      params.createdFrom,
      params.createdTo,
      params.searchKey,
      page,
      pageSize,
    ],
    queryFn: () => courierApi.listLogs(body),
  });
}

export function useLog(id: string) {
  return useQuery({
    queryKey: ["log", id],
    queryFn: () => courierApi.getLog(id),
    enabled: !!id,
  });
}
