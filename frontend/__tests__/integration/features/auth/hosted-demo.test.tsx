/**
 * @jest-environment jsdom
 */
import { existsSync } from 'fs'
import path from 'path'
import type { ReactElement } from 'react'
import Demo from '@/app/(index)/Demo'
import { getStoredToken, setStoredToken } from '@/utils/token'

const getDemoBoard = jest.fn()

jest.mock('next/cache', () => ({ unstable_cache: (fn: unknown) => fn }))
jest.mock('@/api/apis/DemoApi', () => ({ DemoApi: jest.fn(() => ({ getDemoBoard })) }))

type Keys = { audioUrl: string; imageUrl: string }[]

// Demo renders <section><div/><SoundBoard keys={...} /></section>
const renderedKeys = async () => {
  const section = (await Demo()) as ReactElement<{ children: ReactElement<{ keys: Keys }>[] }>
  return section.props.children[1].props.keys
}

describe('hosted demo (AUTH_ENABLED=false)', () => {
  const original = process.env.AUTH_ENABLED

  beforeEach(() => {
    getDemoBoard.mockReset().mockResolvedValue({ keys: [{ audioUrl: 'from-api', imageUrl: '' }] })
  })

  afterEach(() => {
    if (original === undefined) delete process.env.AUTH_ENABLED
    else process.env.AUTH_ENABLED = original
    delete document.documentElement.dataset.accounts
    localStorage.clear()
  })

  it('serves every sound and image from public/ without calling the API', async () => {
    process.env.AUTH_ENABLED = 'false'
    const keys = await renderedKeys()

    expect(getDemoBoard).not.toHaveBeenCalled()
    expect(keys).toHaveLength(8)
    for (const url of keys.flatMap((key) => [key.audioUrl, key.imageUrl])) {
      expect(url).toMatch(/^\/demo\//)
      expect(existsSync(path.join(process.cwd(), 'public', url))).toBe(true)
    }
  })

  it('still reads the demo board from the API when enabled', async () => {
    delete process.env.AUTH_ENABLED

    expect((await renderedKeys())[0].audioUrl).toBe('from-api')
  })

  it('ignores a leftover token when accounts are off', () => {
    setStoredToken('old-token')
    expect(getStoredToken()).toBe('old-token')

    document.documentElement.dataset.accounts = 'off'
    expect(getStoredToken()).toBeNull()
  })
})
