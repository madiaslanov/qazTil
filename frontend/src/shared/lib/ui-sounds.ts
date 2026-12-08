/**
 * Короткие сигналы ответа без файлов: два тона через WebAudio.
 * Включаются настройкой «Звуки интерфейса».
 */
let context: AudioContext | null = null;

function tone(frequency: number, start: number, duration: number) {
  if (!context) return;
  const osc = context.createOscillator();
  const gain = context.createGain();
  osc.type = "sine";
  osc.frequency.value = frequency;
  const at = context.currentTime + start;
  gain.gain.setValueAtTime(0.0001, at);
  gain.gain.exponentialRampToValueAtTime(0.18, at + 0.02);
  gain.gain.exponentialRampToValueAtTime(0.0001, at + duration);
  osc.connect(gain).connect(context.destination);
  osc.start(at);
  osc.stop(at + duration + 0.02);
}

export function playAnswerSound(kind: "correct" | "near" | "wrong") {
  if (typeof window === "undefined" || !("AudioContext" in window)) return;
  context ??= new AudioContext();
  if (kind === "wrong") {
    tone(330, 0, 0.16);
    tone(247, 0.14, 0.22);
    return;
  }
  tone(kind === "near" ? 587 : 659, 0, 0.12);
  tone(kind === "near" ? 698 : 880, 0.1, 0.18);
}
