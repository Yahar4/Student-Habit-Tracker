"use client"

import { useMemo } from "react"
import { cn } from "@/lib/utils"

interface DashboardHeatmapProps {
  heatmap: { [date: string]: number }
  year?: number
}

export function DashboardHeatmap({ heatmap, year = new Date().getFullYear() }: DashboardHeatmapProps) {
  const { weeks, monthLabels } = useMemo(() => {
    const weeks: { date: Date; count: number }[][] = []
    let currentWeek: { date: Date; count: number }[] = []
    const monthLabels: { month: string; position: number }[] = []

    const startDate = new Date(year, 0, 1)
    const dayOfWeek = startDate.getDay()
    const startOffset = dayOfWeek === 0 ? 6 : dayOfWeek - 1
    
    const firstDay = new Date(startDate)
    firstDay.setDate(startDate.getDate() - startOffset)

    const endDate = new Date(year, 11, 31)
    const endDayOfWeek = endDate.getDay()
    const endOffset = endDayOfWeek === 0 ? 0 : 7 - endDayOfWeek
    
    const lastDay = new Date(endDate)
    lastDay.setDate(endDate.getDate() + endOffset)

    let currentMonth = -1
    const currentDate = new Date(firstDay)
    let weekIndex = 0
    
    while (currentDate <= lastDay) {
      const isInYear = currentDate >= startDate && currentDate <= endDate
      const month = currentDate.getMonth()
      
      if (isInYear && month !== currentMonth) {
        monthLabels.push({ 
          month: ["Jan", "Feb", "Mar", "Apr", "May", "Jun", "Jul", "Aug", "Sep", "Oct", "Nov", "Dec"][month],
          position: weekIndex
        })
        currentMonth = month
      }

      const dateStr = currentDate.toISOString().split("T")[0]
      const count = isInYear ? (heatmap[dateStr] || 0) : 0

      currentWeek.push({ 
        date: new Date(currentDate), 
        count 
      })

      if (currentWeek.length === 7) {
        weeks.push(currentWeek)
        currentWeek = []
        weekIndex++
      }

      currentDate.setDate(currentDate.getDate() + 1)
    }

    if (currentWeek.length > 0) {
      weeks.push(currentWeek)
    }

    return { weeks, monthLabels }
  }, [heatmap, year])

    const getIntensity = (count: number) => {
        if (count === 0) return "bg-muted/70"
        if (count === 1) return "bg-primary/70"
        if (count === 2) return "bg-primary/90"
        if (count === 3) return "bg-primary"
        return "bg-primary border-2 border-primary-foreground/30"
    }


  const getTooltipText = (day: { date: Date; count: number }) => {
    const isCurrentYear = day.date.getFullYear() === year
    if (!isCurrentYear) return ""
    
    const dateStr = day.date.toLocaleDateString('en-US', { 
      month: 'short', 
      day: 'numeric', 
      year: 'numeric' 
    })
    return `${dateStr} - ${day.count} habit${day.count !== 1 ? "s" : ""} completed`
  }

  const isDateInYear = (date: Date) => {
    return date.getFullYear() === year
  }

  return (
    <div className="space-y-4">
      <div className="overflow-x-auto pb-4">
        <div className="flex mb-2 ml-8" style={{ minWidth: `${weeks.length * 18}px` }}>
          {monthLabels.map(({ month, position }, index) => (
            <div
              key={index}
              className="absolute text-xs font-medium text-muted-foreground whitespace-nowrap"
              style={{ 
                left: `${position * 18 + 8}px`,
                position: 'relative'
              }}
            >
              {month}
            </div>
          ))}
        </div>
        
        <div className="flex items-start">
          <div className="flex flex-col mr-2">
            {["Mon", "Tue", "Wed", "Thu", "Fri", "Sat", "Sun"].map((day) => (
              <div key={day} className="text-xs text-muted-foreground h-6 flex items-center">
                {day}
              </div>
            ))}
          </div>
          
          <div className="inline-flex gap-1">
            {weeks.map((week, weekIndex) => (
              <div key={weekIndex} className="flex flex-col gap-1">
                {week.map((day, dayIndex) => {
                  const inYear = isDateInYear(day.date)
                  return (
                    <div
                      key={dayIndex}
                      className={cn(
                        "w-5 h-5 rounded-sm transition-all hover:scale-110 cursor-pointer border",
                        inYear ? getIntensity(day.count) : "bg-transparent border-border/10",
                        day.count === 0 && inYear && "border-border/20"
                      )}
                      title={getTooltipText(day)}
                      aria-label={getTooltipText(day)}
                    />
                  )
                })}
              </div>
            ))}
          </div>
        </div>
      </div>

      <div className="flex items-center justify-center gap-3 text-xs text-muted-foreground mt-6">
        <span className="text-xs">Less</span>
        <div className="flex gap-1">
          <div className="w-4 h-4 rounded-sm bg-muted/30 border border-border/20" />
          <div className="w-4 h-4 rounded-sm bg-primary/30 border border-border/20" />
          <div className="w-4 h-4 rounded-sm bg-primary/60 border border-border/20" />
          <div className="w-4 h-4 rounded-sm bg-primary border border-border/20" />
        </div>
        <span className="text-xs">More</span>
      </div>
    </div>
  )
}
