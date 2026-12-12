package config

type AudiobookshelfConfig struct {
	URL       string   // e.g. "https://abs.example.com"
	Token     string   // API key or login token
	User      string   // optional username for password-based login
	Password  string   // optional password for password-based login
	Libraries []string // optional: restrict to these library names
}

// IsSet reports whether the Audiobookshelf provider is configured.
func (a AudiobookshelfConfig) IsSet() bool {
	return a.URL != "" && (a.Token != "" || (a.User != "" && a.Password != ""))
}
