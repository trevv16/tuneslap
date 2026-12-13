import { readServerEnv } from '@/utils/runtimeEnv';

export const dynamic = 'force-dynamic';

export function GET() {
  return new Response(`window.__TUNESLAP_ENV__=${JSON.stringify(readServerEnv())};`, {
    headers: {
      'Content-Type': 'application/javascript; charset=utf-8',
      'Cache-Control': 'no-store',
    },
  });
}
