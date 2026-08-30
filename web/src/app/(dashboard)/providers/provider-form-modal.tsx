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
import { useCreateProvider, useEditProvider } from "@/hooks/use-providers";
import type {
  EmailProvider,
  EmailProviderStatus,
  EmailProviderType,
  SaveEmailProviderRequest,
} from "@/types/courier";

const PROVIDER_TYPES: EmailProviderType[] = ["ses", "smtp"];
const STATUSES: EmailProviderStatus[] = ["active", "inactive"];

const CREDENTIALS_HINTS: Record<EmailProviderType, string> = {
  ses: '{"access_key_id":"...","secret_access_key":"...","region":"us-east-1","configuration_set_name":"..."}',
  smtp: '{"host":"127.0.0.1","port":"1025","username":"...","password":"...","encryption":"none|starttls|ssl"}',
};

export function ProviderFormModal({
  isOpen,
  onClose,
  provider,
}: {
  isOpen: boolean;
  onClose: () => void;
  /** When provided the modal edits this provider, otherwise it creates one. */
  provider?: EmailProvider | null;
}) {
  const create = useCreateProvider();
  const edit = useEditProvider();
  const isEdit = !!provider;

  const [name, setName] = useState("");
  const [type, setType] = useState<EmailProviderType>("ses");
  const [fromEmail, setFromEmail] = useState("");
  const [fromName, setFromName] = useState("");
  const [replyTo, setReplyTo] = useState("");
  const [status, setStatus] = useState<EmailProviderStatus>("active");
  const [apiKey, setApiKey] = useState("");
  const [credentialsJson, setCredentialsJson] = useState("");
  const [hourlyQuota, setHourlyQuota] = useState("");
  const [error, setError] = useState("");

  // Reset the form whenever the modal opens. Secrets are write-only and are
  // never echoed back; empty input on edit keeps the stored values.
  useEffect(() => {
    if (!isOpen) return;
    setError("");
    if (provider) {
      setName(provider.name);
      setType(provider.provider);
      setFromEmail(provider.from_email);
      setFromName(provider.from_name ?? "");
      setReplyTo(provider.reply_to ?? "");
      setStatus(provider.status);
      setApiKey("");
      setCredentialsJson("");
      setHourlyQuota(provider.hourly_quota != null ? String(provider.hourly_quota) : "");
    } else {
      setName("");
      setType("ses");
      setFromEmail("");
      setFromName("");
      setReplyTo("");
      setStatus("active");
      setApiKey("");
      setCredentialsJson("");
      setHourlyQuota("");
    }
  }, [isOpen, provider]);

  const submit = () => {
    setError("");
    // Empty = keep current on edit / unlimited on create; 0 explicitly clears.
    let quota: number | undefined;
    if (hourlyQuota.trim()) {
      quota = Number(hourlyQuota);
      if (!Number.isInteger(quota) || quota < 0) {
        setError("Hourly quota must be a non-negative integer (leave empty for unlimited)");
        return;
      }
    }
    let credentials: Record<string, string> | undefined;
    if (credentialsJson.trim()) {
      try {
        const parsed = JSON.parse(credentialsJson);
        if (typeof parsed !== "object" || parsed === null || Array.isArray(parsed)) {
          setError("Credentials JSON must be a JSON object");
          return;
        }
        credentials = Object.fromEntries(
          Object.entries(parsed as Record<string, unknown>).map(([k, v]) => [k, String(v)]),
        );
      } catch {
        setError("Invalid credentials JSON");
        return;
      }
    }
    const base: SaveEmailProviderRequest = {
      name,
      provider: type,
      from_email: fromEmail,
      from_name: fromName || undefined,
      reply_to: replyTo || undefined,
      status,
      api_key: apiKey || undefined,
      credentials,
      hourly_quota: quota,
    };
    if (isEdit && provider) {
      edit.mutate(
        { id: provider.id, body: { ...base, version: provider.version } },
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
    <Modal isOpen={isOpen} onClose={onClose} size="2xl">
      <ModalContent>
        <ModalHeader>{isEdit ? "Edit Email Provider" : "New Email Provider"}</ModalHeader>
        <ModalBody className="flex flex-col gap-3">
          <div className="grid grid-cols-2 gap-3">
            <Input label="Name" value={name} onValueChange={setName} isRequired />
            <Select
              label="Provider Type"
              selectedKeys={[type]}
              onChange={(e) => setType(e.target.value as EmailProviderType)}
            >
              {PROVIDER_TYPES.map((t) => (
                <SelectItem key={t}>{t.toUpperCase()}</SelectItem>
              ))}
            </Select>
          </div>
          <div className="grid grid-cols-2 gap-3">
            <Input
              label="From Email"
              value={fromEmail}
              onValueChange={setFromEmail}
              placeholder="noreply@example.com"
              isRequired
            />
            <Input
              label="From Name"
              value={fromName}
              onValueChange={setFromName}
              placeholder="Optional"
            />
          </div>
          <div className="grid grid-cols-2 gap-3">
            <Input
              label="Reply-To"
              value={replyTo}
              onValueChange={setReplyTo}
              placeholder="Optional"
            />
            <Select
              label="Status"
              selectedKeys={[status]}
              onChange={(e) => setStatus(e.target.value as EmailProviderStatus)}
            >
              {STATUSES.map((s) => (
                <SelectItem key={s}>{s}</SelectItem>
              ))}
            </Select>
          </div>
          <div className="grid grid-cols-2 gap-3">
            <Input
              label="Hourly Quota"
              value={hourlyQuota}
              onValueChange={setHourlyQuota}
              placeholder="Unlimited (0 clears on edit)"
              type="number"
              description="Max recipients (to + cc + bcc) per rolling hour."
            />
            <Input
              label="API Key"
              value={apiKey}
              onValueChange={setApiKey}
              placeholder="Optional; leave empty to keep"
              type="password"
            />
          </div>
          <Textarea
            label="Credentials JSON"
            value={credentialsJson}
            onValueChange={setCredentialsJson}
            placeholder={CREDENTIALS_HINTS[type]}
            description="Write-only: leave empty on edit to keep stored credentials."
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
