package buildinfo

// 通过 -ldflags 注入，例如：
// go build -ldflags "-X .../internal/buildinfo.Version=v0.2.0"
var (
	Version   = "dev"
	Commit    = "none"
	BuildTime = "unknown"
)
