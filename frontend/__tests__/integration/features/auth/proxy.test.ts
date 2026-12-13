import { NextRequest } from 'next/server'
import { config, proxy } from '@/proxy'

const run = (path: string) => proxy(new NextRequest(`http://localhost:3001${path}`))

describe('proxy', () => {
  const original = process.env.AUTH_ENABLED

  afterEach(() => {
    if (original === undefined) delete process.env.AUTH_ENABLED
    else process.env.AUTH_ENABLED = original
  })

  const authPaths = ['/auth/signin', '/auth/signup', '/auth/forgot', '/auth/reset']
  const appPaths = ['/dashboard', '/boards/abc', '/library', '/account']

  it('passes every matched page through when enabled', () => {
    delete process.env.AUTH_ENABLED

    for (const path of [...authPaths, ...appPaths]) {
      expect(run(path).headers.get('x-middleware-next')).toBe('1')
    }
  })

  it('makes auth pages unavailable when disabled', () => {
    process.env.AUTH_ENABLED = 'false'

    for (const path of authPaths) {
      expect(run(path).headers.get('x-middleware-rewrite')).toBe('http://localhost:3001/_auth-disabled')
    }
  })

  it('redirects signed-in pages home when disabled', () => {
    process.env.AUTH_ENABLED = 'false'

    for (const path of appPaths) {
      expect(run(path).headers.get('location')).toBe('http://localhost:3001/')
    }
  })

  it('covers all auth and signed-in routes', () => {
    expect(config.matcher).toEqual([
      '/auth/:path*',
      '/dashboard/:path*',
      '/boards/:path*',
      '/library/:path*',
      '/account/:path*',
    ])
  })
})
