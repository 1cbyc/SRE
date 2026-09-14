package plat

type asset struct {
	Name, Commit, Purpose string
}

var catalog = map[string]asset{
	"pykit":  {"pykit", "8a8fe08b28a4e3095c7cfae3a989dacb18ca0d70", "Python service foundation"},
	"gokit":  {"gokit", "154dd77d3fe7172a4b5b68b804987aa7de391168", "Go service foundation"},
	"tskit":  {"tskit", "b59636ca24e3f3b0546467b2303ddebb6d7e7154", "TypeScript service foundation"},
	"specs":  {"specs", "1164fa2e6b004d8fd78435a95915e6ca575c1b3e", "HTTP API conventions"},
	"tstkit": {"tstkit", "f71479a04fb3ef5ee2b01e06b6899214dcc0cef8", "real-dependency test patterns"},
	"otel":   {"otel", "ac3df0d52b7bc0e131c25aeb93dc9ea44af8fcfc", "telemetry conventions"},
	"cikit":  {"cikit", "e96a69ca45bfb31118b51cc48e2424ea08df5a61", "reusable CI workflows"},
	"dockit": {"dockit", "5926b410ace80a1f496b6b96f57c19c7c84cc5e7", "container build patterns"},
	"secbox": {"secbox", "63e25baaab6823b2651ac4801ca20c303f95bd33", "repository security checks"},
	"runbk":  {"runbk", "cd5a3d71fd202609d063a32bfd0547d7cbe93445", "operational runbooks"},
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
