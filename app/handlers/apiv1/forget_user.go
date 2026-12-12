package apiv1

import (
	"crypto/subtle"
	"encoding/base64"
	"strings"

	"github.com/getfider/fider/app/actions"
	"github.com/getfider/fider/app/models/cmd"
	"github.com/getfider/fider/app/models/entity"
	"github.com/getfider/fider/app/models/query"
	"github.com/getfider/fider/app/pkg/bus"
	"github.com/getfider/fider/app/pkg/web"
)

// ForgetOAuthUser lets a custom OAuth provider forget the member it signed in, when the person deletes the account
// there (Amor à Esquerda fork). The provider's client id and secret, in the Basic header, are the authorization: the
// provider can already sign in as any e-mail, so forgetting one gives it no new power. Answers the ids of the users
// forgotten, which the provider keeps for as long as its own rules say.
func ForgetOAuthUser() web.HandlerFunc {
	return func(c *web.Context) error {
		provider, err := customProviderOfClient(c)
		if err != nil {
			return c.Failure(err)
		}
		if provider == nil {
			return c.Unauthorized()
		}

		action := new(actions.ForgetOAuthUser)
		if result := c.BindTo(action); !result.Ok {
			return c.HandleValidation(result)
		}

		forget := &cmd.ForgetOAuthUsers{Provider: provider.Provider, ProviderUID: action.UID, Email: action.Email}
		if err := bus.Dispatch(c, forget); err != nil {
			return c.Failure(err)
		}

		ids := []int{}
		for _, user := range forget.Result {
			ids = append(ids, user.ID)
			if user.AvatarBlobKey != "" {
				if err := bus.Dispatch(c, &cmd.DeleteBlob{Key: user.AvatarBlobKey}); err != nil {
					return c.Failure(err)
				}
			}
		}
		return c.Ok(web.Map{"userIDs": ids})
	}
}

// customProviderOfClient is the custom OAuth provider whose client id and secret came in the Basic header, or nil.
func customProviderOfClient(c *web.Context) (*entity.OAuthConfig, error) {
	clientID, clientSecret, ok := basicCredentials(c.Request.GetHeader("Authorization"))
	if !ok || clientID == "" || clientSecret == "" {
		return nil, nil
	}
	configs := &query.ListCustomOAuthConfig{}
	if err := bus.Dispatch(c, configs); err != nil {
		return nil, err
	}
	for _, config := range configs.Result {
		sameID := subtle.ConstantTimeCompare([]byte(config.ClientID), []byte(clientID)) == 1
		sameSecret := subtle.ConstantTimeCompare([]byte(config.ClientSecret), []byte(clientSecret)) == 1
		if sameID && sameSecret {
			return config, nil
		}
	}
	return nil, nil
}

func basicCredentials(header string) (string, string, bool) {
	const prefix = "Basic "
	if len(header) < len(prefix) || !strings.EqualFold(header[:len(prefix)], prefix) {
		return "", "", false
	}
	decoded, err := base64.StdEncoding.DecodeString(header[len(prefix):])
	if err != nil {
		return "", "", false
	}
	return strings.Cut(string(decoded), ":")
}
