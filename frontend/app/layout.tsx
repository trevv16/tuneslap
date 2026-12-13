import type { Metadata } from "next";
import { Inter } from "next/font/google";
import { connection } from "next/server";
import { isAuthEnabled } from "@/utils/authEnabled";
import Script from "next/script";
import "./globals.css";
import Providers from "./providers";

const inter = Inter({ subsets: ["latin"] })

export const metadata: Metadata = {
  title: {
    default: "TuneSlap - Open Source Soundboard",
    template: "%s | TuneSlap"
  },
  description: "An open source, self-hostable soundboard. Upload audio clips, build soundboards, and collaborate with your team.",
  generator: "TuneSlap",
  alternates: {
    canonical: "https://tuneslap.com",
  },
  openGraph: {
    title: "TuneSlap - Open Source Soundboard",
    description: "An open source, self-hostable soundboard. Upload audio clips, build soundboards, and collaborate with your team.",
    url: "https://tuneslap.com",
    siteName: "TuneSlap",
    images: [
      {
        url: "https://tuneslap.com/opengraph-image.png",
        width: 1200,
        height: 630,
        alt: "TuneSlap - Open Source Soundboard"
      }
    ],
    locale: "en_US",
    type: "website"
  },
  twitter: {
    card: "summary_large_image",
    title: "TuneSlap - Open Source Soundboard",
    description: "An open source, self-hostable soundboard. Upload audio clips, build soundboards, and collaborate with your team.",
    creator: "@tuneslap",
    site: "@tuneslap",
    images: ["https://tuneslap.com/opengraph-image.png"]
  },
  icons: {
    icon: "/favicon.ico"
  }
}

export default async function RootLayout({
  children,
}: Readonly<{
  children: React.ReactNode;
}>) {
  // Read AUTH_ENABLED per request, not at build time
  await connection();

  return (
    <html lang="en" className="h-full" data-accounts={isAuthEnabled() ? undefined : "off"} suppressHydrationWarning>
      <body
        className={`${inter.className} h-full`}
      >
        <Script src="/env.js" strategy="beforeInteractive" />
        <Providers>
          {children}
        </Providers>
      </body>
    </html>
  );
}
