package envs

import (
	"os"
)

var (
	JWTSecret     = os.Getenv("JWT_SECRET")
	RefreshSecret = os.Getenv("REFRESH_SECRET")
)
