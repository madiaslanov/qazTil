import { requestBlob } from "@/shared/api";

/**
 * Озвучка через Go (/tts → Yandex SpeechKit). Ключ живёт только на сервере,
 * а запрос идёт с токеном, поэтому <audio src> не подходит: качаем blob сами.
 * Готовые ссылки держим в памяти, чтобы повторный клик не ходил в сеть.
 */
const urls = new Map<string, Promise<string>>();
let current: HTMLAudioElement | null = null;

function load(text: string, voice?: string): Promise<string> {
  const key = `${voice ?? ""}\u0000${text}`;
  let url = urls.get(key);
  if (!url) {
    const params = new URLSearchParams({ text });
    if (voice) params.set("voice", voice);
    url = requestBlob(`/tts?${params}`).then((blob) => URL.createObjectURL(blob));
    // Ошибку не кэшируем: следующий клик попробует снова.
    url.catch(() => urls.delete(key));
    urls.set(key, url);
  }
  return url;
}

/**
 * Проигрывает фразу. Без voice звучит голос из профиля, с voice — выбранный
 * (прослушивание в настройках). Предыдущая фраза останавливается.
 */
export async function playSpeech(
  text: string,
  voice?: string,
  onStart?: () => void,
): Promise<void> {
  const url = await load(text, voice);
  current?.pause();
  const audio = new Audio(url);
  current = audio;
  await audio.play();
  onStart?.();
  await new Promise<void>((resolve) => {
    audio.addEventListener("ended", () => resolve(), { once: true });
    audio.addEventListener("pause", () => resolve(), { once: true });
  });
}

/** Сбросить кэш: голос в профиле сменился или вошёл другой ученик. */
export function resetSpeech() {
  current?.pause();
  current = null;
  for (const url of urls.values()) {
    void url.then(URL.revokeObjectURL, () => {});
  }
  urls.clear();
}
