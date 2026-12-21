package plat

type asset struct {
	Name, Commit, Purpose string
}

var catalog = map[string]asset{
	"pykit":  {"pykit", "7eeda19bec6885c59467965854bb4bf5e76fbca8", "Python service foundation"},
	"gokit":  {"gokit", "4f8adddf9282cb8614ad1f3220fde5a106965962", "Go service foundation"},
	"tskit":  {"tskit", "ebb4d9517e8a1fe37a7f701e0f58cf7a08b132a7", "TypeScript service foundation"},
	"specs":  {"specs", "6011e9fc484041997f6c293d569376c4c864b9fe", "HTTP API conventions"},
	"tstkit": {"tstkit", "0714ea288e1ed013027deb1f4d64e350efa1cc75", "real-dependency test patterns"},
	"otel":   {"otel", "ab3e356bba538f0a52a29c37d0b67da5c34b1853", "telemetry conventions"},
	"cikit":  {"cikit", "30cf2c3ca7e8e1906251867415bc08166f41bbca", "reusable CI workflows"},
	"dockit": {"dockit", "a1855af96e494f203ad0ff2d301109097b7c8e7a", "container build patterns"},
	"secbox": {"secbox", "3e88b93bed019ee58ff4461c947ec16bc9ab038d", "repository security checks"},
	"runbk":  {"runbk", "360ae1cd473de97bd78a19606e9678b415823f2a", "operational runbooks"},
}

var stackAsset = map[string]string{"go": "gokit", "python": "pykit", "typescript": "tskit"}

var capabilityAssets = map[string][]string{
	"api":           {"specs"},
	"containers":    {"dockit"},
	"database":      {"tstkit"},
	"observability": {"otel"},
	"operations":    {"runbk"},
	"security":      {"secbox"},
}
