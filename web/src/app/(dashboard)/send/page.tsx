"use client";

import { useState } from "react";
import {
  Button,
  Card,
  CardBody,
  Chip,
  Input,
  Select,
  SelectItem,
  Textarea,
} from "@heroui/react";
import { useSendEmail } from "@/hooks/use-send";
import { useProviders } from "@/hooks/use-providers";
import { useTemplates } from "@/hooks/use-templates";
import type { EmailContentType } from "@/types/courier";
import { PageHeader } from "@/components/ui/page-header";

const CONTENT_TYPES: EmailContentType[] = ["html", "text"];

function parseEmails(text: string): string[] {
  return text
    .split(/[\n,;]/)
    .map((s) => s.trim())
    .filter(Boolean);
}

export default function SendPage() {
  const send = useSendEmail();
  const [templateId, setTemplateId] = useState("");
  const [providerId, setProviderId] = useState("");
  const [toEmails, setToEmails] = useState("");
  const [ccEmails, setCcEmails] = useState("");
  const [bccEmails, setBccEmails] = useState("");
  const [paramsJson, setParamsJson] = useState("");
  const [contentType, setContentType] = useState<EmailContentType>("html");
  const [serviceName, setServiceName] = useState("");
  const [error, setError] = useState("");

  // Only active templates can be sent; only active providers are eligible.
  const { data: templatesData } = useTemplates({
    status: "active",
    page: 1,
    pageSize: 100,
  });
  const { data: providersData } = useProviders({
    status: "active",
    page: 1,
    pageSize: 100,
  });

  const submit = () => {
    setError("");
    const to = parseEmails(toEmails);
    if (to.length === 0) {
      setError("Please enter at least one recipient");
      return;
    }
    let params: Record<string, unknown> | undefined;
    if (paramsJson.trim()) {
      try {
        params = JSON.parse(paramsJson) as Record<string, unknown>;
      } catch {
        setError("Invalid params JSON");
        return;
      }
    }
    send.mutate(
      {
        template_id: templateId,
        provider_id: providerId || undefined,
        to_emails: to,
        cc_emails: parseEmails(ccEmails),
        bcc_emails: parseEmails(bccEmails),
        params,
        content_type: contentType,
        service_name: serviceName || undefined,
      },
      { onError: (e) => setError(e.message) },
    );
  };

  const result = send.data;

  return (
    <div className="flex flex-col gap-4 p-6">
      <PageHeader
        title="Test Send"
        description="Pick an active template, fill in recipients and render params, and send a real email (async via taskd)."
      />

      <Card className="max-w-3xl">
        <CardBody className="flex flex-col gap-3">
          <div className="grid grid-cols-2 gap-3">
            <Select
              label="Template (active only)"
              selectedKeys={templateId ? [templateId] : []}
              onChange={(e) => setTemplateId(e.target.value)}
              isRequired
            >
              {(templatesData?.records ?? []).map((t) => (
                <SelectItem key={t.id}>{t.name}</SelectItem>
              ))}
            </Select>
            <Select
              label="Provider (optional; random active one if empty)"
              selectedKeys={providerId ? [providerId] : []}
              onChange={(e) => setProviderId(e.target.value)}
            >
              {(providersData?.records ?? []).map((p) => (
                <SelectItem key={p.id}>{p.name}</SelectItem>
              ))}
            </Select>
          </div>
          <Textarea
            label="Recipients (comma/newline separated)"
            value={toEmails}
            onValueChange={setToEmails}
            placeholder="alice@example.com, bob@example.com"
            isRequired
          />
          <div className="grid grid-cols-2 gap-3">
            <Textarea
              label="CC (optional)"
              value={ccEmails}
              onValueChange={setCcEmails}
              placeholder="cc@example.com"
            />
            <Textarea
              label="BCC (optional)"
              value={bccEmails}
              onValueChange={setBccEmails}
              placeholder="bcc@example.com"
            />
          </div>
          <Textarea
            label="Render Params (JSON, optional)"
            value={paramsJson}
            onValueChange={setParamsJson}
            placeholder='{"user":{"name":"Alice"},"message":"Hello"}'
          />
          <div className="grid grid-cols-2 gap-3">
            <Select
              label="Content Type"
              selectedKeys={[contentType]}
              onChange={(e) => setContentType(e.target.value as EmailContentType)}
            >
              {CONTENT_TYPES.map((c) => (
                <SelectItem key={c}>{c.toUpperCase()}</SelectItem>
              ))}
            </Select>
            <Input
              label="Service Name (recorded in logs, optional)"
              value={serviceName}
              onValueChange={setServiceName}
              placeholder="e.g. order-service"
            />
          </div>
          {error && <div className="text-sm text-danger">{error}</div>}
          <div className="flex justify-end">
            <Button
              color="primary"
              onClick={submit}
              isLoading={send.isPending}
              isDisabled={!templateId}
            >
              Send
            </Button>
          </div>
        </CardBody>
      </Card>

      {result && (
        <Card className="max-w-3xl">
          <CardBody className="flex flex-col gap-2">
            <div className="flex items-center gap-2">
              <span className="text-sm text-default-400">Result: </span>
              <Chip
                size="sm"
                color={result.status === "fail" ? "danger" : "warning"}
                variant="flat"
              >
                {result.status}
              </Chip>
              <span className="text-xs text-default-400">
                queued async; check Send Logs for the delivery result
              </span>
            </div>
            <div className="text-sm">
              <span className="text-default-400">Log ID: </span>
              <span className="font-mono text-xs">{result.log_id}</span>
            </div>
            {result.provider_message_id && (
              <div className="text-sm">
                <span className="text-default-400">Provider Message ID: </span>
                <span className="font-mono text-xs">{result.provider_message_id}</span>
              </div>
            )}
          </CardBody>
        </Card>
      )}
    </div>
  );
}
