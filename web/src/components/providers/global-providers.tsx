"use client";

import { HeroUIProvider } from "@heroui/react";
import { QueryClient, QueryClientProvider } from "@tanstack/react-query";
import { useState } from "react";

// No auth provider: courier is a trusted internal service (the backend has no
// authentication either). Add one here if/when auth is introduced.
export default function GlobalProviders({
  children,
}: Readonly<{ children: React.ReactNode }>) {
  // One client per app lifetime; creating it inline would build a new cache on
  // every render of this component.
  const [queryClient] = useState(
    () =>
      new QueryClient({
        defaultOptions: {
          queries: { retry: 1, refetchOnWindowFocus: false },
        },
      }),
  );

  return (
    <HeroUIProvider>
      <QueryClientProvider client={queryClient}>{children}</QueryClientProvider>
    </HeroUIProvider>
  );
}
