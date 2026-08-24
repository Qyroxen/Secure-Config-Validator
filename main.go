package main

// Secure-Config-Validator: config dosyalarinda guvenlik zayifliklarini kontrol eder
import (
	"fmt"
	"os"
	"regexp"
)

type check struct {
	name     string
	pattern  string
	severity string
	fix      string
}

var checks = []check{
	{"hardcoded-password", "(?i)(password|passwd|secret)\\s*[:=]\\s*['\"][^'\"]{6,}['\"]", "HIGH", "use env var or vault"},
	{"debug-enabled", "(?i)debug\\s*[:=]\\s*true", "MEDIUM", "disable debug in production"},
	{"http-only", "(?i)secure\\s*[:=]\\s*false", "MEDIUM", "enable TLS/HTTPS"},
	{"no-auth", "(?i)auth\\s*[:=]\\s*(none|disabled)", "HIGH", "require authentication"},
	{"plain-http-url", "http://[^\\s\"']+\\.[a-z]{2,}", "LOW", "use https://"},
	{"cors-wildcard", "(?i)(cors|allowed[_-]?origins).*\\*", "MEDIUM", "restrict CORS origins"},
	{"eval-injection", "(?i)(eval|exec)\\s*\\(", "HIGH", "avoid dynamic execution"},
	{"insecure-port", "\\b(?:23|80|21|3389|5900)\\b", "LOW", "verify port usage"},
}

func main() {
	if len(os.Args) < 2 {
		fmt.Println("usage: secure-config-validator <file> [yaml|json|env|ini]")
		os.Exit(1)
	}
	path := os.Args[1]
	data, err := os.ReadFile(path)
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	s := string(data)
	high, med, low := 0, 0, 0
	for _, c := range checks {
		re := regexp.MustCompile(c.pattern)
		matches := re.FindAllString(s, -1)
		if len(matches) > 0 {
			switch c.severity {
			case "HIGH":
				high++
			case "MEDIUM":
				med++
			default:
				low++
			}
			fmt.Printf("[%s] %s: %d match(es)\n", c.severity, c.name, len(matches))
			fmt.Printf("         fix: %s\n", c.fix)
		}
	}
	fmt.Printf("\n%s: %d HIGH, %d MEDIUM, %d LOW\n", path, high, med, low)
	if high+med > 0 {
		fmt.Printf("score: %d/100 (needs fixes)\n", 100-(high*20+med*10+low*5))
		os.Exit(1)
	}
	fmt.Printf("score: 100/100\n")
}
