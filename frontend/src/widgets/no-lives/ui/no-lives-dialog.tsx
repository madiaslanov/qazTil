"use client";

import Link from "next/link";
import { Clock3, HeartCrack, RotateCcw } from "lucide-react";

import { formatCountdown, useLives } from "@/entities/learner";
import { Button, Modal } from "@/shared/ui";

/** «Жизни закончились»: таймер до новой жизни и выход на путь. */
export function NoLivesDialog({
  open,
  onClose,
}: {
  open: boolean;
  onClose: () => void;
}) {
  const { msToNextLife } = useLives();

  return (
    <Modal
      open={open}
      onOpenChange={(next) => !next && onClose()}
      title="Жизни закончились"
    >
      <span className="flex size-29 items-center justify-center rounded-full bg-danger-soft">
        <HeartCrack className="size-15.5 text-danger" strokeWidth={1.5} />
      </span>

      <div className="flex flex-col gap-2 text-center">
        <p className="text-h1 font-bold text-heading">Жизни закончились</p>
        <p className="text-body-sm text-muted">
          Подожди новую жизнь или верни её практикой: 8 верных из 10 карточек повторения.
        </p>
      </div>

      {msToNextLife !== null && (
        <div className="flex w-full items-center justify-between rounded-control bg-surface px-4 py-3.5">
          <span className="flex items-center gap-2 text-caption font-bold text-foreground">
            <Clock3 className="size-5 text-primary" />
            Новая жизнь через
          </span>
          <span className="text-stat font-extrabold text-danger tabular-nums">
            {formatCountdown(msToNextLife)}
          </span>
        </div>
      )}

      <Button asChild>
        <Link href="/practice">
          <RotateCcw className="size-4.5" />
          Практика без жизней
        </Link>
      </Button>

      <Button variant="ghost" size="sm" onClick={onClose}>
        Вернуться на путь
      </Button>
    </Modal>
  );
}
