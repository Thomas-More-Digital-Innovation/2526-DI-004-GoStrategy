package api

import (
	"context"
	"digital-innovation/gostrategy/internal/db"
	"digital-innovation/gostrategy/internal/models"
	"fmt"
	"net/http"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestIntegration_Profiles(t *testing.T) {
	_, ts := setupTestServer(t)
	defer ts.Close()
	alice := registerFriendsClient(t, ts, "Profile_Alice")
	bob := registerFriendsClient(t, ts, "profile_bob")
	require.NoError(t, db.UpdateUserStats(context.Background(), alice.id, true, 12, 60))

	t.Run("stats route returns the requested user", func(t *testing.T) {
		var stats models.UserStats
		status, body := bob.call(http.MethodGet, fmt.Sprintf("/users/%d/stats", alice.id), nil, &stats)
		require.Equal(t, http.StatusOK, status, body)
		assert.Equal(t, alice.id, stats.UserID)
		assert.Equal(t, 1, stats.Wins)
	})

	t.Run("stats route rejects a non-numeric id", func(t *testing.T) {
		status, _ := bob.call(http.MethodGet, "/users/abc/stats", nil, nil)
		assert.Equal(t, http.StatusBadRequest, status)
	})

	t.Run("by-name matches case-insensitively without leaking the friend code", func(t *testing.T) {
		alice.friendCode()
		var user models.UserDTO
		status, body := bob.call(http.MethodGet, "/users/by-name/profile_ALICE", nil, &user)
		require.Equal(t, http.StatusOK, status, body)
		assert.Equal(t, alice.id, user.ID)
		assert.Equal(t, "Profile_Alice", user.Username)
		assert.NotContains(t, body, "friend_code")
	})

	t.Run("by-name returns 404 for an unknown name", func(t *testing.T) {
		status, _ := bob.call(http.MethodGet, "/users/by-name/nobody_here", nil, nil)
		assert.Equal(t, http.StatusNotFound, status)
	})

	t.Run("accepted friends carry stats, pending requests do not", func(t *testing.T) {
		var sent models.Friendship
		require.Equal(t, http.StatusCreated, bob.sendRequest(alice.friendCode(), &sent))
		assert.Nil(t, bob.list().Outgoing[0].Stats)

		status, body := alice.call(http.MethodPost, fmt.Sprintf("/friends/requests/%d/accept", sent.ID), nil, nil)
		require.Less(t, status, http.StatusBadRequest, body)

		friends := bob.list().Friends
		require.Len(t, friends, 1)
		require.NotNil(t, friends[0].Stats)
		assert.Equal(t, models.FriendStats{TotalGames: 1, Wins: 1}, *friends[0].Stats)
	})
}
