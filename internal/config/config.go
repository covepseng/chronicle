package config

// Config holds the application configuration.
type Config struct {
	Source     string
	Target     string
	Workers    int
	DryRun     bool
	VerifyCopy bool
}
