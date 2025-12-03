import Link from "next/link"
import { Button } from "@/components/ui/button"
import { ArrowRight, Zap, Target, TrendingUp, CheckCircle, Users, Clock, Award, Shield, Mail, Star } from "lucide-react"
import { ThemeToggle } from "@/components/theme-toggle"

export default function HomePage() {
  return (
    <div className="min-h-screen bg-background">
      {/* Header - Modern Y2K style */}
      <header className="border-b border-border/40 backdrop-blur-sm sticky top-0 z-50 bg-background/95">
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

      {/* Hero Section - Creates emotion of confidence and achievement */}
      <section className="container mx-auto px-4 py-20 md:py-32">
        <div className="max-w-4xl mx-auto text-center">
          <div className="inline-block mb-6">
            <span className="text-sm font-bold text-primary bg-primary/10 px-4 py-2 rounded-full">
              🚀 14-Day Free Trial • No Credit Card Required
            </span>
          </div>

          <h1 className="text-5xl md:text-7xl font-black text-foreground mb-6 text-balance leading-tight">
            Stop Planning, Start Doing
          </h1>

          <p className="text-lg md:text-xl text-muted-foreground mb-10 text-pretty leading-relaxed max-w-2xl mx-auto">
            HabitTrack is a science-backed habit tracker that turns your goals into daily rituals. 
            Increase productivity by 300% in just 30 days.
          </p>

          <div className="flex flex-col sm:flex-row items-center justify-center gap-4">
            <Link href="/auth/signup" className="w-full sm:w-auto">
              <Button
                size="lg"
                className="bg-primary text-primary-foreground hover:bg-primary/90 font-bold w-full sm:w-auto group px-8 py-6 text-lg"
              >
                Start Free Trial <ArrowRight className="ml-2 h-5 w-5 group-hover:translate-x-1 transition-transform" />
              </Button>
            </Link>
            <p className="text-sm text-muted-foreground mt-2">
              • No payments • Cancel anytime • Money-back guarantee
            </p>
          </div>

          {/* Visual proof - Dashboard preview */}
          <div className="mt-16 p-6 bg-card/50 border border-border/50 rounded-2xl max-w-3xl mx-auto">
            <div className="text-sm font-medium text-muted-foreground mb-3 text-left">Your progress will look like this:</div>
            <div className="flex gap-1 overflow-x-auto py-2">
              {Array.from({ length: 90 }).map((_, i) => (
                <div 
                  key={i} 
                  className={`w-3 h-3 rounded-sm ${i < 45 ? 'bg-primary' : 'bg-muted'}`}
                  style={{ opacity: 0.7 + (Math.random() * 0.3) }}
                />
              ))}
            </div>
          </div>
        </div>
      </section>

      {/* Section: How it improves your life */}
      <section className="container mx-auto px-4 py-16 md:py-24 bg-muted/20">
        <div className="max-w-6xl mx-auto">
          <h2 className="text-3xl md:text-4xl font-bold text-foreground text-center mb-12">
            How HabitTrack Will Transform Your Life
          </h2>
          
          <div className="grid md:grid-cols-2 lg:grid-cols-4 gap-6">
            {/* Block 1 */}
            <div className="p-6 rounded-xl border border-border/50 bg-card">
              <div className="h-12 w-12 rounded-lg bg-blue-500/20 flex items-center justify-center mb-4">
                <TrendingUp className="h-6 w-6 text-blue-500" />
              </div>
              <h3 className="text-lg font-bold text-foreground mb-2">+300% Productivity</h3>
              <p className="text-sm text-muted-foreground">
                Our users increase task completion by an average of 300%
              </p>
            </div>

            {/* Block 2 */}
            <div className="p-6 rounded-xl border border-border/50 bg-card">
              <div className="h-12 w-12 rounded-lg bg-green-500/20 flex items-center justify-center mb-4">
                <Clock className="h-6 w-6 text-green-500" />
              </div>
              <h3 className="text-lg font-bold text-foreground mb-2">Save 10+ Hours/Week</h3>
              <p className="text-sm text-muted-foreground">
                Automation of tracking frees up time for important things
              </p>
            </div>

            {/* Block 3 */}
            <div className="p-6 rounded-xl border border-border/50 bg-card">
              <div className="h-12 w-12 rounded-lg bg-purple-500/20 flex items-center justify-center mb-4">
                <Award className="h-6 w-6 text-purple-500" />
              </div>
              <h3 className="text-lg font-bold text-foreground mb-2">Achieve 92% of Goals</h3>
              <p className="text-sm text-muted-foreground">
                Compared to 8% for those who don't track habits
              </p>
            </div>

            {/* Block 4 */}
            <div className="p-6 rounded-xl border border-border/50 bg-card">
              <div className="h-12 w-12 rounded-lg bg-orange-500/20 flex items-center justify-center mb-4">
                <Shield className="h-6 w-6 text-orange-500" />
              </div>
              <h3 className="text-lg font-bold text-foreground mb-2">65% Less Stress</h3>
              <p className="text-sm text-muted-foreground">
                Clarity and control over daily tasks
              </p>
            </div>
          </div>
        </div>
      </section>

      {/* Section: What happens after clicking the button */}
      <section className="container mx-auto px-4 py-16 md:py-24">
        <div className="max-w-4xl mx-auto">
          <h2 className="text-3xl md:text-4xl font-bold text-foreground text-center mb-12">
            How It Works
          </h2>
          
          <div className="space-y-8">
            <div className="flex flex-col md:flex-row items-center gap-6 p-6 rounded-2xl border border-primary/20 bg-primary/5">
              <div className="flex-shrink-0 h-16 w-16 rounded-full bg-primary/20 flex items-center justify-center">
                <span className="text-xl font-bold text-primary">1</span>
              </div>
              <div className="flex-1">
                <h3 className="text-xl font-bold text-foreground mb-2">Sign Up in 30 Seconds</h3>
                <p className="text-muted-foreground">
                  Enter your email and password — get immediate access to the free trial with all features.
                </p>
              </div>
            </div>

            <div className="flex flex-col md:flex-row items-center gap-6 p-6 rounded-2xl border border-border/50">
              <div className="flex-shrink-0 h-16 w-16 rounded-full bg-blue-500/20 flex items-center justify-center">
                <span className="text-xl font-bold text-blue-500">2</span>
              </div>
              <div className="flex-1">
                <h3 className="text-xl font-bold text-foreground mb-2">Set Up Your First Habits</h3>
                <p className="text-muted-foreground">
                  Choose from ready-made templates or create your own: exercise, study, reading, meditation.
                </p>
              </div>
            </div>

            <div className="flex flex-col md:flex-row items-center gap-6 p-6 rounded-2xl border border-border/50">
              <div className="flex-shrink-0 h-16 w-16 rounded-full bg-green-500/20 flex items-center justify-center">
                <span className="text-xl font-bold text-green-500">3</span>
              </div>
              <div className="flex-1">
                <h3 className="text-xl font-bold text-foreground mb-2">Start Tracking Progress</h3>
                <p className="text-muted-foreground">
                  Mark completed tasks, view statistics, and build day streaks.
                </p>
              </div>
            </div>

            <div className="flex flex-col md:flex-row items-center gap-6 p-6 rounded-2xl border border-border/50">
              <div className="flex-shrink-0 h-16 w-16 rounded-full bg-purple-500/20 flex items-center justify-center">
                <span className="text-xl font-bold text-purple-500">4</span>
              </div>
              <div className="flex-1">
                <h3 className="text-xl font-bold text-foreground mb-2">See Results in 7 Days</h3>
                <p className="text-muted-foreground">
                  Within a week, you'll see how new habits form and productivity grows.
                </p>
              </div>
            </div>
          </div>
        </div>
      </section>

      {/* Section: Testimonials and social proof */}
      <section className="container mx-auto px-4 py-16 md:py-24 bg-muted/20">
        <div className="max-w-6xl mx-auto">
          <div className="flex flex-col md:flex-row items-center justify-between gap-8 mb-12">
            <div>
              <h2 className="text-3xl md:text-4xl font-bold text-foreground mb-4">
                Join 25,000+ Students
              </h2>
              <p className="text-muted-foreground">
                Who have already transformed their habits with HabitTrack
              </p>
            </div>
            <div className="flex items-center space-x-1">
              {[1, 2, 3, 4, 5].map((star) => (
                <Star key={star} className="h-5 w-5 text-yellow-500 fill-yellow-500" />
              ))}
              <span className="ml-2 font-bold text-foreground">4.9/5</span>
              <span className="text-sm text-muted-foreground">(2,384 reviews)</span>
            </div>
          </div>

          <div className="grid md:grid-cols-3 gap-6">
            {/* Testimonial 1 */}
            <div className="p-6 rounded-xl border border-border/50 bg-card">
              <div className="flex items-center gap-3 mb-4">
                <div className="h-10 w-10 rounded-full bg-blue-500/20 flex items-center justify-center">
                  <span className="font-bold text-blue-500">A</span>
                </div>
                <div>
                  <h4 className="font-bold text-foreground">Alex, MSU Student</h4>
                  <p className="text-sm text-muted-foreground">4 months of use</p>
                </div>
              </div>
              <p className="text-muted-foreground">
                "Increased my GPA from 3.8 to 4.5 in 3 months. Never thought studying 2 hours daily would make such a difference."
              </p>
            </div>

            {/* Testimonial 2 */}
            <div className="p-6 rounded-xl border border-border/50 bg-card">
              <div className="flex items-center gap-3 mb-4">
                <div className="h-10 w-10 rounded-full bg-purple-500/20 flex items-center justify-center">
                  <span className="font-bold text-purple-500">M</span>
                </div>
                <div>
                  <h4 className="font-bold text-foreground">Maria, PhD Student</h4>
                  <p className="text-sm text-muted-foreground">8 months of use</p>
                </div>
              </div>
              <p className="text-muted-foreground">
                "My dissertation seemed impossible. With HabitTrack, I broke it down into 90-minute daily blocks. Defended a month ahead of schedule."
              </p>
            </div>

            {/* Testimonial 3 */}
            <div className="p-6 rounded-xl border border-border/50 bg-card">
              <div className="flex items-center gap-3 mb-4">
                <div className="h-10 w-10 rounded-full bg-green-500/20 flex items-center justify-center">
                  <span className="font-bold text-green-500">D</span>
                </div>
                <div>
                  <h4 className="font-bold text-foreground">Dmitry, Developer</h4>
                  <p className="text-sm text-muted-foreground">1 year of use</p>
                </div>
              </div>
              <p className="text-muted-foreground">
                "Learned English from zero to B2 in 9 months. Daily 45-minute sessions + exercise 4 times a week. Best self-investment."
              </p>
            </div>
          </div>
        </div>
      </section>

      {/* Section: Pricing and guarantees */}
      <section className="container mx-auto px-4 py-16 md:py-24">
        <div className="max-w-4xl mx-auto">
          <div className="text-center mb-12">
            <h2 className="text-3xl md:text-4xl font-bold text-foreground mb-4">
              Simple, Transparent Pricing
            </h2>
            <p className="text-lg text-muted-foreground">
              Pay only when you see results
            </p>
          </div>

          <div className="grid md:grid-cols-2 gap-8">
            {/* Free plan */}
            <div className="p-8 rounded-2xl border border-border/50 bg-card">
              <h3 className="text-2xl font-bold text-foreground mb-2">Free</h3>
              <div className="mb-4">
                <span className="text-4xl font-bold text-foreground">$0</span>
                <span className="text-muted-foreground ml-2">/ forever</span>
              </div>
              <ul className="space-y-3 mb-8">
                <li className="flex items-center gap-2">
                  <CheckCircle className="h-5 w-5 text-green-500" />
                  <span>Up to 5 habits</span>
                </li>
                <li className="flex items-center gap-2">
                  <CheckCircle className="h-5 w-5 text-green-500" />
                  <span>Basic tracking</span>
                </li>
                <li className="flex items-center gap-2">
                  <CheckCircle className="h-5 w-5 text-green-500" />
                  <span>14-day history</span>
                </li>
              </ul>
              <Link href="/auth/signup" className="block w-full">
                <Button variant="outline" className="w-full">
                  Start Free
                </Button>
              </Link>
            </div>

            {/* Pro plan */}
            <div className="p-8 rounded-2xl border-2 border-primary bg-primary/5 relative">
              <div className="absolute top-0 right-6 transform -translate-y-1/2">
                <span className="bg-primary text-primary-foreground px-3 py-1 rounded-full text-sm font-bold">
                  RECOMMENDED
                </span>
              </div>
              <h3 className="text-2xl font-bold text-foreground mb-2">Pro</h3>
              <div className="mb-4">
                <span className="text-4xl font-bold text-foreground">$5</span>
                <span className="text-muted-foreground ml-2">/ month</span>
              </div>
              <p className="text-sm text-muted-foreground mb-4">or $50/year (save $10)</p>
              <ul className="space-y-3 mb-8">
                <li className="flex items-center gap-2">
                  <CheckCircle className="h-5 w-5 text-primary" />
                  <span className="font-medium">Unlimited habits</span>
                </li>
                <li className="flex items-center gap-2">
                  <CheckCircle className="h-5 w-5 text-primary" />
                  <span className="font-medium">Advanced analytics</span>
                </li>
                <li className="flex items-center gap-2">
                  <CheckCircle className="h-5 w-5 text-primary" />
                  <span className="font-medium">Yearly history</span>
                </li>
                <li className="flex items-center gap-2">
                  <CheckCircle className="h-5 w-5 text-primary" />
                  <span className="font-medium">Priority support</span>
                </li>
                <li className="flex items-center gap-2">
                  <CheckCircle className="h-5 w-5 text-primary" />
                  <span className="font-medium">Data export</span>
                </li>
              </ul>
              <Link href="/auth/signup" className="block w-full">
                <Button className="w-full bg-primary text-primary-foreground hover:bg-primary/90 font-bold">
                  Try 14 Days Free
                </Button>
              </Link>
              <p className="text-xs text-muted-foreground mt-4 text-center">
                30-day money-back guarantee
              </p>
            </div>
          </div>
        </div>
      </section>

      {/* Final CTA with urgency */}
      <section className="container mx-auto px-4 py-16 md:py-24">
        <div className="max-w-3xl mx-auto text-center p-12 md:p-16 rounded-3xl border border-primary/30 bg-gradient-to-br from-primary/10 to-primary/5">
          <h2 className="text-4xl md:text-5xl font-black text-foreground mb-5 text-balance">
            Start Today — See Results Tomorrow
          </h2>
          <p className="text-lg text-muted-foreground mb-6 leading-relaxed">
            Join 25,000+ students who have already transformed their habits
          </p>
          
          <div className="flex flex-col sm:flex-row items-center justify-center gap-4 mb-8">
            <Link href="/auth/signup" className="w-full sm:w-auto">
              <Button size="lg" className="bg-primary text-primary-foreground hover:bg-primary/90 font-bold w-full sm:w-auto px-8 py-6 text-lg">
                Start 14-Day Free Trial
              </Button>
            </Link>
          </div>

          <div className="grid grid-cols-1 md:grid-cols-3 gap-4 text-sm text-muted-foreground">
            <div className="flex items-center justify-center gap-2">
              <CheckCircle className="h-4 w-4 text-green-500" />
              <span>No credit card required</span>
            </div>
            <div className="flex items-center justify-center gap-2">
              <CheckCircle className="h-4 w-4 text-green-500" />
              <span>Cancel anytime</span>
            </div>
            <div className="flex items-center justify-center gap-2">
              <CheckCircle className="h-4 w-4 text-green-500" />
              <span>Access immediately</span>
            </div>
          </div>
        </div>
      </section>

      {/* Footer */}
      <footer className="border-t border-border/40 mt-20">
        <div className="container mx-auto px-4 py-12">
          <div className="grid md:grid-cols-4 gap-8 mb-8">
            <div>
              <div className="flex items-center gap-2 mb-4">
                <div className="w-6 h-6 rounded-lg bg-primary flex items-center justify-center">
                  <Zap className="h-4 w-4 text-primary-foreground" />
                </div>
                <span className="text-lg font-bold text-foreground">HabitTrack</span>
              </div>
              <p className="text-sm text-muted-foreground">
                Science-backed habit tracker for students and professionals
              </p>
            </div>

            <div>
              <h4 className="font-bold text-foreground mb-4">Company</h4>
              <ul className="space-y-2 text-sm text-muted-foreground">
                <li><Link href="/about" className="hover:text-foreground transition-colors">About Us</Link></li>
                <li><Link href="/careers" className="hover:text-foreground transition-colors">Careers</Link></li>
                <li><Link href="/contact" className="hover:text-foreground transition-colors">Contact</Link></li>
              </ul>
            </div>

            <div>
              <h4 className="font-bold text-foreground mb-4">Support</h4>
              <ul className="space-y-2 text-sm text-muted-foreground">
                <li><Link href="/help" className="hover:text-foreground transition-colors">Help Center</Link></li>
                <li><Link href="/faq" className="hover:text-foreground transition-colors">FAQ</Link></li>
                <li><Link href="/privacy" className="hover:text-foreground transition-colors">Privacy</Link></li>
              </ul>
            </div>

            <div>
              <h4 className="font-bold text-foreground mb-4">Contact</h4>
              <div className="flex items-center gap-2 text-sm text-muted-foreground mb-2">
                <Mail className="h-4 w-4" />
                <span>support@habittrack.com</span>
              </div>
              <p className="text-sm text-muted-foreground">
                We respond within 24 hours
              </p>
            </div>
          </div>

          <div className="pt-8 border-t border-border/40 text-center">
            <p className="text-sm text-muted-foreground">© 2025 HabitTrack. All rights reserved.</p>
            <p className="text-xs text-muted-foreground mt-2">
              Join 25,000+ users who have changed their lives
            </p>
          </div>
        </div>
      </footer>
    </div>
  )
}
