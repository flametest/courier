"use client";

import { useQuery } from "@tanstack/react-query";
import { courierApi } from "@/lib/courier-api";
import type {
  EmailProvider,
  EmailProviderStatus,
  EmailTemplate,
  EmailTemplateStatus,
} from "@/types/courier";

const OPTION_PAGE_SIZE = 100;
// Dropdowns need every active row, not just the first page. Fetching is
// capped at MAX_PAGES so a runaway dataset cannot hang the query forever —
// beyond the cap the dropdown shows what loaded (the list pages still page
// properly).
const MAX_PAGES = 5;

/**
 * Fetches all active templates for dropdown options (up to
 * OPTION_PAGE_SIZE * MAX_PAGES rows), following the total count across pages.
 */
export function useTemplateOptions(status: EmailTemplateStatus = "active") {
  return useQuery({
    queryKey: ["template-options", status],
    queryFn: async (): Promise<EmailTemplate[]> => {
      const all: EmailTemplate[] = [];
      for (let page = 1; page <= MAX_PAGES; page++) {
        const res = await courierApi.listTemplates({
          page,
          page_size: OPTION_PAGE_SIZE,
          status,
        });
        all.push(...res.records);
        if (all.length >= res.total || res.records.length === 0) break;
      }
      return all;
    },
  });
}

/** Same as useTemplateOptions, for providers. */
export function useProviderOptions(status: EmailProviderStatus = "active") {
  return useQuery({
    queryKey: ["provider-options", status],
    queryFn: async (): Promise<EmailProvider[]> => {
      const all: EmailProvider[] = [];
      for (let page = 1; page <= MAX_PAGES; page++) {
        const res = await courierApi.listProviders({
          page,
          page_size: OPTION_PAGE_SIZE,
          status,
        });
        all.push(...res.records);
        if (all.length >= res.total || res.records.length === 0) break;
      }
      return all;
    },
  });
}
