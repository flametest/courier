"use client";

import { useEffect, useState } from "react";
import {
  Button,
  Input,
  Modal,
  ModalBody,
  ModalContent,
  ModalFooter,
  ModalHeader,
  Select,
  SelectItem,
  Textarea,
} from "@heroui/react";
import { useCreateTemplate, useEditTemplate } from "@/hooks/use-templates";
import type {
  EmailTemplate,
  EmailTemplateType,
} from "@/types/courier";

const TEMPLATE_TYPES: EmailTemplateType[] = ["internal", "external"];

export function TemplateFormModal({
  isOpen,
  onClose,
  template,
}: {
  isOpen: boolean;
  onClose: () => void;
  /** When provided the modal edits this template, otherwise it creates one. */
  template?: EmailTemplate | null;
}) {
  const create = useCreateTemplate();
  const edit = useEditTemplate();
  const isEdit = !!template;

  const [name, setName] = useState("");
  const [description, setDescription] = useState("");
  const [appCode, setAppCode] = useState("default");
  const [templateType, setTemplateType] = useState<EmailTemplateType>("external");
  const [subjectTemplate, setSubjectTemplate] = useState("");
  const [contentTemplate, setContentTemplate] = useState("");
  const [note, setNote] = useState("");
  const [error, setError] = useState("");

  useEffect(() => {
    if (!isOpen) return;
    setError("");
    if (template) {
      setName(template.name);
      setDescription(template.description ?? "");
      setAppCode(template.app_code);
      setTemplateType(template.template_type);
      setSubjectTemplate(template.subject_template);
      setContentTemplate(template.content_template);
      setNote(template.note ?? "");
    } else {
      setName("");
      setDescription("");
      setAppCode("default");
      setTemplateType("external");
      setSubjectTemplate("");
      setContentTemplate("");
      setNote("");
    }
  }, [isOpen, template]);

  const submit = () => {
    setError("");
    const base = {
      name,
      description: description || undefined,
      app_code: appCode || "default",
      subject_template: subjectTemplate,
      content_template: contentTemplate,
      template_type: templateType,
      note: note || undefined,
    };
    if (isEdit && template) {
      edit.mutate(
        { id: template.id, body: { ...base, version: template.version } },
        { onSuccess: onClose, onError: (e) => setError(e.message) },
      );
    } else {
      create.mutate(base, {
        onSuccess: onClose,
        onError: (e) => setError(e.message),
      });
    }
  };

  const pending = create.isPending || edit.isPending;

  return (
    <Modal isOpen={isOpen} onClose={onClose} size="3xl">
      <ModalContent>
        <ModalHeader>{isEdit ? "Edit Email Template" : "New Email Template"}</ModalHeader>
        <ModalBody className="flex flex-col gap-3">
          <div className="grid grid-cols-2 gap-3">
            <Input label="Name" value={name} onValueChange={setName} isRequired />
            <Input
              label="App Code"
              value={appCode}
              onValueChange={setAppCode}
              placeholder="e.g. bos"
              isRequired
            />
          </div>
          <div className="grid grid-cols-2 gap-3">
            <Input
              label="Description"
              value={description}
              onValueChange={setDescription}
              placeholder="Optional"
            />
            <Select
              label="Template Type"
              selectedKeys={[templateType]}
              onChange={(e) => setTemplateType(e.target.value as EmailTemplateType)}
            >
              {TEMPLATE_TYPES.map((t) => (
                <SelectItem key={t}>{t}</SelectItem>
              ))}
            </Select>
          </div>
          <Textarea
            label="Subject Template (Go template)"
            value={subjectTemplate}
            onValueChange={setSubjectTemplate}
            placeholder="Welcome {{ .user.name }}!"
            isRequired
          />
          <Textarea
            label="Content Template (Go template / HTML)"
            value={contentTemplate}
            onValueChange={setContentTemplate}
            placeholder={"<h1>Hello {{ .user.name }}</h1>\n<p>{{ .message }}</p>"}
            minRows={8}
            isRequired
          />
          <Input
            label="Note (internal, not rendered)"
            value={note}
            onValueChange={setNote}
            placeholder="Optional"
          />
          {error && <div className="text-sm text-danger">{error}</div>}
        </ModalBody>
        <ModalFooter>
          <Button variant="flat" onClick={onClose}>
            Cancel
          </Button>
          <Button color="primary" onClick={submit} isLoading={pending}>
            {isEdit ? "Save" : "Create"}
          </Button>
        </ModalFooter>
      </ModalContent>
    </Modal>
  );
}
