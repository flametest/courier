"use client";

import { useState } from "react";
import {
  Button,
  Chip,
  Input,
  Pagination,
  Select,
  SelectItem,
  Tooltip,
} from "@heroui/react";
import { Icon } from "@iconify/react";
import {
  useActivateTemplate,
  useDeactivateTemplate,
  useDeleteTemplate,
  useTemplates,
} from "@/hooks/use-templates";
import { DataTable, type DataTableColumn } from "@/components/ui/data-table";
import { PageHeader } from "@/components/ui/page-header";
import type { EmailTemplate, EmailTemplateStatus } from "@/types/courier";
import { TemplateFormModal } from "./template-form-modal";
import { PreviewTemplateModal } from "./preview-modal";

type StatusFilter = EmailTemplateStatus | "all";

const STATUS_OPTIONS: { label: string; value: StatusFilter }[] = [
  { label: "All Statuses", value: "all" },
  { label: "Draft", value: "draft" },
  { label: "Active", value: "active" },
  { label: "Inactive", value: "inactive" },
];

const STATUS_COLOR: Record<EmailTemplateStatus, "default" | "success" | "warning"> = {
  draft: "default",
  active: "success",
  inactive: "warning",
};

const PAGE_SIZE_OPTIONS = [10, 20, 50, 100];

export default function TemplatesPage() {
  const [search, setSearch] = useState("");
  const [appCode, setAppCode] = useState("");
  const [status, setStatus] = useState<StatusFilter>("all");
  const [page, setPage] = useState(1);
  const [pageSize, setPageSize] = useState(20);
  const [createOpen, setCreateOpen] = useState(false);
  const [editing, setEditing] = useState<EmailTemplate | null>(null);
  const [previewing, setPreviewing] = useState<EmailTemplate | null>(null);
  const activate = useActivateTemplate();
  const deactivate = useDeactivateTemplate();
  const del = useDeleteTemplate();

  const { data, isLoading } = useTemplates({
    searchKey: search || undefined,
    appCode: appCode || undefined,
    status: status === "all" ? undefined : status,
    page,
    pageSize,
  });
  const total = data?.total ?? 0;
  const totalPages = Math.max(1, Math.ceil(total / pageSize));

  const columns: DataTableColumn<EmailTemplate>[] = [
    { key: "name", label: "Name" },
    {
      key: "app_code",
      label: "App",
      render: (t) => (
        <Chip size="sm" variant="flat">
          {t.app_code}
        </Chip>
      ),
    },
    { key: "template_type", label: "Type" },
    {
      key: "status",
      label: "Status",
      render: (t) => (
        <Chip size="sm" color={STATUS_COLOR[t.status]} variant="flat">
          {t.status}
        </Chip>
      ),
    },
    {
      key: "version",
      label: "Version",
      render: (t) => <span className="font-mono text-xs">{t.version}</span>,
    },
    {
      key: "updated_at",
      label: "Updated",
      render: (t) => (
        <span className="text-xs">
          {t.updated_at ? new Date(t.updated_at).toLocaleString() : "-"}
        </span>
      ),
    },
    {
      key: "actions",
      label: "Actions",
      render: (t) => (
        <div className="flex items-center gap-1" onClick={(e) => e.stopPropagation()}>
          <Tooltip content="Edit">
            <Button isIconOnly size="sm" variant="light" onPress={() => setEditing(t)}>
              <Icon icon="solar:pen-bold" width={16} />
            </Button>
          </Tooltip>
          <Tooltip content="Preview">
            <Button isIconOnly size="sm" variant="light" onPress={() => setPreviewing(t)}>
              <Icon icon="solar:eye-bold" width={16} />
            </Button>
          </Tooltip>
          {t.status === "active" ? (
            <Tooltip content="Deactivate">
              <Button
                isIconOnly
                size="sm"
                variant="light"
                color="warning"
                isLoading={deactivate.isPending}
                onPress={() => deactivate.mutate(t.id)}
              >
                <Icon icon="solar:pause-circle-bold" width={16} />
              </Button>
            </Tooltip>
          ) : (
            <Tooltip content="Activate">
              <Button
                isIconOnly
                size="sm"
                variant="light"
                color="success"
                isLoading={activate.isPending}
                onPress={() => activate.mutate(t.id)}
              >
                <Icon icon="solar:play-circle-bold" width={16} />
              </Button>
            </Tooltip>
          )}
          <Tooltip content="Delete">
            <Button
              isIconOnly
              size="sm"
              variant="light"
              color="danger"
              isLoading={del.isPending}
              onPress={() => {
                if (window.confirm(`Delete template "${t.name}"?`)) {
                  del.mutate(t.id);
                }
              }}
            >
              <Icon icon="solar:trash-bin-trash-bold" width={16} />
            </Button>
          </Tooltip>
        </div>
      ),
    },
  ];

  return (
    <div className="flex flex-col gap-4 p-6">
      <PageHeader
        title="Email Templates"
        description="Go-template sources ({{ .user.name }}); missing variables are a render error."
        action={
          <Button color="primary" onClick={() => setCreateOpen(true)}>
            <Icon icon="solar:add-circle-bold" width={18} /> New Template
          </Button>
        }
      />

      <TemplateFormModal isOpen={createOpen} onClose={() => setCreateOpen(false)} />
      <TemplateFormModal isOpen={!!editing} onClose={() => setEditing(null)} template={editing} />
      <PreviewTemplateModal isOpen={!!previewing} onClose={() => setPreviewing(null)} template={previewing} />

      <DataTable
        columns={columns}
        data={data?.records ?? []}
        keyExtractor={(t) => t.id}
        isLoading={isLoading}
        emptyMessage="No templates"
        title={<span className="text-sm font-medium">{total} templates</span>}
        headerAction={
          <div className="flex flex-nowrap items-center gap-2">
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
            <Input
              className="w-40 shrink-0"
              placeholder="App code"
              size="sm"
              value={appCode}
              onValueChange={(v) => {
                setAppCode(v);
                setPage(1);
              }}
            />
            <Input
              className="w-64 shrink-0"
              placeholder="Search name or description..."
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
