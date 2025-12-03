"use client"

import { useEffect, useState } from "react"
import { useRouter } from "next/navigation"
import Link from "next/link"
import { Button } from "@/components/ui/button"
import { LogOut, Settings, Zap, Flame, Target } from "lucide-react"
import { HabitCard } from "@/components/habit-card"
import { CreateHabitDialog } from "@/components/create-habit-dialog"
import { DashboardHeatmap } from "@/components/dashboard-heatmap"
import { api } from "@/lib/api"
import { isAuthenticated } from "@/lib/auth"
import { ThemeToggle } from "@/components/theme-toggle"
import type { Habit } from "@/lib/types"

export default function DashboardPage() {
  const router = useRouter()
  const [habits, setHabits] = useState<Habit[]>([])
  const [loading, setLoading] = useState(true)
  const [dashboardData, setDashboardData] = useState<any>({
    heatmap: {},
    stats: { total_completions: 0, total_days: 0, current_streak: 0 },
    year: new Date().getFullYear(),
  })

  useEffect(() => {
    if (!isAuthenticated()) {
      router.push("/auth/signin")
      return
    }

    loadData()
  }, [router])

  const loadData = async () => {
    try {
      console.log("[v0] Loading dashboard data...")
      const [habitsData, dashboard] = await Promise.all([
        api.getHabits(),
        api.getDashboard(),
      ])

      console.log("[v0] Loaded:", { habits: habitsData, dashboard })

      // Transform habits data - use completed_today
      const transformedHabits = Array.isArray(habitsData) 
        ? habitsData.map(habit => ({
            ...habit,
            completed_today: habit.last_completed && 
              new Date(habit.last_completed).toDateString() === new Date().toDateString()
          }))
        : []
      
      setHabits(transformedHabits)
      setDashboardData(
        dashboard || {
          heatmap: {},
          stats: { total_completions: 0, total_days: 0, current_streak: 0 },
          year: new Date().getFullYear(),
        },
      )
    } catch (error) {
      console.error("[v0] Failed to load data:", error)
      setHabits([])
    } finally {
      setLoading(false)
    }
  }

  const handleToggleCompletion = async (habitId: string) => {
    // Update UI immediately
    setHabits((prevHabits) =>
      prevHabits.map((h) => 
        h.id === habitId ? { ...h, completed_today: !h.completed_today } : h
      ),
    )

    try {
      await api.toggleHabitCompletion(habitId)
      // Refresh to update streak counts
      loadData()
    } catch (error) {
      console.error("[v0] Failed to toggle habit:", error)
      // Revert on error
      setHabits((prevHabits) =>
        prevHabits.map((h) => 
          h.id === habitId ? { ...h, completed_today: !h.completed_today } : h
        ),
      )
    }
  }

  const handleDeleteHabit = async (habitId: string) => {
    try {
      await api.deleteHabit(habitId)
      // Remove from UI immediately
      setHabits(prevHabits => prevHabits.filter(habit => habit.id !== habitId))
      
      // Refresh dashboard data
      const dashboard = await api.getDashboard()
      setDashboardData(dashboard)
      
      console.log("[v0] Habit deleted successfully")
    } catch (error) {
      console.error("[v0] Failed to delete habit:", error)
    }
  }

  if (loading) {
    return (
      <div className="min-h-screen bg-background flex items-center justify-center">
        <p className="text-muted-foreground">Loading...</p>
      </div>
    )
  }

  return (
    <div className="min-h-screen bg-background">
      <header className="border-b border-border/40 backdrop-blur-sm sticky top-0 z-50 bg-background/95">
        <div className="container mx-auto px-4 py-4 flex items-center justify-between">
          <div className="flex items-center gap-3">
            <div className="w-8 h-8 rounded-lg bg-primary flex items-center justify-center">
              <Zap className="h-5 w-5 text-primary-foreground" />
            </div>
            <span className="text-lg font-bold text-foreground">HabitTrack</span>
          </div>
          <nav className="flex items-center gap-2">
            <ThemeToggle />
            <Link href="/profile">
              <Button variant="ghost" className="text-foreground hover:bg-muted" size="sm">
                <Settings className="h-4 w-4 mr-2" />
                Profile
              </Button>
            </Link>
            <Link href="/auth/logout">
              <Button variant="ghost" className="text-foreground hover:bg-muted" size="sm">
                <LogOut className="h-4 w-4 mr-2" />
                Logout
              </Button>
            </Link>
          </nav>
        </div>
      </header>

      <main className="container mx-auto px-4 py-8 md:py-12">
        <div className="max-w-6xl mx-auto">
          <div className="mb-10">
            <h1 className="text-4xl md:text-5xl font-black text-foreground mb-3">
              Habit Dashboard
            </h1>
            <p className="text-lg text-muted-foreground">Track your progress and build unstoppable momentum</p>
          </div>

          {habits.length > 0 && (
            <div className="grid grid-cols-2 md:grid-cols-3 gap-4 mb-8">
              <div className="bg-muted/50 rounded-lg p-4 border border-border/50">
                <div className="flex items-center gap-2 mb-1">
                  <Flame className="h-4 w-4 text-primary" />
                  <span className="text-xs font-medium text-muted-foreground uppercase">Current Streak</span>
                </div>
                <p className="text-2xl font-bold text-foreground">{dashboardData.stats.current_streak}</p>
                <p className="text-xs text-muted-foreground mt-1">days</p>
              </div>

              <div className="bg-muted/50 rounded-lg p-4 border border-border/50">
                <div className="flex items-center gap-2 mb-1">
                  <Target className="h-4 w-4 text-primary" />
                  <span className="text-xs font-medium text-muted-foreground uppercase">Total Completions</span>
                </div>
                <p className="text-2xl font-bold text-foreground">{dashboardData.stats.total_completions}</p>
                <p className="text-xs text-muted-foreground mt-1">habits tracked</p>
              </div>

              <div className="bg-muted/50 rounded-lg p-4 border border-border/50">
                <div className="flex items-center gap-2 mb-1">
                  <Zap className="h-4 w-4 text-primary" />
                  <span className="text-xs font-medium text-muted-foreground uppercase">Active Days</span>
                </div>
                <p className="text-2xl font-bold text-foreground">{dashboardData.stats.total_days}</p>
                <p className="text-xs text-muted-foreground mt-1">days recorded</p>
              </div>
            </div>
          )}

          {habits.length > 0 && (
            <div className="mb-12 bg-muted/30 rounded-lg p-6 border border-border/50">
              <h2 className="text-xl font-bold text-foreground mb-4">Your Year in Focus</h2>
              <DashboardHeatmap heatmap={dashboardData.heatmap} year={dashboardData.year} />
              <p className="text-xs text-muted-foreground mt-4">
                Each square represents how many habits you completed that day. Build your streak!
              </p>
            </div>
          )}

          <div className="flex items-center justify-between mb-8">
            <h2 className="text-2xl font-bold text-foreground">Your Habits</h2>
            <CreateHabitDialog onHabitCreated={loadData} />
          </div>

          {habits.length === 0 ? (
            <div className="text-center py-16">
              <div className="mb-6">
                <p className="text-lg text-muted-foreground mb-2">No habits yet. Let's get started!</p>
                <p className="text-sm text-muted-foreground">Create your first habit and watch your progress grow</p>
              </div>
              <CreateHabitDialog onHabitCreated={loadData} />
            </div>
          ) : (
            <div className="space-y-3">
              {habits.map((habit) => (
                <HabitCard 
                  key={habit.id} 
                  habit={habit} 
                  onToggle={() => handleToggleCompletion(habit.id)}
                  onDelete={() => handleDeleteHabit(habit.id)}
                />
              ))}
            </div>
          )}
        </div>
      </main>
    </div>
  )
}
