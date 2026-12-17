package middleware

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gin-gonic/gin"
	"github.com/hamp/booking-sport/internal/domain"
	"go.mongodb.org/mongo-driver/bson/primitive"
)

type fakeCenters struct{ center *domain.SportCenter }

func (f fakeCenters) FindByID(_ context.Context, id primitive.ObjectID) (*domain.SportCenter, error) {
	if f.center != nil && f.center.ID == id {
		return f.center, nil
	}
	return nil, nil
}

func TestSuperAdminViewAs(t *testing.T) {
	gin.SetMode(gin.TestMode)
	center := &domain.SportCenter{ID: primitive.NewObjectID(), Users: []string{"auth0|owner"}}
	other := primitive.NewObjectID().Hex()

	cases := []struct {
		name     string
		roles    []string
		method   string
		header   string
		want     int
		wantUser string
	}{
		{"sin header no cambia usuario", []string{"administrator"}, "GET", "", 200, "auth0|me"},
		{"superadmin lee el centro", []string{"superadmin"}, "GET", center.ID.Hex(), 200, "auth0|owner"},
		{"superadmin no escribe en rutas ajenas a espacios", []string{"superadmin"}, "POST", center.ID.Hex(), 403, ""},
		{"admin con header recibe 403", []string{"administrator"}, "GET", center.ID.Hex(), 403, ""},
		{"centro inexistente", []string{"superadmin"}, "GET", other, 404, ""},
		{"id inválido", []string{"superadmin"}, "GET", "xyz", 400, ""},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			r := gin.New()
			r.Use(func(c *gin.Context) {
				c.Set("user_id", "auth0|me")
				c.Set("user_roles", tc.roles)
			})
			r.Use(SuperAdminViewAs(nil, fakeCenters{center}, nil))
			var got string
			h := func(c *gin.Context) { got = c.GetString("user_id"); c.Status(http.StatusOK) }
			r.GET("/api/admin/x", h)
			r.POST("/api/admin/x", h)
			req := httptest.NewRequest(tc.method, "/api/admin/x", nil)
			if tc.header != "" {
				req.Header.Set(ViewCenterHeader, tc.header)
			}
			w := httptest.NewRecorder()
			r.ServeHTTP(w, req)
			if w.Code != tc.want {
				t.Fatalf("got %d want %d", w.Code, tc.want)
			}
			if tc.want == 200 && got != tc.wantUser {
				t.Fatalf("user_id %q want %q", got, tc.wantUser)
			}
		})
	}
}

func TestSuperAdminViewAsAllowsSpaceWrites(t *testing.T) {
	gin.SetMode(gin.TestMode)
	center := &domain.SportCenter{ID: primitive.NewObjectID(), Users: []string{"auth0|owner"}}
	spaceID := primitive.NewObjectID().Hex()
	itemID := primitive.NewObjectID().Hex()
	createdID := primitive.NewObjectID().Hex()

	type auditEvent struct {
		action, entityType, entityID string
	}
	cases := []struct {
		name       string
		method     string
		path       string
		want       int
		wantAction string
		wantEntity string
		setEntity  bool
	}{
		{"crear espacio", http.MethodPost, "/api/admin/spaces", http.StatusOK, "center.space_create", createdID, true},
		{"actualizar espacio", http.MethodPut, "/api/admin/spaces/" + spaceID, http.StatusOK, "center.space_update", spaceID, false},
		{"eliminar espacio", http.MethodDelete, "/api/admin/spaces/" + spaceID, http.StatusOK, "center.space_delete", spaceID, false},
		{"guardar horario", http.MethodPut, "/api/admin/spaces/" + spaceID + "/schedule", http.StatusOK, "center.space_schedule_update", spaceID, false},
		{"crear excepción", http.MethodPost, "/api/admin/spaces/" + spaceID + "/schedule/exceptions", http.StatusOK, "center.space_exception_create", spaceID, false},
		{"actualizar excepción", http.MethodPut, "/api/admin/spaces/" + spaceID + "/schedule/exceptions/" + itemID, http.StatusOK, "center.space_exception_update", spaceID, false},
		{"eliminar excepción", http.MethodDelete, "/api/admin/spaces/" + spaceID + "/schedule/exceptions/" + itemID, http.StatusOK, "center.space_exception_delete", spaceID, false},
		{"crear bloqueo", http.MethodPost, "/api/admin/spaces/" + spaceID + "/blocks", http.StatusOK, "center.space_block_create", spaceID, false},
		{"eliminar bloqueo", http.MethodDelete, "/api/admin/spaces/" + spaceID + "/blocks/" + itemID, http.StatusOK, "center.space_block_delete", spaceID, false},
		{"método no permitido en espacio", http.MethodPatch, "/api/admin/spaces/" + spaceID, http.StatusForbidden, "", "", false},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			var events []auditEvent
			audit := func(_ context.Context, _, _, _, action, entityType, entityID, _ string) {
				events = append(events, auditEvent{action: action, entityType: entityType, entityID: entityID})
			}
			r := gin.New()
			r.Use(func(c *gin.Context) {
				c.Set("user_id", "auth0|sa-"+tc.name)
				c.Set("user_roles", []string{"superadmin"})
			})
			r.Use(SuperAdminViewAs(nil, fakeCenters{center}, audit))

			h := func(c *gin.Context) {
				if c.GetString("user_id") != "auth0|owner" {
					t.Errorf("user_id inesperado: %q", c.GetString("user_id"))
				}
				if c.GetString(ViewAsCenterContextKey) != center.ID.Hex() {
					t.Errorf("view_as_center_id inesperado: %q", c.GetString(ViewAsCenterContextKey))
				}
				if got, ok := domain.ViewAsCenterID(c.Request.Context()); !ok || got != center.ID {
					t.Errorf("centro en request context inesperado: %v %v", got, ok)
				}
				if tc.setEntity {
					c.Set("view_as_entity_id", createdID)
				}
				c.Status(http.StatusOK)
			}

			r.Handle(http.MethodPost, "/api/admin/spaces", h)
			r.Handle(http.MethodPut, "/api/admin/spaces/:id", h)
			r.Handle(http.MethodDelete, "/api/admin/spaces/:id", h)
			r.Handle(http.MethodPatch, "/api/admin/spaces/:id", h)
			r.Handle(http.MethodPut, "/api/admin/spaces/:id/schedule", h)
			r.Handle(http.MethodPost, "/api/admin/spaces/:id/schedule/exceptions", h)
			r.Handle(http.MethodPut, "/api/admin/spaces/:id/schedule/exceptions/:exceptionId", h)
			r.Handle(http.MethodDelete, "/api/admin/spaces/:id/schedule/exceptions/:exceptionId", h)
			r.Handle(http.MethodPost, "/api/admin/spaces/:id/blocks", h)
			r.Handle(http.MethodDelete, "/api/admin/spaces/:id/blocks/:blockId", h)

			req := httptest.NewRequest(tc.method, tc.path, nil)
			req.Header.Set(ViewCenterHeader, center.ID.Hex())
			w := httptest.NewRecorder()
			r.ServeHTTP(w, req)

			if w.Code != tc.want {
				t.Fatalf("got %d want %d (body: %s)", w.Code, tc.want, w.Body.String())
			}
			if tc.want == http.StatusForbidden {
				if len(events) != 0 {
					t.Fatalf("no debía auditar una escritura rechazada: %+v", events)
				}
				return
			}
			var found bool
			for _, e := range events {
				if e.action == tc.wantAction && e.entityType == "space" && e.entityID == tc.wantEntity {
					found = true
				}
			}
			if !found {
				t.Fatalf("no se encontró evento de auditoría %q/%q/%q en %+v", tc.wantAction, "space", tc.wantEntity, events)
			}
		})
	}
}
