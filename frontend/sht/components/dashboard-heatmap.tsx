"use client"

import { useMemo } from "react"
import { cn } from "@/lib/utils"

interface DashboardHeatmapProps {
  heatmap: { [date: string]: number }
  year?: number
}

export function DashboardHeatmap({ heatmap, year = new Date().getFullYear() }: DashboardHeatmapProps) {
  const weeks = useMemo(() => {
    const weeks: { date: Date; count: number }[][] = []
    let currentWeek: { date: Date; count: number }[] = []

    // Start from January 1st of the given year
    const startDate = new Date(year, 0, 1)
    const dayOfWeek = startDate.getDay()
    const firstDay = new Date(startDate)
    firstDay.setDate(startDate.getDate() - dayOfWeek)

    // Get the last day of the year
    const endDate = new Date(year, 11, 31)
    const endDayOfWeek = endDate.getDay()
    const lastDay = new Date(endDate)
    lastDay.setDate(endDate.getDate() + (6 - endDayOfWeek))

    // Iterate through all days
    const currentDate = new Date(firstDay)
    while (currentDate <= lastDay) {
      const dateStr = currentDate.toISOString().split("T")[0]
      const count = heatmap[dateStr] || 0

      currentWeek.push({ date: new Date(currentDate), count })

      if (currentWeek.length === 7) {
        weeks.push(currentWeek)
        currentWeek = []
      }

      currentDate.setDate(currentDate.getDate() + 1)
    }

    if (currentWeek.length > 0) {
      weeks.push(currentWeek)
    }

    return weeks
  }, [heatmap, year])

  const getIntensity = (count: number) => {
    if (count === 0) return "bg-muted/30"
    if (count === 1) return "bg-primary/30"
    if (count === 2) return "bg-primary/60"
    return "bg-primary"
  }

  const months = ["Jan", "Feb", "Mar", "Apr", "May", "Jun", "Jul", "Aug", "Sep", "Oct", "Nov", "Dec"]

  return (
    <div className="space-y-4">
      <div className="overflow-x-auto pb-4">
        <div className="inline-flex gap-0.5">
          {weeks.map((week, weekIndex) => (
            <div key={weekIndex} className="flex flex-col gap-0.5">
              {week[0].date.getDate() <= 7 && (
                <div className="h-5 flex items-center px-2 text-xs font-medium text-muted-foreground">
                  {months[week[0].date.getMonth()]}
                </div>
              )}
              {week.map((day, dayIndex) => (
                <div
                  key={dayIndex}
                  className={cn(
                    "w-4 h-4 rounded-sm transition-all hover:scale-110 cursor-pointer border border-border/20",
                    getIntensity(day.count),
                  )}
                  title={`${day.date.toLocaleDateString()} - ${day.count} habit${day.count !== 1 ? "s" : ""} completed`}
                />
              ))}
            </div>
          ))}
        </div>
      </div>

      <div className="flex items-center gap-2 text-xs text-muted-foreground mt-6">
        <span>Less</span>
        <div className="flex gap-1">
          <div className="w-3 h-3 rounded-sm bg-muted/30 border border-border/20" />
          <div className="w-3 h-3 rounded-sm bg-primary/30 border border-border/20" />
          <div className="w-3 h-3 rounded-sm bg-primary/60 border border-border/20" />
          <div className="w-3 h-3 rounded-sm bg-primary border border-border/20" />
        </div>
        <span>More</span>
      </div>
    </div>
  )
}

