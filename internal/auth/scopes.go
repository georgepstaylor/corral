package auth

// DefaultScopes mirrors Wrangler's default OAuth scope set (offline_access is added at auth URL build time).
var DefaultScopes = []string{
	"account:read",
	"user:read",
	"workers:write",
	"workers_kv:write",
	"workers_routes:write",
	"workers_scripts:write",
	"workers_tail:read",
	"d1:write",
	"pages:write",
	"zone:read",
	"ssl_certs:write",
	"ai:write",
	"ai-search:write",
	"ai-search:run",
	"queues:write",
	"pipelines:write",
	"secrets_store:write",
	"artifacts:write",
	"flagship:write",
	"containers:write",
	"cloudchamber:write",
	"connectivity:admin",
	"email_routing:write",
	"email_sending:write",
	"browser:write",
}

func scopesForAuthURL(scopes []string) []string {
	out := make([]string, len(scopes), len(scopes)+1)
	copy(out, scopes)
	return append(out, "offline_access")
}
