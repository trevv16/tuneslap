// Releases older than these have published security advisories

const floors: Record<string, string> = {
  next: '16.4.5',
  react: '19.2.9',
  'react-dom': '19.2.9',
}

const parts = (version: string) => version.split('.').map((part) => parseInt(part, 10))

function atLeast(version: string, floor: string) {
  const [actual, wanted] = [parts(version), parts(floor)]
  const index = actual.findIndex((part, i) => part !== wanted[i])
  return index === -1 || actual[index] > wanted[index]
}

describe('dependency floors', () => {
  it.each(Object.entries(floors))('%s is at least %s', (name, floor) => {
    // eslint-disable-next-line @typescript-eslint/no-require-imports
    const { version } = require(`${name}/package.json`)
    expect(atLeast(version, floor)).toBe(true)
  })
})
