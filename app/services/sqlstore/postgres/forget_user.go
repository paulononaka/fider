package postgres

import (
	"context"
	"fmt"
	"strings"

	"github.com/getfider/fider/app/models/cmd"
	"github.com/getfider/fider/app/models/entity"
	"github.com/getfider/fider/app/models/enum"
	"github.com/getfider/fider/app/pkg/dbx"
	"github.com/getfider/fider/app/pkg/errors"
	"github.com/lib/pq"
)

// forgetOAuthUsers is deleteCurrentUser for the members a custom OAuth provider asks to forget, with one difference:
// the votes stay, so an idea keeps the count of who wanted it. The notifications go, since their title carries the
// name of whoever acted.
func forgetOAuthUsers(ctx context.Context, c *cmd.ForgetOAuthUsers) error {
	return using(ctx, func(trx *dbx.Trx, tenant *entity.Tenant, user *entity.User) error {
		rows, err := trx.Query(`
			SELECT u.id, u.avatar_type, u.avatar_bkey
			FROM users u
			WHERE u.tenant_id = $1 AND u.status != $2 AND u.role = $3 AND (
				EXISTS (
					SELECT 1 FROM user_providers p
					WHERE p.tenant_id = $1 AND p.user_id = u.id AND p.provider = $4 AND p.provider_uid = $5
				)
				OR ($6::text != '' AND u.email = $6::text)
			)
			FOR UPDATE`,
			tenant.ID, enum.UserDeleted, enum.RoleVisitor, c.Provider, c.ProviderUID, strings.ToLower(c.Email),
		)
		if err != nil {
			return errors.Wrap(err, "failed to find the users to forget")
		}
		defer func() { _ = rows.Close() }()

		forgotten := []*cmd.ForgottenUser{}
		ids := []int{}
		for rows.Next() {
			var id int
			var avatarType enum.AvatarType
			var avatarBlobKey string
			if err := rows.Scan(&id, &avatarType, &avatarBlobKey); err != nil {
				return errors.Wrap(err, "failed to read a user to forget")
			}
			if avatarType != enum.AvatarTypeCustom {
				avatarBlobKey = ""
			}
			forgotten = append(forgotten, &cmd.ForgottenUser{ID: id, AvatarBlobKey: avatarBlobKey})
			ids = append(ids, id)
		}
		if err := rows.Err(); err != nil {
			return errors.Wrap(err, "failed to read the users to forget")
		}
		c.Result = forgotten
		if len(ids) == 0 {
			return nil
		}

		if _, err := trx.Execute(`
			UPDATE users
			SET role = $3, status = $4, name = '', email = '', api_key = null, api_key_date = null,
			    avatar_type = $5, avatar_bkey = '', security_stamp = $6
			WHERE tenant_id = $1 AND id = ANY($2)`,
			tenant.ID, pq.Array(ids), enum.RoleVisitor, enum.UserDeleted, enum.AvatarTypeLetter, generateSecurityStamp(),
		); err != nil {
			return errors.Wrap(err, "failed to forget the users")
		}

		var tables = []struct {
			name       string
			userColumn string
		}{
			{"user_providers", "user_id"},
			{"user_settings", "user_id"},
			{"notifications", "user_id"},
			{"notifications", "author_id"},
			{"post_subscribers", "user_id"},
			{"email_verifications", "user_id"},
		}
		for _, table := range tables {
			if _, err := trx.Execute(
				fmt.Sprintf("DELETE FROM %s WHERE %s = ANY($1) AND tenant_id = $2", table.name, table.userColumn),
				pq.Array(ids), tenant.ID,
			); err != nil {
				return errors.Wrap(err, "failed to delete the %s records of the forgotten users", table.name)
			}
		}

		// A sign-in by e-mail that never finished has no user_id, only the e-mail.
		if c.Email != "" {
			if _, err := trx.Execute(
				"DELETE FROM email_verifications WHERE tenant_id = $1 AND email = $2",
				tenant.ID, strings.ToLower(c.Email),
			); err != nil {
				return errors.Wrap(err, "failed to delete the e-mail verifications of the forgotten users")
			}
		}
		return nil
	})
}
