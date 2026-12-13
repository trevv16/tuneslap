/**
 * Settings read when the container starts, not when the image is built, so one
 * published image works on any domain. The server reads process.env; the browser
 * reads window.__TUNESLAP_ENV__, which /env.js sets.
 */
export interface PublicEnv {
  apiUrl?: string;
  demoMode?: string;
}

declare global {
  interface Window {
    __TUNESLAP_ENV__?: PublicEnv;
  }
}

const DEFAULT_API_URL = 'http://localhost:8082/api/v1';

// Looked up by variable name so Next.js cannot inline the value at build time.
function fromProcess(name: string): string | undefined {
  const env = process.env;
  return env[name]?.trim() || undefined;
}

export function readServerEnv(): PublicEnv {
  return {
    apiUrl: fromProcess('API_URL') ?? fromProcess('NEXT_PUBLIC_API_URL'),
    demoMode: fromProcess('DEMO_MODE') ?? fromProcess('NEXT_PUBLIC_DEMO_MODE'),
  };
}

function publicEnv(): PublicEnv {
  return typeof window === 'undefined' ? readServerEnv() : (window.__TUNESLAP_ENV__ ?? {});
}

export function getPublicApiUrl(): string {
  // The literal reference is the value baked in at build time, used as a fallback.
  return publicEnv().apiUrl || process.env.NEXT_PUBLIC_API_URL?.trim() || DEFAULT_API_URL;
}

export function getServerApiUrl(): string {
  return fromProcess('INTERNAL_API_URL') ?? getPublicApiUrl();
}

export function isDemoMode(): boolean {
  return (publicEnv().demoMode ?? process.env.NEXT_PUBLIC_DEMO_MODE) === 'true';
}
