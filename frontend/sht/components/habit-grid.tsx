"use client"

import { useMemo } from "react"
import { cn } from "@/lib/utils"

interface HabitGridProps {
  completions: { date: string; completed: boolean }[]
  color?: string
}

export function HabitGrid({ completions, color = "#22c55e" }: HabitGridProps) {
  const weeks = useMemo(() => {
    const today = new Date()
    const startDate = new Date(today)
    startDate.setDate(today.getDate() - 364) // Show last 52 weeks

    const completionMap = new Map(completions.map((c) => [c.date, c.completed]))

    const weeksArray: { date: Date; completed: boolean }[][] = []
    let currentWeek: { date: Date; completed: boolean }[] = []

    // Start from the first day of the week
    const firstDay = new Date(startDate)
    const dayOfWeek = firstDay.getDay()
    firstDay.setDate(firstDay.getDate() - dayOfWeek)

    for (let i = 0; i < 371; i++) {
      const date = new Date(firstDay)
      date.setDate(firstDay.getDate() + i)

      const dateStr = date.toISOString().split("T")[0]
      const completed = completionMap.get(dateStr) || false

      currentWeek.push({ date, completed })

      if (currentWeek.length === 7) {
        weeksArray.push(currentWeek)
        currentWeek = []
      }
    }

    if (currentWeek.length > 0) {
      weeksArray.push(currentWeek)
    }

    return weeksArray
  }, [completions])

  const getIntensity = (completed: boolean) => {
    if (!completed) return "bg-muted"
    return "bg-primary"
  }

  return (
    <div className="overflow-x-auto pb-4">
      <div className="inline-flex gap-1">
        {weeks.map((week, weekIndex) => (
          <div key={weekIndex} className="flex flex-col gap-1">
            {week.map((day, dayIndex) => (
              <div
                key={dayIndex}
                className={cn(
                  "w-3 h-3 rounded-sm transition-colors",
                  getIntensity(day.completed),
                  day.completed && "hover:opacity-80",
                )}
                title={`${day.date.toLocaleDateString()} - ${day.completed ? "Completed" : "Not completed"}`}
              />
            ))}
          </div>
        ))}
      </div>
      <div className="flex items-center gap-2 mt-4 text-xs text-muted-foreground">
        <span>Less</span>
        <div className="flex gap-1">
          <div className="w-3 h-3 rounded-sm bg-muted" />
          <div className="w-3 h-3 rounded-sm bg-primary/30" />
          <div className="w-3 h-3 rounded-sm bg-primary/60" />
          <div className="w-3 h-3 rounded-sm bg-primary" />
        </div>
        <span>More</span>
      </div>
    </div>
  )
}
