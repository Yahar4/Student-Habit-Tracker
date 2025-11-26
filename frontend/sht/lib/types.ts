export interface User {
  id: string
  email: string
  username: string
  created_at: string
}

export interface Habit {
  id: string
  user_id: string
  title: string
  start_date: string
  active: boolean
  current_streak: number
  longest_streak: number
  last_completed?: string | null
  created_at: string
  updated_at: string
  deleted_at?: string | null
}

export interface HabitCompletion {
  habit_id: string
  date: string
  completed: boolean
}

export interface AuthResponse {
  token: string
  user: User
}

export interface ApiError {
  error: string
  message?: string
}

export interface GetUserHabitsResponse {
  habits_list: Habit[]
}

export interface DashboardStats {
  heatmap: { [date: string]: number }
  stats: {
    total_completions: number
    total_days: number
    current_streak: number
  }
  year: number
}

