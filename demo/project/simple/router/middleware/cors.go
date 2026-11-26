package middleware

import (
	"github.com/aarioai/aago/aa/httpsvr"
)

var CORS = httpsvr.CORS(httpsvr.CORSOptions{
	AllowedOrigins:   []string{"*"},
	AllowedMethods:   []string{"HEAD", "GET", "POST", "PUT", "PATCH", "DELETE"},
	AllowedHeaders:   []string{"*"},
	ExposedHeaders:   []string{"*"},
	MaxAge:           300,
	AllowCredentials: true,
})
