package middleware

import (
    "github.com/gin-gonic/gin"
    "github.com/golang-jwt/jwt/v5"
    "strings"
    "net/http"
)

func AuthMiddleware() gin.HandlerFunc {
    return func(c *gin.Context) {
        auth := c.GetHeader("Authorization")

        if auth == "" {
            c.JSON(http.StatusUnauthorized, gin.H{"error": "no token"})
            c.Abort()
            return
        }

        tokenString := strings.Split(auth, " ")[1]

        token, _ := jwt.Parse(tokenString, func(t *jwt.Token) (interface{}, error) {
            return []byte("secret"), nil
        })

        claims := token.Claims.(jwt.MapClaims)

        c.Set("user_id", claims["user_id"])
        c.Set("role", claims["role"])
        c.Set("tenant_id", claims["tenant_id"])

        c.Next()
    }
}