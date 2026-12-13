/**
 * @jest-environment jsdom
 */
import React from 'react'
import { render, screen } from '@testing-library/react'
import userEvent from '@testing-library/user-event'
import CTA from '@/app/(index)/CTA'
import Header from '@/app/(index)/Header'
import Hero from '@/app/(index)/Hero'
import { isAuthEnabled } from '@/utils/authEnabled'

const renderHome = (authEnabled: boolean) =>
  render(
    <>
      <Header authEnabled={authEnabled} />
      <Hero authEnabled={authEnabled} />
      <CTA authEnabled={authEnabled} />
    </>
  )

const hrefs = () => Array.from(document.querySelectorAll('a'), (a) => a.getAttribute('href'))

describe('AUTH_ENABLED', () => {
  const original = process.env.AUTH_ENABLED

  afterEach(() => {
    if (original === undefined) delete process.env.AUTH_ENABLED
    else process.env.AUTH_ENABLED = original
  })

  it.each([
    [undefined, true],
    ['true', true],
    ['false', false],
    ['FALSE', false],
    ['0', false],
  ])('value %s means enabled=%s', (value, expected) => {
    if (value === undefined) delete process.env.AUTH_ENABLED
    else process.env.AUTH_ENABLED = value
    expect(isAuthEnabled()).toBe(expected)
  })

  it('shows sign in and sign up links when enabled', async () => {
    renderHome(true)

    expect(screen.getByRole('link', { name: 'Sign in' })).toHaveAttribute('href', '/auth/signin')
    expect(screen.getByRole('link', { name: 'Start Your Soundboard' })).toHaveAttribute('href', '/auth/signup')
    expect(screen.getByRole('link', { name: 'Get started' })).toHaveAttribute('href', '/auth/signup')

    await userEvent.click(screen.getByRole('button', { name: 'Open main menu' }))
    expect(screen.getByRole('link', { name: 'Sign in' })).toHaveAttribute('href', '/auth/signin')
  })

  it('renders no auth links when disabled, including the mobile menu', async () => {
    renderHome(false)

    expect(hrefs().filter((href) => href?.startsWith('/auth'))).toEqual([])
    expect(screen.getAllByRole('link', { name: 'View on GitHub' })).toHaveLength(2)

    await userEvent.click(screen.getByRole('button', { name: 'Open main menu' }))
    expect(hrefs().filter((href) => href?.startsWith('/auth'))).toEqual([])
  })

  it.each([true, false])('points every Try Demo link at the demo section (enabled=%s)', (authEnabled) => {
    renderHome(authEnabled)

    const links = screen.getAllByRole('link', { name: /try demo/i })
    expect(links).toHaveLength(3)
    links.forEach((link) => expect(link).toHaveAttribute('href', '#demo'))
  })
})
