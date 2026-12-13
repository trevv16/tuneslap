"use client"

import { Logo } from "@/components/Logo"
import { Dialog, DialogPanel } from "@headlessui/react"
import { Bars3Icon, XMarkIcon } from "@heroicons/react/24/outline"
import Link from "next/link"
import { useState } from "react"

const navigation = [
  { name: "Features", href: "#features" },
  { name: "GitHub", href: "https://github.com/trevv16/tuneslap" },
]

export default function Header({ authEnabled }: { authEnabled: boolean }) {
  const [mobileMenuOpen, setMobileMenuOpen] = useState(false)

  return (
    <header className="absolute inset-x-0 top-0 z-50">
      <nav aria-label="Global" className="flex items-center justify-between p-6 lg:px-8">
        <div className="flex lg:flex-1">
          <Link href="/" className="-m-1.5 p-1.5">
            <span className="sr-only">TuneSlap</span>
            <Logo />
          </Link>
        </div>
        <div className="flex lg:hidden">
          <button
            type="button"
            onClick={() => { setMobileMenuOpen(true); }}
            className="-m-2.5 inline-flex items-center justify-center rounded-md p-2.5 text-base"
          >
            <span className="sr-only">Open main menu</span>
            <Bars3Icon aria-hidden="true" className="size-6" />
          </button>
        </div>
        <div className="hidden lg:flex lg:gap-x-12">
          {navigation.map((item) => (
            <Link key={item.name} href={item.href} className="text-sm/6 font-semibold text-base">
              {item.name}
            </Link>
          ))}
        </div>
        <div className="hidden lg:flex lg:flex-1 lg:justify-end lg:gap-x-6">
          {authEnabled && (
            <Link href="/auth/signin" className="text-sm/6 font-semibold text-base">
              Sign in
            </Link>
          )}
          <Link href="#demo" className="text-sm/6 font-semibold text-base">
            Try Demo <span aria-hidden="true">&rarr;</span>
          </Link>
        </div>
      </nav>
      <Dialog open={mobileMenuOpen} onClose={setMobileMenuOpen} className="lg:hidden">
        <div className="fixed inset-0 z-50" />
        <DialogPanel className="fixed inset-y-0 right-0 z-50 w-full overflow-y-auto bg-background p-6 sm:max-w-sm sm:ring-1 sm:ring-gray-900/10">
          <div className="flex items-center justify-between">
            <Link href="/" className="-m-1.5 p-1.5">
              <span className="sr-only">TuneSlap</span>
              <Logo />
            </Link>
            <button
              type="button"
              onClick={() => { setMobileMenuOpen(false); }}
              className="-m-2.5 rounded-md p-2.5 text-base"
            >
              <span className="sr-only">Close menu</span>
              <XMarkIcon aria-hidden="true" className="size-6" />
            </button>
          </div>
          <div className="mt-6 flow-root">
            <div className="-my-6 divide-y divide-gray-500/10">
              <div className="space-y-2 py-6">
                {navigation.map((item) => (
                  <Link
                    key={item.name}
                    href={item.href}
                    onClick={() => { setMobileMenuOpen(false); }}
                    className="-mx-3 block rounded-lg px-3 py-2 text-base/7 font-semibold text-base hover:bg-highlight"
                  >
                    {item.name}
                  </Link>
                ))}
              </div>
              <div className="py-6">
                {authEnabled && (
                  <Link
                    href="/auth/signin"
                    className="-mx-3 block rounded-lg px-3 py-2.5 text-base/7 font-semibold text-base hover:bg-highlight"
                  >
                    Sign in
                  </Link>
                )}
                <Link
                  href="#demo"
                  onClick={() => { setMobileMenuOpen(false); }}
                  className="-mx-3 block rounded-lg px-3 py-2.5 text-base/7 font-semibold text-base hover:bg-highlight"
                >
                  Try Demo
                </Link>
              </div>
            </div>
          </div>
        </DialogPanel>
      </Dialog>
    </header>
  )
}
