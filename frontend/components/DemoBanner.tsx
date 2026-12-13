'use client';

import { useDemoMode } from '@/hooks/useDemoMode';
import { ExclamationTriangleIcon } from '@heroicons/react/20/solid';

interface DemoBannerProps {
  message: string;
}

export default function DemoBanner({ message }: DemoBannerProps) {
  const demoMode = useDemoMode();

  if (!demoMode) return null;

  return (
    <div className="rounded-md bg-warning/10 border border-warning p-4 mb-4">
      <div className="flex">
        <div className="shrink-0">
          <ExclamationTriangleIcon aria-hidden="true" className="size-5 text-warning" />
        </div>
        <div className="ml-3">
          <p className="text-sm text-warning">{message}</p>
        </div>
      </div>
    </div>
  );
}
