package cmd

// ForgetOAuthUsers takes the name, the e-mail, the avatar and the sign-ins away from the members a custom OAuth
// provider asks to forget: the one it signed in with ProviderUID, and the one with the same e-mail. What they posted,
// commented and voted stays, without the name. Staff is never forgotten this way. Amor à Esquerda fork: the app deletes
// the account of the person and the ideas site keeps the ideas.
type ForgetOAuthUsers struct {
	Provider    string
	ProviderUID string
	Email       string

	Result []*ForgottenUser
}

// ForgottenUser is a member ForgetOAuthUsers forgot, with the key of the avatar they had uploaded, if any, which the
// caller deletes from the blob storage.
type ForgottenUser struct {
	ID            int
	AvatarBlobKey string
}
