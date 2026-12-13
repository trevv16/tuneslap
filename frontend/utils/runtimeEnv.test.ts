import { getPublicApiUrl, getServerApiUrl, isDemoMode, readServerEnv } from './runtimeEnv';

describe('runtimeEnv', () => {
  const original = { ...process.env };

  afterEach(() => {
    process.env = { ...original };
    delete window.__TUNESLAP_ENV__;
  });

  it('prefers the value set when the container started', () => {
    window.__TUNESLAP_ENV__ = { apiUrl: 'https://api.example.com/api/v1', demoMode: 'true' };

    expect(getPublicApiUrl()).toBe('https://api.example.com/api/v1');
    expect(isDemoMode()).toBe(true);
  });

  it('falls back to the build value, with demo mode off', () => {
    delete process.env.NEXT_PUBLIC_DEMO_MODE;

    expect(getPublicApiUrl()).toBe('http://localhost:8082/api/v1');
    expect(isDemoMode()).toBe(false);
  });

  it('reads API_URL before NEXT_PUBLIC_API_URL on the server', () => {
    process.env.API_URL = 'https://runtime.example.com/api/v1';

    expect(readServerEnv().apiUrl).toBe('https://runtime.example.com/api/v1');
  });

  it('uses INTERNAL_API_URL for server side requests', () => {
    process.env.INTERNAL_API_URL = 'http://server:8082/api/v1';

    expect(getServerApiUrl()).toBe('http://server:8082/api/v1');
  });
});
