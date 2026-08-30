"use client";

import { useMemo, useState } from "react";
import {
  Button,
  Chip,
  Input,
  Pagination,
  Select,
  SelectItem,
  Tooltip,
} from "@heroui/react";
import { useLogs } from "@/hooks/use-logs";
import { useTemplates } from "@/hooks/use-templates";
import { DataTable, type DataTableColumn } from "@/components/ui/data-table";
import { PageHeader } from "@/components/ui/page-header";
import type { EmailLog, NotificationStatus } from "@/types/courier";
import { LogDetailModal } from "./log-detail-modal";

type StatusFilter = NotificationStatus | "all";
type TemplateFilter = string; // template id or "all"

const STATUS_OPTIONS: { label: string; value: StatusFilter }[] = [
  { label: "All Statuses", value: "all" },
  { label: "Success", value: "success" },
  { label: "Fail", value: "fail" },
  { label: "Init", value: "init" },
];

const STATUS_COLOR: Record<NotificationStatus, "success" | "danger" | "warning"> = {
  success: "success",
  fail: "danger",
  init: "warning",
};

const TIME_PRESETS = [
  { key: "1h", label: "1H" },
  { key: "today", label: "Today" },
  { key: "custom", label: "Custom" },
] as const;

type TimePreset = (typeof TIME_PRESETS)[number]["key"];

function getPresetTimeRange(preset: "1h" | "today"): { start: Date; end: Date } {
  const now = new Date();
  switch (preset) {
    case "1h":
      return { start: new Date(now.getTime() - 60 * 60 * 1000), end: now };
    case "today": {
      const start = new Date(now);
      start.setHours(0, 0, 0, 0);
      return { start, end: now };
    }
  }
}

const PAGE_SIZE_OPTIONS = [10, 20, 50, 100];

export default function LogsPage() {
  const [search, setSearch] = useState("");
  const [status, setStatus] = useState<StatusFilter>("all");
  const [templateId, setTemplateId] = useState<TemplateFilter>("all");
  const [timePreset, setTimePreset] = useState<TimePreset | "">("");
  const [customStart, setCustomStart] = useState("");
  const [customEnd, setCustomEnd] = useState("");
  const [page, setPage] = useState(1);
  const [pageSize, setPageSize] = useState(20);
  const [detail, setDetail] = useState<EmailLog | null>(null);

  // Memoized so from/to stay stable between renders — new Date() in the preset
  // helpers would otherwise change every render and make the react-query
  // queryKey churn (infinite refetch).
  const { fromRfc, toRfc } = useMemo(() => {
    if (timePreset === "1h" || timePreset === "today") {
      const { start, end } = getPresetTimeRange(timePreset);
      return { fromRfc: start.toISOString(), toRfc: end.toISOString() };
    }
    if (timePreset === "custom") {
      return {
        fromRfc: customStart ? new Date(customStart).toISOString() : undefined,
        toRfc: customEnd ? new Date(customEnd).toISOString() : undefined,
      };
    }
    return { fromRfc: undefined, toRfc: undefined };
  }, [timePreset, customStart, customEnd]);

  const { data, isLoading } = useLogs({
    searchKey: search || undefined,
    status: status === "all" ? undefined : status,
    templateId: templateId === "all" ? undefined : templateId,
    createdFrom: fromRfc,
    createdTo: toRfc,
    page,
    pageSize,
  });
  // Template options for the filter dropdown.
  const { data: templatesData } = useTemplates({ page: 1, pageSize: 100 });
  const total = data?.total ?? 0;
  const totalPages = Math.max(1, Math.ceil(total / pageSize));

  const columns: DataTableColumn<EmailLog>[] = [
    {
      key: "status",
      label: "Status",
      render: (l) => (
        <Chip size="sm" color={STATUS_COLOR[l.status]} variant="flat">
          {l.status}
        </Chip>
      ),
    },
    {
      key: "template_name",
      label: "Template",
      render: (l) => <span className="text-xs">{l.template_name || "-"}</span>,
    },
    {
      key: "provider_name",
      label: "Provider",
      render: (l) => <span className="text-xs">{l.provider_name || "-"}</span>,
    },
    {
      key: "to_emails",
      label: "Recipients",
      render: (l) => (
        <span className="text-xs">{l.to_emails?.join(", ") || "-"}</span>
      ),
    },
    {
      key: "subject",
      label: "Subject",
      render: (l) => (
        <span className="max-w-56 truncate text-xs">{l.subject || "-"}</span>
      ),
    },
    {
      key: "service_name",
      label: "Service",
      render: (l) => <span className="text-xs">{l.service_name || "-"}</span>,
    },
    {
      key: "error_message",
      label: "Error",
      render: (l) =>
        l.error_message ? (
          <Tooltip content={`${l.error_code}: ${l.error_message}`}>
            <span className="max-w-40 truncate text-xs text-danger">
              {l.error_message}
            </span>
          </Tooltip>
        ) : (
          <span className="text-xs text-default-300">-</span>
        ),
    },
    {
      key: "created_at",
      label: "Time",
      render: (l) => (
        <span className="text-xs">
          {l.created_at ? new Date(l.created_at).toLocaleString() : "-"}
        </span>
      ),
    },
  ];

  return (
    <div className="flex flex-col gap-4 p-6">
      <PageHeader
        title="Send Logs"
        description="One row per send attempt. Rows stuck in init are queued on taskd; content is cleared after delivery."
      />

      <LogDetailModal isOpen={!!detail} onClose={() => setDetail(null)} logId={detail?.id ?? ""} />

      <DataTable
        columns={columns}
        data={data?.records ?? []}
        keyExtractor={(l) => l.id}
        isLoading={isLoading}
        emptyMessage="No logs"
        onRowClick={(l) => setDetail(l)}
        title={<span className="text-sm font-medium">{total} logs</span>}
        headerAction={
          <div className="flex flex-nowrap items-center gap-2">
            <div className="flex shrink-0 gap-1">
              {TIME_PRESETS.map((preset) => (
                <button
                  key={preset.key}
                  className={`h-8 rounded-lg px-3 text-xs ${
                    timePreset === preset.key
                      ? "bg-primary text-white"
                      : "bg-default-100 text-default-600 hover:bg-default-200"
                  }`}
                  onClick={() => {
                    setTimePreset(timePreset === preset.key ? "" : preset.key);
                    setPage(1);
                  }}
                >
                  {preset.label}
                </button>
              ))}
            </div>
            {timePreset === "custom" && (
              <>
                <input
                  type="datetime-local"
                  className="h-8 rounded-lg border border-default-200 bg-default-100 px-2 text-xs outline-none focus:border-primary"
                  value={customStart}
                  onChange={(e) => {
                    setCustomStart(e.target.value);
                    setPage(1);
                  }}
                />
                <span className="text-xs text-default-400">-</span>
                <input
                  type="datetime-local"
                  className="h-8 rounded-lg border border-default-200 bg-default-100 px-2 text-xs outline-none focus:border-primary"
                  value={customEnd}
                  onChange={(e) => {
                    setCustomEnd(e.target.value);
                    setPage(1);
                  }}
                />
              </>
            )}
            <Select
              className="max-w-[130px] shrink-0"
              size="sm"
              aria-label="Filter by status"
              selectedKeys={[status]}
              onChange={(e) => {
                setStatus(e.target.value as StatusFilter);
                setPage(1);
              }}
            >
              {STATUS_OPTIONS.map((o) => (
                <SelectItem key={o.value}>{o.label}</SelectItem>
              ))}
            </Select>
            <Select
              className="max-w-[160px] shrink-0"
              size="sm"
              aria-label="Filter by template"
              selectedKeys={[templateId]}
              onChange={(e) => {
                setTemplateId(e.target.value);
                setPage(1);
              }}
            >
              {[{ id: "all", name: "All Templates" }, ...(templatesData?.records ?? [])].map(
                (t) => (
                  <SelectItem key={t.id}>{t.name}</SelectItem>
                ),
              )}
            </Select>
            <Input
              className="w-64 shrink-0"
              placeholder="Search recipients/subject/template..."
              size="sm"
              value={search}
              onValueChange={(v) => {
                setSearch(v);
                setPage(1);
              }}
            />
          </div>
        }
        footer={
          <div className="flex items-center justify-between px-4 py-2">
            <div className="flex items-center gap-2 text-xs text-default-500">
              <Select
                size="sm"
                className="w-20"
                aria-label="Page size"
                selectedKeys={[String(pageSize)]}
                onSelectionChange={(keys) => {
                  const val = Number(Array.from(keys)[0]);
                  if (val) {
                    setPageSize(val);
                    setPage(1);
                  }
                }}
              >
                {PAGE_SIZE_OPTIONS.map((size) => (
                  <SelectItem key={String(size)}>{String(size)}</SelectItem>
                ))}
              </Select>
              <span>per page</span>
              <span className="text-default-400">|</span>
              <span>
                Page {page} of {totalPages}
              </span>
            </div>
            {totalPages > 1 && (
              <Pagination
                size="sm"
                total={totalPages}
                page={page}
                onChange={setPage}
                showControls
              />
            )}
          </div>
        }
      />
    </div>
  );
}
