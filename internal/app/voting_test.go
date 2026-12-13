package app

import (
	"context"
	"net/http"
	"testing"

	userstore "github.com/nasus20202/atu-ekartoteka/internal/users/store"
)

func TestAwaitingVotingsThroughTheServer(t *testing.T) {
	c, db := newAuthServer(t)
	const password = "Password123!"

	c.do(http.MethodGet, "/api/votings/awaiting", "").expect(http.StatusUnauthorized, `{"code":"unauthenticated","message":"You must be signed in"}`)

	// A first admin is approved; the second account waits for approval.
	c.do(http.MethodPost, "/api/auth/register", `{"email":"boss@example.com","password":"`+password+`","isFirstAdmin":true}`).expect(http.StatusOK, "")
	c.do(http.MethodGet, "/api/votings/awaiting", "").expect(http.StatusOK, `{"count":0}`)
	c.do(http.MethodPost, "/api/auth/logout", "").expect(http.StatusNoContent, "")
	c.do(http.MethodPost, "/api/auth/register", `{"email":"new@example.com","password":"`+password+`","isFirstAdmin":false}`).expect(http.StatusOK, "")
	c.do(http.MethodGet, "/api/votings/awaiting", "").
		expect(http.StatusForbidden, `{"code":"forbidden","message":"Forbidden"}`)

	ctx := context.Background()
	for _, sql := range []string{
		`UPDATE "User" SET status = 'APPROVED' WHERE email = 'new@example.com'`,
		`INSERT INTO "HomeownersAssociation" (id, "externalId", name, "updatedAt") VALUES ('h', 'h', 'H', now())`,
		`INSERT INTO "Apartment" (id, number, "homeownersAssociationId", "userId", "externalApartmentId", "externalOwnerId", "updatedAt")
			SELECT 'a', '1', 'h', id, 'a', 'a', now() FROM "User" WHERE email = 'new@example.com'`,
		`INSERT INTO "Voting" (id, "hoaId", title, status, "updatedAt") VALUES ('v', 'h', 'V', 'ACTIVE', now())`,
	} {
		if _, err := db.DB.Writer().Exec(ctx, sql); err != nil {
			t.Fatal(err)
		}
	}
	c.do(http.MethodGet, "/api/votings/awaiting", "").expect(http.StatusOK, `{"count":1}`)
}

func TestAccountAccessCancelledContext(t *testing.T) {
	_, db := newAuthServer(t)
	access := accountAccess{users: userstore.NewUsers(db.DB)}
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	if _, err := access.FindAccess(ctx, "u1"); err == nil {
		t.Error("cancelled FindAccess must fail")
	}
	if _, err := access.FindContact(ctx, "u1"); err == nil {
		t.Error("cancelled FindContact must fail")
	}
	if got, err := access.FindAccess(context.Background(), "ghost"); err != nil || got != nil {
		t.Errorf("ghost access = %+v %v, want nil,nil", got, err)
	}
	if got, err := access.FindContact(context.Background(), "ghost"); err != nil || got != nil {
		t.Errorf("ghost contact = %+v %v, want nil,nil", got, err)
	}
}
