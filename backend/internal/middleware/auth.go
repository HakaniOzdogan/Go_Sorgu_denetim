package middleware

import (
	"net/http"
	"strings"

	"github.com/gin-gonic/gin"

	"sorgu-denetim-backend/internal/auth"
)

// contextKey, gin.Context içine yazdığımız değerin anahtarı.
// Sabit bir string kullanıyoruz ki tüm handler'lar aynı anahtarla okusun.
const claimsContextKey = "claims"

// RequireAuth, "Authorization: Bearer <token>" header'ını doğrulayan bir
// middleware üretir. Token geçersizse isteği 401 ile keser (c.Abort).
func RequireAuth(jwtSecret string) gin.HandlerFunc {
	return func(c *gin.Context) {
		header := c.GetHeader("Authorization")
		const prefix = "Bearer "
		if !strings.HasPrefix(header, prefix) {
			c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{"error": "Authorization header eksik veya hatalı"})
			return
		}

		tokenString := strings.TrimPrefix(header, prefix)
		claims, err := auth.ParseToken(jwtSecret, tokenString)
		if err != nil {
			c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{"error": "geçersiz veya süresi dolmuş token"})
			return
		}

		c.Set(claimsContextKey, claims)
		c.Next()
	}
}

// RequireRole, sadece belirtilen role sahip kullanıcıların geçmesine izin
// veren bir middleware üretir. RequireAuth'tan SONRA route'a eklenmelidir.
func RequireRole(role string) gin.HandlerFunc {
	return func(c *gin.Context) {
		claims, ok := CurrentUser(c)
		if !ok || claims.Role != role {
			c.AbortWithStatusJSON(http.StatusForbidden, gin.H{"error": "bu işlem için yetkiniz yok"})
			return
		}
		c.Next()
	}
}

// CurrentUser, RequireAuth tarafından context'e yazılan Claims'i okur.
func CurrentUser(c *gin.Context) (*auth.Claims, bool) {
	value, exists := c.Get(claimsContextKey)
	if !exists {
		return nil, false
	}
	claims, ok := value.(*auth.Claims)
	return claims, ok
}
