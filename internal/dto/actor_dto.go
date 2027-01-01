package dto

import (
	"errors"
	"net/http"
	"slices"

	"github.com/Hidayathamir/storee/pkg/errkit"
)

// Actor is the signed-in user who sends a request. The zero value is a guest.
type Actor struct {
	UserID  int64
	IsAdmin bool
}

// Manages reports whether the actor may change something that sellerID owns.
// A nil sellerID means that the platform owns it, so only an admin may.
func (a Actor) Manages(sellerID *int64) bool {
	return a.IsAdmin || (a.UserID != 0 && sellerID != nil && *sellerID == a.UserID)
}

// ManagesAny reports whether the actor may change something of at least one of
// the sellers.
func (a Actor) ManagesAny(sellerIDs []*int64) bool {
	return a.IsAdmin || slices.ContainsFunc(sellerIDs, a.Manages)
}

// Authorize returns a 403 error when the actor does not manage sellerID.
func (a Actor) Authorize(sellerID *int64) error {
	if a.Manages(sellerID) {
		return nil
	}
	err := errkit.SetMessage(errkit.SetCode(errors.New("only the owning seller may do this"), http.StatusForbidden), "only the owning seller may do this")
	return errkit.AddFuncName(err, "dto.(Actor).Authorize")
}

// OwnerID returns the owner of a promotion that the actor creates: nil for the
// platform when an admin creates it, otherwise the seller.
func (a Actor) OwnerID() *int64 {
	if a.IsAdmin {
		return nil
	}
	return &a.UserID
}
