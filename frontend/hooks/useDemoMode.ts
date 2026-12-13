'use client';

import { useSyncExternalStore } from 'react';
import { isDemoMode } from '@/utils/runtimeEnv';

const subscribe = () => () => {};

/**
 * Demo mode is a runtime setting. Prerendered HTML is built without it, so the
 * server snapshot is false and the real value applies after hydration.
 */
export function useDemoMode(): boolean {
  return useSyncExternalStore(subscribe, isDemoMode, () => false);
}
