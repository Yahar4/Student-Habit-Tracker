"use client"

import { useEffect, useState } from "react"
import { useRouter } from "next/navigation"
import Link from "next/link"
import { Button } from "@/components/ui/button"
import { CheckCircle2, User, LogOut } from "lucide-react"
import { HabitCard } from "@/components/habit-card"
import { CreateHabitDialog } from "@/components/create-habit-dialog"
import { api } from "@/lib/api"
import { isAuthenticated } from "@/lib/auth"

export default function DashboardPage() {
  const router = useRouter()
  const [habits, setHabits] = useState<any[]>([])
  const [loading, setLoading] = useState(true)
  const [user, setUser] = useState<any>(null)

  useEffect(() => {
    if (!isAuthenticated()) {
      router.push("/auth/signin")
      return
    }

    loadData()
  }, [router])

  const loadData = async () => {
    try {
      const [profileData, habitsData] = await Promise.all([api.getProfile(), api.getHabits()])
      setUser(profileData)
      setHabits(habitsData)
    } catch (error) {
      console.error("Failed to load data:", error)
    } finally {
      setLoading(false)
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
      {/* Header */}
      <header className="border-b border-border">
        <div className="container mx-auto px-4 py-4 flex items-center justify-between">
          <div className="flex items-center gap-2">
            <CheckCircle2 className="h-6 w-6 text-primary" />
            <span className="text-xl font-semibold text-foreground">HabitTrack</span>
          </div>
          <nav className="flex items-center gap-4">
            <Link href="/profile">
              <Button variant="ghost" className="text-muted-foreground hover:text-foreground">
                <User className="h-4 w-4 mr-2" />
                Profile
              </Button>
            </Link>
            <Link href="/auth/logout">
              <Button variant="ghost" className="text-muted-foreground hover:text-foreground">
                <LogOut className="h-4 w-4 mr-2" />
                Logout
              </Button>
            </Link>
          </nav>
        </div>
      </header>

      {/* Main Content */}
      <main className="container mx-auto px-4 py-8">
        <div className="max-w-6xl mx-auto">
          {/* Welcome Section */}
          <div className="mb-8">
            <h1 className="text-3xl font-bold text-foreground mb-2">Welcome back, {user?.username || "Student"}</h1>
            <p className="text-muted-foreground">Track your habits and build consistency</p>
          </div>

          {/* Actions */}
          <div className="flex items-center justify-between mb-6">
            <h2 className="text-xl font-semibold text-foreground">Your Habits</h2>
            <CreateHabitDialog onHabitCreated={loadData} />
          </div>

          {/* Habits List */}
          {habits.length === 0 ? (
            <div className="text-center py-12">
              <p className="text-muted-foreground mb-4">You haven't created any habits yet</p>
              <CreateHabitDialog onHabitCreated={loadData} />
            </div>
          ) : (
            <div className="grid gap-6">
              {habits.map((habit) => (
                <HabitCard key={habit.id} habit={habit} onUpdate={loadData} />
              ))}
            </div>
          )}
        </div>
      </main>
    </div>
  )
}
