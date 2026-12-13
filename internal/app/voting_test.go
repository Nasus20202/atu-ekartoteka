package app

import (
	"context"
	"net/http"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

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
		_, err := db.DB.Writer().Exec(ctx, sql)
		require.NoError(t, err)
	}
	c.do(http.MethodGet, "/api/votings/awaiting", "").expect(http.StatusOK, `{"count":1}`)
}

func TestAccountAccessCancelledContext(t *testing.T) {
	_, db := newAuthServer(t)
	access := accountAccess{users: userstore.NewUsers(db.DB)}
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	_, err := access.FindAccess(ctx, "u1")
	require.Error(t, err, "cancelled FindAccess must fail")
	_, err = access.FindContact(ctx, "u1")
	require.Error(t, err, "cancelled FindContact must fail")
	got, err := access.FindAccess(context.Background(), "ghost")
	require.NoError(t, err, "ghost access = %+v %v, want nil,nil", got, err)
	assert.Nil(t, got, "ghost access = %+v %v, want nil,nil", got, err)
	got2, err2 := access.FindContact(context.Background(), "ghost")
	require.NoError(t, err2, "ghost contact = %+v %v, want nil,nil", got2, err2)
	assert.Nil(t, got2, "ghost contact = %+v %v, want nil,nil", got2, err2)
}
