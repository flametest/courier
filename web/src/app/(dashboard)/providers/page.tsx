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
import { useDeleteProvider, useProviders } from "@/hooks/use-providers";
import { DataTable, type DataTableColumn } from "@/components/ui/data-table";
import { PageHeader } from "@/components/ui/page-header";
import type { EmailProvider, EmailProviderStatus } from "@/types/courier";
import { ProviderFormModal } from "./provider-form-modal";
import { TestProviderModal } from "./test-modal";

// "all" is a real sentinel value (not "") so the Select always has a selection.
type StatusFilter = EmailProviderStatus | "all";

const STATUS_OPTIONS: { label: string; value: StatusFilter }[] = [
  { label: "All", value: "all" },
  { label: "Active", value: "active" },
  { label: "Inactive", value: "inactive" },
];

const STATUS_COLOR: Record<EmailProviderStatus, "success" | "default"> = {
  active: "success",
  inactive: "default",
};

const PAGE_SIZE_OPTIONS = [10, 20, 50, 100];

export default function ProvidersPage() {
  const [search, setSearch] = useState("");
  const [status, setStatus] = useState<StatusFilter>("all");
  const [page, setPage] = useState(1);
  const [pageSize, setPageSize] = useState(20);
  const [createOpen, setCreateOpen] = useState(false);
  const [editing, setEditing] = useState<EmailProvider | null>(null);
  const [testing, setTesting] = useState<EmailProvider | null>(null);
  const del = useDeleteProvider();

  const { data, isLoading } = useProviders({
    searchKey: search || undefined,
    status: status === "all" ? undefined : status,
    page,
    pageSize,
  });
  const total = data?.total ?? 0;
  const totalPages = Math.max(1, Math.ceil(total / pageSize));

  const columns: DataTableColumn<EmailProvider>[] = [
    { key: "name", label: "Name" },
    {
      key: "provider",
      label: "Type",
      render: (p) => (
        <Chip size="sm" variant="flat" color="primary">
          {p.provider.toUpperCase()}
        </Chip>
      ),
    },
    {
      key: "from_email",
      label: "From",
      render: (p) => (
        <span className="text-xs">
          {p.from_name ? `${p.from_name} <${p.from_email}>` : p.from_email}
        </span>
      ),
    },
    {
      key: "status",
      label: "Status",
      render: (p) => (
        <Chip size="sm" color={STATUS_COLOR[p.status]} variant="flat">
          {p.status}
        </Chip>
      ),
    },
    {
      key: "hourly_quota",
      label: "Quota",
      render: (p) =>
        p.hourly_quota != null ? (
          <span className="font-mono text-xs">{p.hourly_quota}/hr</span>
        ) : (
          <span className="text-xs text-default-400">unlimited</span>
        ),
    },
    {
      key: "updated_at",
      label: "Updated",
      render: (p) => (
        <span className="text-xs">
          {p.updated_at ? new Date(p.updated_at).toLocaleString() : "-"}
        </span>
      ),
    },
    {
      key: "actions",
      label: "Actions",
      render: (p) => (
        <div className="flex items-center gap-1" onClick={(e) => e.stopPropagation()}>
          <Tooltip content="Edit">
            <Button isIconOnly size="sm" variant="light" onPress={() => setEditing(p)}>
              <Icon icon="solar:pen-bold" width={16} />
            </Button>
          </Tooltip>
          <Tooltip content="Test">
            <Button isIconOnly size="sm" variant="light" onPress={() => setTesting(p)}>
              <Icon icon="solar:letter-bold" width={16} />
            </Button>
          </Tooltip>
          <Tooltip content="Delete">
            <Button
              isIconOnly
              size="sm"
              variant="light"
              color="danger"
              isLoading={del.isPending}
              onPress={() => {
                if (window.confirm(`Delete provider "${p.name}"?`)) {
                  del.mutate(p.id);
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
        title="Email Providers"
        description="Outbound email accounts (SES / SMTP). Secrets are write-only."
        action={
          <Button color="primary" onClick={() => setCreateOpen(true)}>
            <Icon icon="solar:add-circle-bold" width={18} /> New Provider
          </Button>
        }
      />

      <ProviderFormModal isOpen={createOpen} onClose={() => setCreateOpen(false)} />
      <ProviderFormModal isOpen={!!editing} onClose={() => setEditing(null)} provider={editing} />
      <TestProviderModal isOpen={!!testing} onClose={() => setTesting(null)} provider={testing} />

      <DataTable
        columns={columns}
        data={data?.records ?? []}
        keyExtractor={(p) => p.id}
        isLoading={isLoading}
        emptyMessage="No providers"
        title={<span className="text-sm font-medium">{total} providers</span>}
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
              className="w-72 shrink-0"
              placeholder="Search name or sender..."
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
