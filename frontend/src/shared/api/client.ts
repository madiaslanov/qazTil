import { API_URL } from "@/shared/config/env";

import { trackRequest } from "./server-status";

export class ApiError extends Error {
  constructor(
    message: string,
    readonly status: number,
  ) {
    super(message);
    this.name = "ApiError";
  }
}

type AuthBridge = {
  getToken: () => string | null;
  onUnauthorized: () => void;
};

/**
 * shared не знает про сессию: токен и реакцию на 401
 * подключает слой app через configureAuth.
 */
let auth: AuthBridge = {
  getToken: () => null,
  onUnauthorized: () => {},
};

export function configureAuth(bridge: AuthBridge) {
  auth = bridge;
}

/** Единственная точка запросов к Go API: JSON туда, JSON обратно. */
export async function request<T>(path: string, init?: RequestInit): Promise<T> {
  const response = await send(path, init);
  if (response.status === 204) {
    return undefined as T;
  }
  return (await response.json()) as T;
}

/** Бинарный ответ (аудио озвучки) с тем же токеном и разбором ошибок. */
export async function requestBlob(path: string, init?: RequestInit): Promise<Blob> {
  const response = await send(path, init);
  return response.blob();
}

async function send(path: string, init?: RequestInit): Promise<Response> {
  const token = auth.getToken();
  const headers = new Headers(init?.headers);
  if (init?.body) headers.set("Content-Type", "application/json");
  if (token) headers.set("Authorization", `Bearer ${token}`);

  let response: Response;
  try {
    response = await trackRequest(
      fetch(`${API_URL}${path}`, {
        ...init,
        headers,
        cache: "no-store",
      }),
    );
  } catch {
    throw new ApiError(
      typeof navigator !== "undefined" && !navigator.onLine
        ? "Нет интернета — проверь подключение"
        : "Сервер не отвечает — попробуй ещё раз",
      0,
    );
  }

  if (!response.ok) {
    // 401 без токена — это неверный пароль при входе, а не протухшая сессия.
    if (response.status === 401 && token) {
      auth.onUnauthorized();
    }
    const body = await response.json().catch(() => null);
    const message =
      body && typeof body.error === "string" ? body.error : "ошибка запроса";
    throw new ApiError(message, response.status);
  }
  return response;
}
