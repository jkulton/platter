package options

import (
	"flag"
	"log"
	"os"
	"strings"
)

// AuthEnvVar names the environment variable that can supply credentials, so
// they don't appear in the process list or shell history the way -auth does.
const AuthEnvVar = "PLATTER_AUTH"

// Options represents the configuration the user may pass to Platter
type Options struct {
	Port      string
	Directory string
	Address   string
	Auth      string
	Hidden    bool
}

// ParseOptions ...
func ParseOptions() Options {
	const (
		DefaultPort      = "8000"
		DefaultDirectory = "."
		DefaultAddress   = "127.0.0.1"
	)

	port := flag.String("p", DefaultPort, "port used for serving files")
	directory := flag.String("d", DefaultDirectory, "directory of files to serve")
	address := flag.String("a", DefaultAddress, "address to serve on (use 0.0.0.0 to serve to your network)")
	auth := flag.String("auth", "", "(optional) user:pass formatted authorization (for basic auth); "+AuthEnvVar+" may be used instead")
	hidden := flag.Bool("hidden", false, "serve dotfiles and dot-directories such as .git and .env")
	flag.Parse()

	if *auth == "" {
		*auth = os.Getenv(AuthEnvVar)
	}

	// Validate format of auth, exit if provided but not valid
	if *auth != "" {
		split := strings.Split(*auth, ":")
		user := split[0]
		pass := split[len(split)-1]

		if user == "" || pass == "" || len(split) != 2 {
			log.Fatal("auth must be a string formatted as user:pass")
			os.Exit(1)
		}
	}

	return Options{
		Port:      *port,
		Directory: *directory,
		Address:   *address,
		Auth:      *auth,
		Hidden:    *hidden,
	}
}
