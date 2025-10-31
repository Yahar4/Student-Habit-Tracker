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
  description?: string
  color?: string
  created_at: string
  updated_at: string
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
