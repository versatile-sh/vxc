import type { Status } from '@/lib/source';

export function StatusBadge({ status, label }: { status: Status; label: string }) {
  return (
    <span className="status" data-status={status}>
      {label}
    </span>
  );
}
