"use client";

import { useEffect, useState } from "react";
import {
  Button,
  Modal,
  ModalBody,
  ModalContent,
  ModalFooter,
  ModalHeader,
  Textarea,
} from "@heroui/react";
import { usePreviewTemplate } from "@/hooks/use-templates";
import type { EmailTemplate } from "@/types/courier";

export function PreviewTemplateModal({
  isOpen,
  onClose,
  template,
}: {
  isOpen: boolean;
  onClose: () => void;
  template?: EmailTemplate | null;
}) {
  const preview = usePreviewTemplate();
  const [subjectTemplate, setSubjectTemplate] = useState("");
  const [contentTemplate, setContentTemplate] = useState("");
  const [paramsJson, setParamsJson] = useState("");
  const [error, setError] = useState("");

  useEffect(() => {
    if (!isOpen) return;
    setError("");
    setSubjectTemplate(template?.subject_template ?? "");
    setContentTemplate(template?.content_template ?? "");
    setParamsJson("");
  }, [isOpen, template]);

  const submit = () => {
    setError("");
    let params: Record<string, unknown> | undefined;
    if (paramsJson.trim()) {
      try {
        params = JSON.parse(paramsJson) as Record<string, unknown>;
      } catch {
        setError("Invalid params JSON");
        return;
      }
    }
    preview.mutate(
      { subject_template: subjectTemplate, content_template: contentTemplate, params },
      { onError: (e) => setError(e.message) },
    );
  };

  return (
    <Modal isOpen={isOpen} onClose={onClose} size="3xl">
      <ModalContent>
        <ModalHeader>Template Preview &quot;{template?.name ?? ""}&quot;</ModalHeader>
        <ModalBody className="flex flex-col gap-3">
          <Textarea
            label="Subject Template"
            value={subjectTemplate}
            onValueChange={setSubjectTemplate}
            minRows={2}
          />
          <Textarea
            label="Content Template"
            value={contentTemplate}
            onValueChange={setContentTemplate}
            minRows={6}
          />
          <Textarea
            label="Sample Params (JSON)"
            value={paramsJson}
            onValueChange={setParamsJson}
            placeholder='{"user":{"name":"Alice"},"message":"Hello"}'
            minRows={3}
          />
          {error && <div className="text-sm text-danger">{error}</div>}
          {preview.data && (
            <div className="flex flex-col gap-2 rounded-lg border border-default-200 p-3">
              <div className="text-sm">
                <span className="text-default-400">Subject: </span>
                <span className="font-medium">{preview.data.subject}</span>
              </div>
              <div className="text-xs text-default-400">Rendered content:</div>
              <div
                className="max-h-64 overflow-y-auto rounded bg-default-50 p-3 text-sm"
                dangerouslySetInnerHTML={{ __html: preview.data.content }}
              />
            </div>
          )}
        </ModalBody>
        <ModalFooter>
          <Button variant="flat" onClick={onClose}>
            Close
          </Button>
          <Button color="primary" onClick={submit} isLoading={preview.isPending}>
            Render Preview
          </Button>
        </ModalFooter>
      </ModalContent>
    </Modal>
  );
}
