import Link from "next/link"
import { Button } from "@/components/ui/button"
import { ArrowRight, Zap, Target, TrendingUp } from "lucide-react"
import { ThemeToggle } from "@/components/theme-toggle"

export default function HomePage() {
  return (
    <div className="min-h-screen bg-background">
      {/* Header - Modern Y2K style */}
      <header className="border-b border-border/40 backdrop-blur-sm">
        <div className="container mx-auto px-4 py-5 flex items-center justify-between">
          <div className="flex items-center gap-3">
            <div className="w-8 h-8 rounded-lg bg-primary flex items-center justify-center">
              <Zap className="h-5 w-5 text-primary-foreground" />
            </div>
            <span className="text-xl font-bold text-foreground">HabitTrack</span>
          </div>
          <nav className="flex items-center gap-3">
            <ThemeToggle />
            <Link href="/auth/signin">
              <Button variant="ghost" className="text-foreground hover:bg-muted">
                Sign In
              </Button>
            </Link>
            <Link href="/auth/signup">
              <Button className="bg-primary text-primary-foreground hover:bg-primary/90 font-semibold">
                Get Started
              </Button>
            </Link>
          </nav>
        </div>
      </header>

      {/* Hero Section - Bold and minimal */}
      <section className="container mx-auto px-4 py-20 md:py-32">
        <div className="max-w-4xl mx-auto">
          <div className="inline-block mb-6">
            <span className="text-sm font-bold text-primary bg-primary/10 px-4 py-2 rounded-full">
              ✨ Minimal. Powerful. For Students.
            </span>
          </div>

          <h1 className="text-5xl md:text-7xl font-black text-foreground mb-6 text-balance leading-tight">
            Build Better Habits, Stay Focused
          </h1>

          <p className="text-lg md:text-xl text-muted-foreground mb-10 text-pretty leading-relaxed max-w-2xl">
            The habit tracker designed for students who want results. Track your progress, build streaks, and achieve
            your goals without distractions.
          </p>

          <div className="flex flex-col sm:flex-row items-start gap-4">
            <Link href="/auth/signup" className="w-full sm:w-auto">
              <Button
                size="lg"
                className="bg-primary text-primary-foreground hover:bg-primary/90 font-bold w-full sm:w-auto group"
              >
                Start Free <ArrowRight className="ml-2 h-5 w-5 group-hover:translate-x-1 transition-transform" />
              </Button>
            </Link>
            <Link href="/auth/signin" className="w-full sm:w-auto">
              <Button
                size="lg"
                variant="outline"
                className="w-full sm:w-auto font-semibold border-border/60 bg-transparent"
              >
                Sign In
              </Button>
            </Link>
          </div>
        </div>
      </section>

      {/* Features Section - Redesigned */}
      <section className="container mx-auto px-4 py-16 md:py-24">
        <div className="grid md:grid-cols-3 gap-6 max-w-5xl mx-auto">
          {/* Feature 1 */}
          <div className="group p-8 rounded-2xl border border-border/50 bg-card/50 hover:border-primary/30 hover:bg-card transition-all duration-300">
            <div className="h-14 w-14 rounded-xl bg-primary/15 flex items-center justify-center mb-5 group-hover:bg-primary/25 transition-colors">
              <TrendingUp className="h-7 w-7 text-primary" />
            </div>
            <h3 className="text-xl font-bold text-foreground mb-3">Visual Progress</h3>
            <p className="text-muted-foreground leading-relaxed">
              GitHub-style contribution grid shows your consistency at a glance. See patterns, celebrate streaks.
            </p>
          </div>

          {/* Feature 2 */}
          <div className="group p-8 rounded-2xl border border-border/50 bg-card/50 hover:border-primary/30 hover:bg-card transition-all duration-300">
            <div className="h-14 w-14 rounded-xl bg-primary/15 flex items-center justify-center mb-5 group-hover:bg-primary/25 transition-colors">
              <Target className="h-7 w-7 text-primary" />
            </div>
            <h3 className="text-xl font-bold text-foreground mb-3">Streak Tracking</h3>
            <p className="text-muted-foreground leading-relaxed">
              Build momentum with streak counters. Stay motivated by maintaining your daily habits.
            </p>
          </div>

          {/* Feature 3 */}
          <div className="group p-8 rounded-2xl border border-border/50 bg-card/50 hover:border-primary/30 hover:bg-card transition-all duration-300">
            <div className="h-14 w-14 rounded-xl bg-primary/15 flex items-center justify-center mb-5 group-hover:bg-primary/25 transition-colors">
              <Zap className="h-7 w-7 text-primary" />
            </div>
            <h3 className="text-xl font-bold text-foreground mb-3">Zero Distractions</h3>
            <p className="text-muted-foreground leading-relaxed">
              Minimalist design keeps you laser-focused on building consistent habits that matter.
            </p>
          </div>
        </div>
      </section>

      {/* CTA Section */}
      <section className="container mx-auto px-4 py-16 md:py-24">
        <div className="max-w-3xl mx-auto text-center p-12 md:p-16 rounded-3xl border border-primary/20 bg-primary/5">
          <h2 className="text-4xl md:text-5xl font-black text-foreground mb-5 text-balance">
            Ready to Transform Your Habits?
          </h2>
          <p className="text-lg text-muted-foreground mb-8 leading-relaxed">
            Join thousands of students building better lives, one habit at a time.
          </p>
          <Link href="/auth/signup">
            <Button size="lg" className="bg-primary text-primary-foreground hover:bg-primary/90 font-bold">
              Create Free Account
            </Button>
          </Link>
        </div>
      </section>

      {/* Footer */}
      <footer className="border-t border-border/40 mt-20">
        <div className="container mx-auto px-4 py-8">
          <div className="flex flex-col md:flex-row items-center justify-between gap-4">
            <div className="flex items-center gap-2">
              <div className="w-6 h-6 rounded-lg bg-primary flex items-center justify-center">
                <Zap className="h-4 w-4 text-primary-foreground" />
              </div>
              <span className="text-sm font-bold text-foreground">HabitTrack</span>
            </div>
            <p className="text-sm text-muted-foreground">© 2025. Built for students who dare to improve.</p>
          </div>
        </div>
      </footer>
    </div>
  )
}
