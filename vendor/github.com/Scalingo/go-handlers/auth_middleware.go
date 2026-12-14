package handlers

import (
	"encoding/json"
	"fmt"
	"net/http"

	"github.com/Scalingo/go-utils/errors/v3"
)

const invalidAuthError = "invalid auth"

func AuthMiddleware(check func(user, password string) bool) MiddlewareFunc {
	return MiddlewareFunc(func(handler HandlerFunc) HandlerFunc {
		return func(res http.ResponseWriter, req *http.Request, vars map[string]string) error {
			ctx := req.Context()
			auth := req.Header.Get("Authorization")
			if auth == "" {
				res.WriteHeader(401)
				return errors.New(ctx, "no authentication provided")
			}

			httpUser, httpPassword, ok := req.BasicAuth()
			if !ok {
				res.WriteHeader(401)
				return errors.New(ctx, "invalid basic authentication header")
			}

			if !check(httpUser, httpPassword) {
				res.WriteHeader(401)
				if req.Header.Get("Content-Type") == "application/json" {
					_ = json.NewEncoder(res).Encode(&(map[string]string{"error": invalidAuthError}))
				} else {
					_, _ = fmt.Fprintln(res, invalidAuthError)
				}
				return nil
			}
			return handler(res, req, vars)
		}
	})
}
