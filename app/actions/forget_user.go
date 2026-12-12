package actions

import (
	"context"

	"github.com/getfider/fider/app/models/entity"
	"github.com/getfider/fider/app/pkg/validate"
)

// ForgetOAuthUser is what a custom OAuth provider sends to forget a member: the id it gave the member and the
// e-mail of the account. The handler checks the provider's client before binding, so there is no signed-in user.
type ForgetOAuthUser struct {
	UID   string `json:"uid"`
	Email string `json:"email"`
}

// IsAuthorized returns true: the client id and secret of the provider are the authorization, checked by the handler
func (action *ForgetOAuthUser) IsAuthorized(ctx context.Context, user *entity.User) bool {
	return true
}

// Validate if current model is valid
func (action *ForgetOAuthUser) Validate(ctx context.Context, user *entity.User) *validate.Result {
	result := validate.Success()
	if action.UID == "" {
		result.AddFieldFailure("uid", "The id the provider gave the user is required.")
	}
	return result
}
