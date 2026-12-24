package app

import "fmt"

var (
	Version = "0.1.0"
	Commit  = "dev"
	Date    = "unknown"
)

func VersionString() string {
	return fmt.Sprintf("ggm %s (%s, %s)", Version, Commit, Date)
}
