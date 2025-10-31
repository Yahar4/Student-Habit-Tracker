"use client"

import { useEffect } from "react"
import { useRouter } from "next/navigation"
import { removeAuthToken } from "@/lib/auth"
import { api } from "@/lib/api"

export default function LogoutPage() {
  const router = useRouter()

  useEffect(() => {
    const logout = async () => {
      try {
        await api.logout()
      } catch (error) {
        console.error("Logout error:", error)
      } finally {
        removeAuthToken()
        router.push("/")
      }
    }

    logout()
  }, [router])

  return (
    <div className="min-h-screen bg-background flex items-center justify-center">
      <p className="text-muted-foreground">Logging out...</p>
    </div>
  )
}
