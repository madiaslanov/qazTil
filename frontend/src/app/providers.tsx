"use client";

import { useEffect } from "react";
import { QueryClient, QueryClientProvider } from "@tanstack/react-query";

import { useLearnerStore } from "@/entities/learner";
import { getSessionToken, useSessionStore } from "@/entities/session";
import { configureAuth } from "@/shared/api";
import { ServerWake } from "@/widgets/server-wake";

function makeQueryClient() {
  return new QueryClient({
    defaultOptions: {
      queries: {
        // Словарь и категории меняются редко: держим ответ свежим минуту,
        // чтобы переходы между экранами не дёргали Go лишний раз.
        staleTime: 60_000,
        gcTime: 5 * 60_000,
        retry: 1,
        refetchOnWindowFocus: false,
      },
    },
  });
}

let browserQueryClient: QueryClient | undefined;

function getQueryClient() {
  if (typeof window === "undefined") {
    return makeQueryClient();
  }
  browserQueryClient ??= makeQueryClient();
  return browserQueryClient;
}

// Подключаем до первого рендера: дочерние запросы стартуют раньше эффектов провайдера.
configureAuth({
  getToken: getSessionToken,
  onUnauthorized: () => {
    useSessionStore.getState().clear();
    // Данные истёкшей сессии не должны достаться следующему входу.
    getQueryClient().clear();
  },
});

export function Providers({ children }: { children: React.ReactNode }) {
  const queryClient = getQueryClient();

  // persist поднимаем вручную, чтобы разметка сервера и клиента совпадала.
  useEffect(() => {
    void useLearnerStore.persist.rehydrate();
    void useSessionStore.persist.rehydrate();
  }, []);

  return (
    <QueryClientProvider client={queryClient}>
      {children}
      <ServerWake />
    </QueryClientProvider>
  );
}
