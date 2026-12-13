import CTA from "./CTA"
import Demo from "./Demo"
import FAQ from "./FAQ"
import Features from "./Features"
import Footer from "./Footer"
import Header from "./Header"
import Hero from "./Hero"

export default function HomePage({ authEnabled }: { authEnabled: boolean }) {
  return (
    <div className="bg-base">
      <Header authEnabled={authEnabled} />
      <main className="isolate">
        <Hero authEnabled={authEnabled} />
        <Demo />
        <Features />
        <FAQ />
        <CTA authEnabled={authEnabled} />
      </main>
      <Footer />
    </div>
  )
}
