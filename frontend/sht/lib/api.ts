const API_BASE_URL = process.env.NEXT_PUBLIC_API_URL || "http://localhost:8080/api/v1"

export class ApiClient {
  private getAuthToken(): string | null {
    if (typeof window === "undefined") return null
    return localStorage.getItem("auth_token")
  }

  private async request<T>(endpoint: string, options: RequestInit = {}): Promise<T> {
    const token = this.getAuthToken()
    const headers: HeadersInit = {
      "Content-Type": "application/json",
      ...options.headers,
    }

    if (token) {
      headers["Authorization"] = `Bearer ${token}`
    }

    const response = await fetch(`${API_BASE_URL}${endpoint}`, {
      ...options,
      headers,
    })

    if (!response.ok) {
      const error = await response.json().catch(() => ({ error: "Request failed" }))
      throw new Error(error.error || error.message || "Request failed")
    }

    return response.json()
  }

  // Auth endpoints
  async register(email: string, username: string, password: string) {
    return this.request<{ token: string; user: any }>("/auth/register", {
      method: "POST",
      body: JSON.stringify({ email, username, password }),
    })
  }

  async login(email: string, password: string) {
    return this.request<{ token: string; user: any }>("/auth/login", {
      method: "POST",
      body: JSON.stringify({ email, password }),
    })
  }

  async logout() {
    return this.request("/auth/logout", { method: "POST" })
  }

  // Profile endpoints
  async getProfile() {
    return this.request<any>("/profile")
  }

  async updateUser(id: string, data: { email?: string; username?: string }) {
    return this.request(`/user/${id}`, {
      method: "PUT",
      body: JSON.stringify(data),
    })
  }

  async deleteUser(id: string) {
    return this.request(`/user/${id}`, { method: "DELETE" })
  }

  // Habit endpoints
  async createHabit(data: { title: string; description?: string; color?: string }) {
    return this.request<any>("/habits", {
      method: "POST",
      body: JSON.stringify(data),
    })
  }

  async getHabits() {
    return this.request<any[]>("/habits")
  }

  async updateHabit(id: string, data: { title?: string; description?: string; color?: string }) {
    return this.request(`/habits/${id}`, {
      method: "PUT",
      body: JSON.stringify(data),
    })
  }

  async deleteHabit(id: string) {
    return this.request(`/habits/${id}`, { method: "DELETE" })
  }

  async toggleHabitCompletion(id: string) {
    return this.request(`/habits/${id}/toggle`, { method: "POST" })
  }
}

export const api = new ApiClient()
