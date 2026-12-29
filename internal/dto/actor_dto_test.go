package dto_test

import (
	"net/http"
	"testing"

	"github.com/Hidayathamir/storee/internal/dto"
	"github.com/Hidayathamir/storee/pkg/errkit"
	"github.com/stretchr/testify/require"
)

func TestActor_Manages(t *testing.T) {
	own, other := int64(7), int64(8)
	seller := dto.Actor{UserID: 7}
	require.True(t, seller.Manages(&own))
	require.NoError(t, seller.Authorize(&own))
	require.False(t, seller.Manages(&other))
	require.False(t, seller.Manages(nil), "platform rows belong to admins")
	require.False(t, dto.Actor{}.Manages(new(int64(0))), "a guest owns nothing")
	require.Equal(t, http.StatusForbidden, errkit.GetHTTPError(seller.Authorize(&other)).HTTPCode)

	admin := dto.Actor{UserID: 1, IsAdmin: true}
	require.True(t, admin.Manages(&other))
	require.True(t, admin.Manages(nil))
	require.Nil(t, admin.OwnerID())
	require.Equal(t, &own, seller.OwnerID())
}
