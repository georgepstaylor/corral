package auth

const (
	oauthClientID   = "54d11594-84e4-41aa-b438-e81b8fa78ee7"
	authURL         = "https://dash.cloudflare.com/oauth2/auth"
	defaultTokenURL = "https://dash.cloudflare.com/oauth2/token"
	defaultAPIBase  = "https://api.cloudflare.com/client/v4"
	oauthCallback   = "http://localhost:8976/oauth/callback"
	callbackHost    = "127.0.0.1"
	callbackPort    = "8976"
	grantedRedirect = "https://welcome.developers.workers.dev/wrangler-oauth-consent-granted"
	deniedRedirect  = "https://welcome.developers.workers.dev/wrangler-oauth-consent-denied"
)

var (
	tokenURL   = defaultTokenURL
	apiBaseURL = defaultAPIBase
)
