package apiv1_test

import (
	"context"
	"encoding/base64"
	"net/http"
	"testing"

	"github.com/getfider/fider/app/handlers/apiv1"
	"github.com/getfider/fider/app/models/cmd"
	"github.com/getfider/fider/app/models/entity"
	"github.com/getfider/fider/app/models/query"
	. "github.com/getfider/fider/app/pkg/assert"
	"github.com/getfider/fider/app/pkg/bus"
	"github.com/getfider/fider/app/pkg/mock"
)

func withTheAppProvider() {
	bus.AddHandler(func(ctx context.Context, q *query.ListCustomOAuthConfig) error {
		q.Result = []*entity.OAuthConfig{
			{Provider: "_other", ClientID: "other-client", ClientSecret: "other-secret"},
			{Provider: "_app", ClientID: "app-client", ClientSecret: "app-secret"},
		}
		return nil
	})
}

func basic(clientID, clientSecret string) string {
	return "Basic " + base64.StdEncoding.EncodeToString([]byte(clientID+":"+clientSecret))
}

func TestForgetOAuthUser_ForgetsTheUserOfTheProviderWhoseClientCame(t *testing.T) {
	RegisterT(t)
	withTheAppProvider()

	var forgot *cmd.ForgetOAuthUsers
	bus.AddHandler(func(ctx context.Context, c *cmd.ForgetOAuthUsers) error {
		forgot = c
		c.Result = []*cmd.ForgottenUser{{ID: 2}, {ID: 3, AvatarBlobKey: "avatars/sansa.png"}}
		return nil
	})
	var deletedBlob string
	bus.AddHandler(func(ctx context.Context, c *cmd.DeleteBlob) error {
		deletedBlob = c.Key
		return nil
	})

	status, query := mock.NewServer().
		OnTenant(mock.DemoTenant).
		AddHeader("Authorization", basic("app-client", "app-secret")).
		ExecutePostAsJSON(apiv1.ForgetOAuthUser(), `{"uid": "uid-ana", "email": "ana@example.com"}`)

	Expect(status).Equals(http.StatusOK)
	Expect(string(query.Raw("userIDs"))).Equals("[2,3]")
	Expect(forgot.Provider).Equals("_app")
	Expect(forgot.ProviderUID).Equals("uid-ana")
	Expect(forgot.Email).Equals("ana@example.com")
	Expect(deletedBlob).Equals("avatars/sansa.png")
}

func TestForgetOAuthUser_RefusesAWrongSecretOrNoClient(t *testing.T) {
	RegisterT(t)
	withTheAppProvider()

	dispatched := false
	bus.AddHandler(func(ctx context.Context, c *cmd.ForgetOAuthUsers) error {
		dispatched = true
		return nil
	})

	for _, header := range []string{basic("app-client", "other-secret"), basic("app-client", ""), ""} {
		status, _ := mock.NewServer().
			OnTenant(mock.DemoTenant).
			AddHeader("Authorization", header).
			ExecutePost(apiv1.ForgetOAuthUser(), `{"uid": "uid-ana", "email": "ana@example.com"}`)

		Expect(status).Equals(http.StatusUnauthorized)
	}
	Expect(dispatched).IsFalse()
}

func TestForgetOAuthUser_RequiresTheUID(t *testing.T) {
	RegisterT(t)
	withTheAppProvider()

	status, _ := mock.NewServer().
		OnTenant(mock.DemoTenant).
		AddHeader("Authorization", basic("app-client", "app-secret")).
		ExecutePost(apiv1.ForgetOAuthUser(), `{"email": "ana@example.com"}`)

	Expect(status).Equals(http.StatusBadRequest)
}
