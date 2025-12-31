package config

const ProductName = "Aquila"
const ProductVersion = "1.0.0"

type Config struct {
	AcceptedDisclaimer bool
	TargetURL          string
	VerbosityLevel     struct {
		Quiet   bool
		Silent  bool
		Verbose bool
		Normal  bool
	}
	Depth int
}

func (c *Config) GetTargetURL() string {
	return c.TargetURL
}
