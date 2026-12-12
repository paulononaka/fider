package postgres_test

import (
	"testing"

	"github.com/getfider/fider/app"
	"github.com/getfider/fider/app/models/cmd"
	"github.com/getfider/fider/app/models/enum"
	"github.com/getfider/fider/app/models/query"
	. "github.com/getfider/fider/app/pkg/assert"
	"github.com/getfider/fider/app/pkg/bus"
	"github.com/getfider/fider/app/pkg/errors"
)

func TestForgetOAuthUsers_ByProviderUID_KeepsTheVotesWithoutTheName(t *testing.T) {
	SetupDatabaseTest(t)
	defer TeardownDatabaseTest()

	newPost := &cmd.AddNewPost{Title: "My new post", Description: "with this description"}
	bus.MustDispatch(jonSnowCtx, newPost)
	bus.MustDispatch(aryaStarkCtx, &cmd.AddVote{Post: newPost.Result, User: aryaStark})

	forget := &cmd.ForgetOAuthUsers{Provider: "google", ProviderUID: "GO5678"}
	err := bus.Dispatch(demoTenantCtx, forget)
	Expect(err).IsNil()
	Expect(forget.Result).HasLen(1)
	Expect(forget.Result[0].ID).Equals(aryaStark.ID)
	Expect(forget.Result[0].AvatarBlobKey).Equals("")

	getByID := &query.GetUserByID{UserID: aryaStark.ID}
	err = bus.Dispatch(demoTenantCtx, getByID)
	Expect(errors.Cause(err)).Equals(app.ErrNotFound)

	getByProvider := &query.GetUserByProvider{Provider: "google", UID: "GO5678"}
	err = bus.Dispatch(demoTenantCtx, getByProvider)
	Expect(errors.Cause(err)).Equals(app.ErrNotFound)

	var name, email string
	var role enum.Role
	err = trx.Scalar(&name, "SELECT name FROM users WHERE id = $1", aryaStark.ID)
	Expect(err).IsNil()
	Expect(name).Equals("")
	err = trx.Scalar(&email, "SELECT email FROM users WHERE id = $1", aryaStark.ID)
	Expect(err).IsNil()
	Expect(email).Equals("")
	err = trx.Scalar(&role, "SELECT role FROM users WHERE id = $1", aryaStark.ID)
	Expect(err).IsNil()
	Expect(role).Equals(enum.RoleVisitor)

	votes := &query.ListPostVotes{PostID: newPost.Result.ID, Limit: 10}
	err = bus.Dispatch(jonSnowCtx, votes)
	Expect(err).IsNil()
	Expect(votes.Result).HasLen(1)
	Expect(votes.Result[0].User.Name).Equals("")
}

func TestForgetOAuthUsers_ByEmail_WhenTheProviderNeverSignedThemIn(t *testing.T) {
	SetupDatabaseTest(t)
	defer TeardownDatabaseTest()

	forget := &cmd.ForgetOAuthUsers{Provider: "_app", ProviderUID: "uid-sansa", Email: "Sansa.Stark@got.com"}
	err := bus.Dispatch(demoTenantCtx, forget)
	Expect(err).IsNil()
	Expect(forget.Result).HasLen(1)
	Expect(forget.Result[0].ID).Equals(sansaStark.ID)

	getByEmail := &query.GetUserByEmail{Email: "sansa.stark@got.com"}
	err = bus.Dispatch(demoTenantCtx, getByEmail)
	Expect(errors.Cause(err)).Equals(app.ErrNotFound)
}

func TestForgetOAuthUsers_TheUploadedAvatarIsGivenBackToBeDeleted(t *testing.T) {
	SetupDatabaseTest(t)
	defer TeardownDatabaseTest()

	_, err := trx.Execute("UPDATE users SET avatar_type = $2, avatar_bkey = 'avatars/arya.png' WHERE id = $1",
		aryaStark.ID, enum.AvatarTypeCustom)
	Expect(err).IsNil()

	forget := &cmd.ForgetOAuthUsers{Provider: "google", ProviderUID: "GO5678"}
	err = bus.Dispatch(demoTenantCtx, forget)
	Expect(err).IsNil()
	Expect(forget.Result).HasLen(1)
	Expect(forget.Result[0].AvatarBlobKey).Equals("avatars/arya.png")

	var avatarBlobKey string
	err = trx.Scalar(&avatarBlobKey, "SELECT avatar_bkey FROM users WHERE id = $1", aryaStark.ID)
	Expect(err).IsNil()
	Expect(avatarBlobKey).Equals("")
}

func TestForgetOAuthUsers_NeverTheStaffNorAnotherTenant(t *testing.T) {
	SetupDatabaseTest(t)
	defer TeardownDatabaseTest()

	staff := &cmd.ForgetOAuthUsers{Provider: "facebook", ProviderUID: "FB1234", Email: "jon.snow@got.com"}
	err := bus.Dispatch(demoTenantCtx, staff)
	Expect(err).IsNil()
	Expect(staff.Result).HasLen(0)

	getJon := &query.GetUserByID{UserID: jonSnow.ID}
	err = bus.Dispatch(demoTenantCtx, getJon)
	Expect(err).IsNil()
	Expect(getJon.Result.Name).Equals("Jon Snow")

	otherTenant := &cmd.ForgetOAuthUsers{Provider: "google", ProviderUID: "GO1111", Email: "the.hulk@avengers.com"}
	err = bus.Dispatch(demoTenantCtx, otherTenant)
	Expect(err).IsNil()
	Expect(otherTenant.Result).HasLen(0)

	getHulk := &query.GetUserByEmail{Email: "the.hulk@avengers.com"}
	err = bus.Dispatch(avengersTenantCtx, getHulk)
	Expect(err).IsNil()
	Expect(getHulk.Result.Name).Equals("The Hulk")
}
