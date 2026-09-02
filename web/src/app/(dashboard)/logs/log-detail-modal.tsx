"use client";

import { Modal, ModalBody, ModalContent, ModalHeader, Chip, Spinner } from "@heroui/react";
import { useLog } from "@/hooks/use-logs";
import type { NotificationStatus } from "@/types/courier";

const STATUS_COLOR: Record<NotificationStatus, "success" | "danger" | "warning"> = {
  success: "success",
  fail: "danger",
  init: "warning",
};

function Field({ label, value }: { label: string; value: React.ReactNode }) {
  return (
    <div className="flex gap-2 text-sm">
      <span className="w-36 shrink-0 text-default-400">{label}</span>
      <span className="min-w-0 break-all">{value || "-"}</span>
    </div>
  );
}

export function LogDetailModal({
  isOpen,
  onClose,
  logId,
}: {
  isOpen: boolean;
  onClose: () => void;
  logId: string;
}) {
  const { data, isLoading } = useLog(isOpen ? logId : "");

  return (
    <Modal isOpen={isOpen} onClose={onClose} size="3xl" scrollBehavior="inside">
      <ModalContent>
        <ModalHeader>Send Log Detail</ModalHeader>
        <ModalBody className="flex flex-col gap-3 pb-6">
          {isLoading || !data ? (
            <div className="flex items-center justify-center py-10">
              <Spinner color="primary" size="sm" />
            </div>
          ) : (
            <>
              <div className="flex items-center gap-2">
                <Chip size="sm" color={STATUS_COLOR[data.status]} variant="flat">
                  {data.status}
                </Chip>
                <span className="font-mono text-xs text-default-400">{data.id}</span>
              </div>
              <div className="flex flex-col gap-1.5">
                <Field label="Template" value={data.template_name} />
                <Field label="Provider" value={data.provider_name} />
                <Field label="From" value={data.from_email ? `${data.from_name} <${data.from_email}>` : ""} />
                <Field label="To" value={data.to_emails?.join(", ")} />
                {data.cc_emails?.length > 0 && <Field label="Cc" value={data.cc_emails.join(", ")} />}
                {data.bcc_emails?.length > 0 && <Field label="Bcc" value={data.bcc_emails.join(", ")} />}
                <Field label="Subject" value={data.subject} />
                <Field label="Content type" value={data.content_type} />
                <Field label="taskd task" value={data.task_id} />
                <Field label="Message ID" value={data.provider_message_id} />
                {data.attempt_count > 0 && (
                  <Field
                    label="Attempts"
                    value={
                      <span>
                        {data.attempt_count}
                        {data.last_error_message && (
                          <span className="text-warning">
                            {" "}
                            (last: {data.last_error_code ? `${data.last_error_code}: ` : ""}
                            {data.last_error_message})
                          </span>
                        )}
                      </span>
                    }
                  />
                )}
                <Field label="Service" value={data.service_name} />
                <Field
                  label="Error"
                  value={
                    data.error_message ? (
                      <span className="text-danger">
                        {data.error_code ? `${data.error_code}: ` : ""}
                        {data.error_message}
                      </span>
                    ) : (
                      ""
                    )
                  }
                />
                <Field label="Created" value={new Date(data.created_at).toLocaleString()} />
              </div>
              {data.content && (
                <div className="flex flex-col gap-1">
                  <div className="text-xs text-default-400">Rendered content:</div>
                  <div
                    className="max-h-80 overflow-y-auto rounded border border-default-200 bg-default-50 p-3 text-sm"
                    dangerouslySetInnerHTML={{ __html: data.content }}
                  />
                </div>
              )}
            </>
          )}
        </ModalBody>
      </ModalContent>
    </Modal>
  );
}
