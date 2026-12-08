import { requestBlob } from "@/shared/api";

/**
 * Озвучка через Go (/tts → Yandex SpeechKit). Ключ живёт только на сервере,
 * а запрос идёт с токеном, поэтому <audio src> не подходит: качаем blob сами.
 * Готовые ссылки держим в памяти, чтобы повторный клик не ходил в сеть.
 */
export type SpeechOptions = {
  /** Явный голос — прослушивание в настройках. Без него — голос профиля. */
  voice?: string;
  /** 0.75 — медленно (🐢). Без него — скорость из профиля. */
  rate?: number;
};

/**
 * Стоит ли озвучивать: SpeechKit берёт минимум секунду, а одно короткое слово
 * звучит обрезанно и невнятно. Фразы от двух слов или слова от 6 букв.
 * То же правило проверяет сервер.
 */
export function canSpeak(text: string): boolean {
  const trimmed = text.trim();
  if (trimmed.split(/\s+/).length >= 2) return true;
  return (trimmed.match(/\p{L}/gu) ?? []).length >= 6;
}

const urls = new Map<string, Promise<string>>();
let current: HTMLAudioElement | null = null;

function load(text: string, { voice, rate }: SpeechOptions): Promise<string> {
  const key = `${voice ?? ""}\u0000${rate ?? ""}\u0000${text}`;
  let url = urls.get(key);
  if (!url) {
    const params = new URLSearchParams({ text });
    if (voice) params.set("voice", voice);
    if (rate) params.set("rate", String(rate));
    url = requestBlob(`/tts?${params}`).then((blob) => URL.createObjectURL(blob));
    // Ошибку не кэшируем: следующий клик попробует снова.
    url.catch(() => urls.delete(key));
    urls.set(key, url);
  }
  return url;
}

/** Проигрывает фразу; предыдущая останавливается. onStart — когда пошёл звук. */
export async function playSpeech(
  text: string,
  options: SpeechOptions = {},
  onStart?: () => void,
): Promise<void> {
  const url = await load(text, options);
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

/** Остановить то, что звучит сейчас (выход с экрана, новый шаг). */
export function stopSpeech() {
  current?.pause();
  current = null;
}

/** Сбросить кэш: голос или скорость в профиле сменились, вошёл другой ученик. */
export function resetSpeech() {
  stopSpeech();
  for (const url of urls.values()) {
    void url.then(URL.revokeObjectURL, () => {});
  }
  urls.clear();
}
