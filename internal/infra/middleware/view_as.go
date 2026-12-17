package middleware

import (
	"context"
	"net/http"
	"strings"
	"sync"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/hamp/booking-sport/internal/domain"
	"go.mongodb.org/mongo-driver/bson/primitive"
)

// ViewCenterHeader permite a un superadmin consultar el panel de un centro.
const ViewCenterHeader = "X-View-Center-Id"

// ViewAsCenterContextKey expone en el contexto Gin el centro visto.
const ViewAsCenterContextKey = "view_as_center_id"

const viewAsAuditTTL = 15 * time.Minute

// CenterFinder obtiene un centro por id.
type CenterFinder interface {
	FindByID(ctx context.Context, id primitive.ObjectID) (*domain.SportCenter, error)
}

// ViewAsAuditFunc registra una acción realizada por un superadmin en modo
// "ver como centro": lecturas y escrituras permitidas.
type ViewAsAuditFunc func(ctx context.Context, actorID, actorEmail, centerID, action, entityType, entityID, ip string)

var (
	viewAsAuditMu   sync.Mutex
	viewAsAuditSeen = map[string]time.Time{}
)

func shouldAuditViewAs(actorID, centerID string) bool {
	key := actorID + "|" + centerID
	now := time.Now()
	viewAsAuditMu.Lock()
	defer viewAsAuditMu.Unlock()
	if t, ok := viewAsAuditSeen[key]; ok && now.Sub(t) < viewAsAuditTTL {
		return false
	}
	viewAsAuditSeen[key] = now
	return true
}

// spacePathSegments devuelve los segmentos después de /api/admin/spaces.
// Devuelve (nil, true) para la colección (/api/admin/spaces).
func spacePathSegments(path string) ([]string, bool) {
	if path == "/api/admin/spaces" {
		return nil, true
	}
	const prefix = "/api/admin/spaces/"
	if !strings.HasPrefix(path, prefix) {
		return nil, false
	}
	rest := strings.TrimPrefix(path, prefix)
	if rest == "" || strings.HasSuffix(rest, "/") {
		return nil, false
	}
	segs := strings.Split(rest, "/")
	for _, s := range segs {
		if s == "" {
			return nil, false
		}
	}
	return segs, true
}

// isAllowedViewAsWrite acota las escrituras del superadmin en modo "ver como
// centro" a la gestión de espacios/canchas (CRUD y su configuración de
// horarios, excepciones y bloqueos).
func isAllowedViewAsWrite(method, path string) bool {
	if method == http.MethodGet {
		return false
	}
	segs, ok := spacePathSegments(path)
	if !ok {
		return false
	}
	if segs == nil {
		return method == http.MethodPost
	}
	switch len(segs) {
	case 1:
		return method == http.MethodPut || method == http.MethodDelete
	case 2:
		return (segs[1] == "schedule" && method == http.MethodPut) ||
			(segs[1] == "blocks" && method == http.MethodPost)
	case 3:
		return (segs[1] == "schedule" && segs[2] == "exceptions" && method == http.MethodPost) ||
			(segs[1] == "blocks" && method == http.MethodDelete)
	case 4:
		return segs[1] == "schedule" && segs[2] == "exceptions" &&
			(method == http.MethodPut || method == http.MethodDelete)
	default:
		return false
	}
}

func viewAsWriteAction(method, path string) string {
	segs, ok := spacePathSegments(path)
	if !ok || segs == nil {
		if method == http.MethodPost {
			return "center.space_create"
		}
		return "center.space_write"
	}
	if len(segs) == 1 {
		switch method {
		case http.MethodPut:
			return "center.space_update"
		case http.MethodDelete:
			return "center.space_delete"
		}
		return "center.space_write"
	}
	if len(segs) >= 3 && segs[1] == "schedule" && segs[2] == "exceptions" {
		switch method {
		case http.MethodPost:
			return "center.space_exception_create"
		case http.MethodPut:
			return "center.space_exception_update"
		case http.MethodDelete:
			return "center.space_exception_delete"
		}
	}
	if segs[1] == "blocks" {
		switch method {
		case http.MethodPost:
			return "center.space_block_create"
		case http.MethodDelete:
			return "center.space_block_delete"
		}
	}
	if segs[1] == "schedule" {
		return "center.space_schedule_update"
	}
	return "center.space_write"
}

// SuperAdminViewAs deja que un superadmin lea los endpoints /api/admin/* de un
// centro enviando X-View-Center-Id y, además, gestione los espacios/canchas del
// centro (CRUD y horarios). El resto de escrituras sigue bloqueado. Se hace
// pasar por un usuario del centro para que los handlers resuelvan ese centro,
// y el ID del centro visto queda fijado en el contexto de la petición para
// impedir operaciones sobre otro centro. Debe ir después del middleware de
// autenticación.
func SuperAdminViewAs(resolver RoleResolver, centers CenterFinder, audit ViewAsAuditFunc) gin.HandlerFunc {
	return func(c *gin.Context) {
		raw := strings.TrimSpace(c.GetHeader(ViewCenterHeader))
		if raw == "" || !strings.HasPrefix(c.Request.URL.Path, "/api/admin/") {
			c.Next()
			return
		}

		uid, _ := c.Get("user_id")
		actorID, _ := uid.(string)
		if !isSuperAdminRequest(c, resolver, actorID) {
			c.AbortWithStatusJSON(http.StatusForbidden, gin.H{"error": "superadmin role required"})
			return
		}

		isWrite := c.Request.Method != http.MethodGet
		if isWrite && !isAllowedViewAsWrite(c.Request.Method, c.Request.URL.Path) {
			c.AbortWithStatusJSON(http.StatusForbidden, gin.H{"error": "modo solo lectura: el superadmin no puede modificar datos del centro"})
			return
		}

		id, err := primitive.ObjectIDFromHex(raw)
		if err != nil {
			c.AbortWithStatusJSON(http.StatusBadRequest, gin.H{"error": "center_id inválido"})
			return
		}
		center, err := centers.FindByID(c.Request.Context(), id)
		if err != nil || center == nil {
			c.AbortWithStatusJSON(http.StatusNotFound, gin.H{"error": "centro deportivo no encontrado"})
			return
		}
		if len(center.Users) == 0 {
			c.AbortWithStatusJSON(http.StatusNotFound, gin.H{"error": "el centro no tiene administradores asociados"})
			return
		}

		email, _ := c.Get("user_email")
		actorEmail, _ := email.(string)
		c.Request = c.Request.WithContext(domain.WithViewAsCenterID(c.Request.Context(), center.ID))

		if !isWrite && audit != nil && shouldAuditViewAs(actorID, center.ID.Hex()) {
			audit(c.Request.Context(), actorID, actorEmail, center.ID.Hex(), "center.view_as", "sport_center", center.ID.Hex(), c.ClientIP())
		}

		c.Set("view_as_superadmin", true)
		c.Set("view_as_actor_id", actorID)
		c.Set(ViewAsCenterContextKey, center.ID.Hex())
		c.Set("user_id", center.Users[0])

		c.Next()

		if isWrite && c.Writer.Status() < 400 && audit != nil {
			entityID := c.Param("id")
			if entityID == "" {
				entityID = c.GetString("view_as_entity_id")
			}
			if entityID == "" {
				entityID = center.ID.Hex()
			}
			audit(c.Request.Context(), actorID, actorEmail, center.ID.Hex(), viewAsWriteAction(c.Request.Method, c.Request.URL.Path), "space", entityID, c.ClientIP())
		}
	}
}

func isSuperAdminRequest(c *gin.Context, resolver RoleResolver, userID string) bool {
	if IsSuperAdmin(c) {
		return true
	}
	if resolver != nil && userID != "" {
		roles := resolveRoles(c.Request.Context(), resolver, userID)
		if containsRole(roles, SuperAdminRole) {
			c.Set("user_roles", roles)
			return true
		}
	}
	return false
}
