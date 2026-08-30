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
} from "@heroui/react";
import { useTestProvider } from "@/hooks/use-providers";
import type { EmailProvider } from "@/types/courier";

export function TestProviderModal({
  isOpen,
  onClose,
  provider,
}: {
  isOpen: boolean;
  onClose: () => void;
  provider?: EmailProvider | null;
}) {
  const test = useTestProvider();
  const [toEmail, setToEmail] = useState("");
  const [error, setError] = useState("");

  useEffect(() => {
    if (isOpen) {
      setToEmail("");
      setError("");
    }
  }, [isOpen]);

  const submit = () => {
    if (!provider) return;
    setError("");
    test.mutate(
      { id: provider.id, body: { to_email: toEmail } },
      {
        onSuccess: onClose,
        onError: (e) => setError(e.message),
      },
    );
  };

  return (
    <Modal isOpen={isOpen} onClose={onClose}>
      <ModalContent>
        <ModalHeader>Test Provider &quot;{provider?.name ?? ""}&quot;</ModalHeader>
        <ModalBody className="flex flex-col gap-3">
          <Input
            label="Test Recipient"
            value={toEmail}
            onValueChange={setToEmail}
            placeholder="you@example.com"
            isRequired
          />
          <div className="text-xs text-default-400">
            A fixed-content connectivity test email will be sent synchronously
            through this provider (no template, no taskd). The attempt is
            recorded in Send Logs with service name &quot;email-provider-test&quot;.
          </div>
          {test.data && (
            <div className="rounded-lg bg-default-50 p-3 text-xs">
              <div>
                Status: <span className="font-medium">{test.data.status}</span>
              </div>
              {test.data.provider_message_id && (
                <div className="mt-1 font-mono text-default-500">
                  message_id: {test.data.provider_message_id}
                </div>
              )}
              <div className="mt-1 font-mono text-default-500">
                log_id: {test.data.log_id}
              </div>
            </div>
          )}
          {error && <div className="text-sm text-danger">{error}</div>}
        </ModalBody>
        <ModalFooter>
          <Button variant="flat" onClick={onClose}>
            Cancel
          </Button>
          <Button color="primary" onClick={submit} isLoading={test.isPending}>
            Send Test
          </Button>
        </ModalFooter>
      </ModalContent>
    </Modal>
  );
}
