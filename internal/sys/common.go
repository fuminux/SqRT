package sys

import (
	"net"
	"strings"
)

// FindFreePort allocates an unused ephemeral TCP port on 127.0.0.1.
func FindFreePort() (int, error) {
	l, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		return 0, err
	}
	defer l.Close()
	return l.Addr().(*net.TCPAddr).Port, nil
}

// ParseOSReleasePretty extracts PRETTY_NAME or VERSION_ID from /etc/os-release style text.
func ParseOSReleasePretty(content string) string {
	var pretty, name, ver string
	for _, line := range strings.Split(content, "\n") {
		line = strings.TrimSpace(line)
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		k, v, ok := strings.Cut(line, "=")
		if !ok {
			continue
		}
		v = strings.Trim(strings.TrimSpace(v), `"'`)
		switch k {
		case "PRETTY_NAME":
			pretty = v
		case "NAME":
			name = v
		case "VERSION_ID":
			ver = v
		}
	}
	if pretty != "" {
		return pretty
	}
	if name != "" && ver != "" {
		return name + " " + ver
	}
	if name != "" {
		return name
	}
	return ""
}
