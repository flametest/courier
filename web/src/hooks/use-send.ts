"use client";

import { useMutation } from "@tanstack/react-query";
import { courierApi } from "@/lib/courier-api";
import type { SendEmailRequest } from "@/types/courier";

export function useSendEmail() {
  return useMutation({
    mutationFn: (body: SendEmailRequest) => courierApi.sendEmail(body),
  });
}
